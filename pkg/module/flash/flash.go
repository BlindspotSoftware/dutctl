// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package flash provides a dutagent module that reads or writes the SPI flash on the DUT.
// This module is a wrapper around a flash tool that is executed on a dutagent.
package flash

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/BlindspotSoftware/dutctl/internal/log"
	"github.com/BlindspotSoftware/dutctl/internal/procexec"
	"github.com/BlindspotSoftware/dutctl/pkg/module"
)

// flashCancelGrace is how long a cancelled flash tool is given to stop on SIGTERM
// before it is killed. Flashing must not be cut mid-write, so the tool is asked
// to exit cleanly first and only killed hard if it overruns this window.
const flashCancelGrace = 10 * time.Second

// progressEvery is how often a progress update of the flash tool is printed.
// dpcmd writes about ten a second for a flash that can take ten minutes.
const progressEvery = 10 * time.Second

// maxSegment cuts output without a line end, which the scan could not hold.
const maxSegment = 4096

const (
	flashromTool  = "flashrom"
	flashprogTool = "flashprog"
	dpcmdTool     = "dpcmd"
)

func init() {
	module.Register(module.Record{
		ID: "flash",
		New: func() module.Module {
			return &Flash{
				supportedTools: []string{flashromTool, flashprogTool, dpcmdTool},
			}
		},
	})
}

// op represents the flash operation.
type op string

const (
	opWrite op = "write"
	opRead  op = "read"
)

// Flash is a module that reads or writes the SPI flash on the DUT.
type Flash struct {
	// Tool is the path to the underlying flash-tool on the dutagent.
	// It must name (or point to) one of these tools:
	//
	//  flashrom
	//  flashprog
	//  dpcmd
	Tool string `yaml:"tool"`
	// Programmer is the name of the flasher hardware.
	// For flashrom/flashprog: passed via -p flag (e.g., "dediprog", "ch341a_spi").
	// For dpcmd: optional, used with --device flag to select specific USB device number.
	Programmer string `yaml:"programmer"`

	supportedTools []string // supportedTools is a list of base names of supported flash tools
}

// Ensure implementing the Module interface.
var _ module.Module = &Flash{}

const abstract = `Read and write the SPI flash.
`

const usage = `
ARGUMENTS:
	[read | write] <image>

`

const description = `
For read operation, <image> sets the filepath the read image is saved at the client.
For write operation, <image> is the local filepath to the image at the client.

This module is a wrapper around a flasher tool on the dutagent. The flasher tool
must be installed on the dutagent and a suitable flasher hardware must be hooked up to
the DUT.

`

func (f *Flash) Help() string {
	help := strings.Builder{}
	help.WriteString(abstract)
	help.WriteString(usage)
	help.WriteString(description)
	fmt.Fprintf(&help, "Using %q as flash tool with programmer %q.\n", f.Tool, f.Programmer)

	return help.String()
}

// Init validates the module configuration. Tool must name a supported flash tool that is
// resolvable on the dutagent's PATH, and Programmer must be set unless the tool is dpcmd,
// which auto-detects its hardware.
func (f *Flash) Init(ctx context.Context) error {
	if f.Tool == "" {
		return fmt.Errorf("tool must be configured; supported tools are %v", f.supportedTools)
	}

	if !f.isSupported(f.Tool) {
		return fmt.Errorf("%q unsupported; supported tools are %v", f.Tool, f.supportedTools)
	}

	toolPath, err := exec.LookPath(f.Tool)
	if err != nil {
		return fmt.Errorf("flash tool %q: %w", f.Tool, err)
	}

	log.FromContext(ctx).Debug(fmt.Sprintf("using flash tool %s at %s", f.Tool, toolPath))

	// dpcmd auto-detects hardware, so programmer is optional
	// flashrom/flashprog require a programmer to be specified
	base := filepath.Base(f.Tool)
	if base != dpcmdTool && f.Programmer == "" {
		return fmt.Errorf("programmer must be configured for %q", base)
	}

	return nil
}

func (f *Flash) isSupported(tool string) bool {
	base := filepath.Base(tool)

	return slices.Contains(f.supportedTools, base)
}

