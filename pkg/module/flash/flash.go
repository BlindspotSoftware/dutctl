// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package flash provides a dutagent module that reads or writes the SPI flash on the DUT.
// This module is a wrapper around a flash tool that is executed on a dutagent.
package flash

import (
	"context"
	"errors"
	"fmt"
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

// writeMode is how dpcmd writes an image to the chip. flashrom and flashprog
// have no such choice: they always write with -w.
type writeMode string

const (
	// writeAuto reads the chip, compares it with the image, and erases and
	// programs only the sectors that differ. It is the default.
	writeAuto writeMode = "auto"
	// writeBatch erases the whole chip and programs the image from address 0.
	writeBatch writeMode = "batch"
	// writeProg programs the image without erasing: the chip must already be
	// erased.
	writeProg writeMode = "prog"
)

// dpcmdWriteFlags maps each write mode to the dpcmd flag that selects it.
//
//nolint:gochecknoglobals // a fixed lookup table, never written
var dpcmdWriteFlags = map[writeMode]string{
	writeAuto:  "-u",
	writeBatch: "-z",
	writeProg:  "-p",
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
	// WriteMode is how dpcmd writes an image: "auto" (the default) erases and
	// programs only the sectors that differ from the image, "batch" erases the
	// whole chip and programs the whole image, and "prog" programs without
	// erasing. It is an error with flashrom and flashprog, which always write
	// with -w.
	WriteMode string `yaml:"writemode"`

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

	if filepath.Base(f.Tool) == dpcmdTool {
		fmt.Fprintf(&help, "A write uses dpcmd's %s mode: %s.\n", f.writeMode(), writeModeDescriptions[f.writeMode()])
	}

	return help.String()
}

// Init validates the module configuration. Tool must name a supported flash tool that is
// resolvable on the dutagent's PATH, and Programmer must be set unless the tool is dpcmd,
// which auto-detects its hardware. WriteMode may only be set for dpcmd, to one of its
// write modes.
func (f *Flash) Init(ctx context.Context) error {
	if f.Tool == "" {
		return fmt.Errorf("tool must be configured; supported tools are %v", f.supportedTools)
	}

	if !f.isSupported(f.Tool) {
		return fmt.Errorf("%q unsupported; supported tools are %v", f.Tool, f.supportedTools)
	}

	err := f.checkWriteMode()
	if err != nil {
		return err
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

// writeModeDescriptions says in a few words what each write mode does, for Help.
//
//nolint:gochecknoglobals // a fixed lookup table, never written
var writeModeDescriptions = map[writeMode]string{
	writeAuto:  "erase and program only the sectors that differ from the image",
	writeBatch: "erase the whole chip, then program the whole image",
	writeProg:  "program without erasing; the chip must already be erased",
}

// checkWriteMode reports a WriteMode that is set for a tool other than dpcmd, or
// that names no write mode of dpcmd.
func (f *Flash) checkWriteMode() error {
	if f.WriteMode == "" {
		return nil
	}

	base := filepath.Base(f.Tool)
	if base != dpcmdTool {
		return fmt.Errorf("writemode is only for %s; %s always writes with -w", dpcmdTool, base)
	}

	if _, ok := dpcmdWriteFlags[writeMode(f.WriteMode)]; !ok {
		return fmt.Errorf("writemode %q unknown; want %q, %q or %q", f.WriteMode, writeAuto, writeBatch, writeProg)
	}

	return nil
}

// writeMode returns the configured write mode of dpcmd, writeAuto if none is set.
func (f *Flash) writeMode() writeMode {
	if f.WriteMode == "" {
		return writeAuto
	}

	return writeMode(f.WriteMode)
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

	output, err := shell.CombinedOutput()

	if len(output) > 0 {
		sesh.Print(string(output))
	}

	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			// Provide helpful error messages for common issues
			if strings.Contains(string(output), "Programmer initialization failed") {
				return errors.New("programmer initialization failed, check if the programmer hardware is connected and supported")
			}

			return fmt.Errorf("flash tool exited with code %d", exitErr.ExitCode())
		}

		return fmt.Errorf("failed to execute %s: %w", tool, err)
	}

	return nil
}

// cmdline returns the arg list for the wrapped flash tool to read or write image.
// flashrom/flashprog use: -p <programmer> -r/-w <file>.
// dpcmd uses: [--device <n>] -r/-u/-z/-p <file>, the write flag after the write mode.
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
			args = append(args, dpcmdWriteFlags[f.writeMode()], image)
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