// Deinit has nothing to clean up: every run removes its own image.
func (f *Flash) Deinit(_ context.Context) error {
	return nil
}

// Run performs a flash operation. args must be "read" or "write" followed by an image path.
// For a write, the image is uploaded from the client before flashing; for a read, the image
// is downloaded to the client afterward.
//
// The image lives in a directory of its own under the dutagent's temporary directory
// for as long as the run lasts: flash commands of other devices, and other flash
// commands of the same device, run at the same time.
func (f *Flash) Run(ctx context.Context, sesh module.Session, args ...string) error {
	l := log.FromContext(ctx)

	operation, clientImagePath, err := parseArgs(args)
	if err != nil {
		return err
	}

	dir, err := os.MkdirTemp("", "flash-")
	if err != nil {
		return fmt.Errorf("create directory for the flash image on dutagent: %w", err)
	}

	defer func() {
		// The run's result stands; a leftover directory only takes up space.
		err := os.RemoveAll(dir)
		if err != nil {
			l.Warn(fmt.Sprintf("remove flash image directory: %v", err))
		}
	}()

	localImagePath := filepath.Join(dir, "image")

	if operation == opWrite {
		err := uploadImage(ctx, sesh, clientImagePath, localImagePath)
		if err != nil {
			return err
		}
	}

	action := "reading"
	if operation == opWrite {
		action = "writing"
	}

	l.Info(fmt.Sprintf("%s flash with %s", action, f.Tool))

	cmdline := f.cmdline(operation, localImagePath)
	cmdStr := fmt.Sprintf("%s %s", f.Tool, strings.Join(cmdline, " "))

	l.Debug(fmt.Sprintf("executing %s", cmdStr))
	sesh.Printf("Executing: %s\n", cmdStr)

	err = execute(ctx, sesh, f.Tool, cmdline...)
	if err != nil {
		return fmt.Errorf("flash operation failed: %w", err)
	}

	sesh.Println("Flash operation completed successfully")

	time.Sleep(1 * time.Second)

	if operation == opRead {
		err := downloadImage(ctx, sesh, localImagePath, clientImagePath)
		if err != nil {
			return err
		}
	}

	return nil
}

// imageArg is the index of the image file name in the arguments.
const imageArg = 1

// parseArgs returns the operation and the client's image path from "read|write <image>".
func parseArgs(args []string) (op, string, error) {
	if len(args) < 1 {
		return "", "", errors.New("missing argument: flash operation")
	}

	operation := op(args[0])
	if operation != opRead && operation != opWrite {
		return "", "", fmt.Errorf("unknown operation %q", args[0])
	}

	if len(args) <= imageArg {
		return "", "", errors.New("missing argument: image file name")
	}

	return operation, args[imageArg], nil
}

func execute(ctx context.Context, sesh module.Session, tool string, args ...string) error {
	// Run in its own process group and, on cancel, ask the whole group to stop with
	// SIGTERM — flashing must not be cut mid-write, so the tool is signalled
	// gracefully and only force-killed by os/exec if it overruns flashCancelGrace.
	shell := procexec.Command(ctx, syscall.SIGTERM, flashCancelGrace, tool, args...)

	// Only Run's goroutine may print, and only Wait applies flashCancelGrace to the tool's pipe.
	output, outputW := io.Pipe()
	shell.Stdout = outputW
	shell.Stderr = outputW

	err := shell.Start()
	if err != nil {
		return fmt.Errorf("failed to execute %s: %w", tool, err)
	}

	waited := make(chan error, 1)

	go func() {
		err := shell.Wait()

		outputW.Close()
		waited <- err
	}()

	initFailed := forward(sesh, output)

	err = <-waited
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			// Provide helpful error messages for common issues
			if initFailed {
				return errors.New("programmer initialization failed, check if the programmer hardware is connected and supported")
			}

			return fmt.Errorf("flash tool exited with code %d", exitErr.ExitCode())
		}

		return fmt.Errorf("failed to execute %s: %w", tool, err)
	}

	return nil
}

// forward prints the tool's output as it arrives, and reports whether the tool
// failed to initialize its programmer. A line ends with '\n'. A progress update
// ends with '\r', and the tool overwrites it on a terminal, so only the first one,
// one every progressEvery, and the final state before the next line are printed.
func forward(sesh module.Session, output io.Reader) bool {
	segments := bufio.NewScanner(output)
	segments.Split(splitSegments)

	var (
		initFailed bool
		progress   bool      // progress updates came since the last line
		pending    string    // the newest progress update not printed yet
		shown      time.Time // when a progress update was printed last
	)

	for segments.Scan() {
		segment := segments.Text()
		text := strings.TrimRight(segment, "\r\n")
		initFailed = initFailed || strings.Contains(text, "Programmer initialization failed")

		switch {
		case strings.HasSuffix(segment, "\r"):
			progress, pending = true, text
			if time.Since(shown) >= progressEvery {
				sesh.Println(pending)
				pending, shown = "", time.Now()
			}
		case progress && text == "":
			// This line break only ends the progress updates.
			if pending != "" {
				sesh.Println(pending)
			}

			progress, pending = false, ""
		default:
			// A line that overwrites a progress update supersedes it.
			sesh.Println(text)

			progress, pending = false, ""
		}
	}

	if pending != "" {
		sesh.Println(pending)
	}

	return initFailed
}

// splitSegments splits the output after each '\n' and '\r', and cuts output
// without either at maxSegment bytes. It drops a '\r' with nothing before it,
// which updates nothing.
func splitSegments(data []byte, atEOF bool) (int, []byte, error) {
	i := bytes.IndexAny(data, "\r\n")

	switch {
	case i == 0 && data[0] == '\r':
		return 1, nil, nil
	case i >= 0:
		return i + 1, data[:i+1], nil
	case len(data) >= maxSegment || (atEOF && len(data) > 0):
		return len(data), data, nil
	}

	return 0, nil, nil
}

// cmdline returns the arg list for the wrapped flash tool to read or write image.
// flashrom/flashprog use: -p <programmer> -r/-w <file>.
// dpcmd uses: -r/-u <file> [--device <n>].
func (f *Flash) cmdline(operation op, image string) []string {
	base := filepath.Base(f.Tool)

	var args []string

	// dpcmd has different CLI syntax than flashrom/flashprog
	if base == dpcmdTool {
		// dpcmd auto-detects hardware, but can optionally specify device number
		if f.Programmer != "" {
			args = append(args, "--device", f.Programmer)
		}

		switch operation {
		case opWrite:
			// dpcmd uses -u (update: erase then program) instead of -w
			args = append(args, "-u", image)
		case opRead:
			args = append(args, "-r", image)
		}
	} else {
		// flashrom and flashprog use the same CLI
		args = []string{"-p", f.Programmer}

		switch operation {
		case opWrite:
			args = append(args, "-w", image)
		case opRead:
			args = append(args, "-r", image)
		}
	}

	return args
}

// uploadImage receives the flash image file from sesh and saves it locally.
func uploadImage(ctx context.Context, sesh module.Session, remote, local string) error {
	imgFile, err := os.Create(local)
	if err != nil {
		return fmt.Errorf("save flash image on dutagent for write operation: %w", err)
	}

	err = sesh.RequestFile(ctx, remote, imgFile)
	// A failed close can mean the image did not reach the disk in full.
	err = errors.Join(err, imgFile.Close())
	if err != nil {
		return fmt.Errorf("receive flash image from client for write operation: %w", err)
	}

	return nil
}

// downloadImage sends the local flash image file to sesh.
func downloadImage(ctx context.Context, sesh module.Session, local, remote string) error {
	file, err := os.Open(local)
	if err != nil {
		return fmt.Errorf("open flash image on dutagent after read operation: %w", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat flash image on dutagent after read operation: %w", err)
	}

	err = sesh.SendFile(ctx, remote, fileInfo.Size(), file)
	if err != nil {
		return fmt.Errorf("send flash image to client after read operation: %w", err)
	}

	return nil
}
