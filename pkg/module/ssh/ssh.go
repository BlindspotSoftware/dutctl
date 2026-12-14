// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package ssh provides a dutagent module that connects to the DUT via Secure Shell
// and executes commands that are passed to the module from the dutctl client.
package ssh

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"

	"github.com/BlindspotSoftware/dutctl/internal/log"
	"github.com/BlindspotSoftware/dutctl/pkg/module"
	"golang.org/x/crypto/ssh"
)

func init() {
	module.Register(module.Record{
		ID:  "ssh",
		New: func() module.Module { return &SSH{} },
	})
}

// SSH is a module that executes commands on a remote host. It is non-interactive and closes the connection after
// the passed command is executed.
type SSH struct {
	Host       string // Host is the hostname or IP address of the DUT.
	Port       int    // Port is the port number of the SSH server on the DUT. Default is 22.
	User       string // User is the username to use for the SSH connection. Default is "root".
	Password   string // Password is the password to use for the SSH connection. Default is "".
	PrivateKey string // PrivateKey is the path to the dutagent's private key file.
	HostKey    string // HostKey is the server host key to use for the SSH connection.
	// HostKeyAlgorithms replaces x/crypto's list, for servers that refuse more than 20.
	HostKeyAlgorithms []string

	addr   string            // addr is the address of the DUT in the form of "host:port".
	config *ssh.ClientConfig // config is the SSH client configuration.
}

// Ensure implementing the Module interface.
var _ module.Module = &SSH{}

const abstract = `Establish a Secure Shell (SSH) connection to the DUT and execute a command.
`
const usage = `
ARGUMENTS:
	[command-string]

`
const description = `
The connection is closed after the passed command is executed.
The command-string is passed to the shell as a single argument. The command-string must not contain any newlines.
Quote the command-string if it contains spaces or special characters. E.g.: "ls -l /tmp"
The ssh module is non-interactive yet.
`

func (s *SSH) Help() string {
	help := strings.Builder{}
	help.WriteString(abstract)
	help.WriteString(usage)
	fmt.Fprintf(&help, "Host: %s, Port: %d\n", s.Host, s.Port)
	fmt.Fprintf(&help, "User: %s\n", s.User)
	help.WriteString(description)

	return help.String()
}

func (s *SSH) Init(_ context.Context) error {
	err := s.evalConfiguration()
	if err != nil {
		return err
	}

	var (
		authMethods     []ssh.AuthMethod
		hostKeyCallback ssh.HostKeyCallback
	)

	if s.PrivateKey != "" {
		privKey, err := os.ReadFile(s.PrivateKey)
		if err != nil {
			return fmt.Errorf("failed to read private key: %w", err)
		}

		signer, err := ssh.ParsePrivateKey(privKey)
		if err != nil {
			return fmt.Errorf("failed to parse private key: %w", err)
		}

		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}

	authMethods = append(authMethods, ssh.Password(s.Password))

	if s.HostKey != "" {
		hostKey, err := ssh.ParsePublicKey([]byte(s.HostKey))
		if err != nil {
			return fmt.Errorf("failed to parse host key: %w", err)
		}

		hostKeyCallback = ssh.FixedHostKey(hostKey)
	} else {
		//nolint:gosec // ignore the InsecureIgnoreHostKey warning, it is only used as a fallback
		hostKeyCallback = ssh.InsecureIgnoreHostKey()
	}

	s.config = &ssh.ClientConfig{
		User:              s.User,
		Auth:              authMethods,
		HostKeyCallback:   hostKeyCallback,
		HostKeyAlgorithms: s.HostKeyAlgorithms,
	}

	return nil
}

func (s *SSH) Deinit(_ context.Context) error {
	return nil
}

// Run executes the single command-string in args on the DUT over a fresh SSH
// connection and prints the command's combined stdout and stderr to the
// session. The connection is opened and closed within the call, so Run is
// non-interactive. Exactly one argument is required; any partial output
// produced before a command failure is still printed.
func (s *SSH) Run(ctx context.Context, sesh module.Session, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing command-string")
	}

	if len(args) > 1 {
		return fmt.Errorf("too many arguments - if the command-string contains spaces or special characters, quote it")
	}

	l := log.FromContext(ctx)
	l.Debug(fmt.Sprintf("dialing %s@%s", s.User, s.addr))

	// Dial with ctx so a cancelled Run does not block on an unreachable host.
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.addr)
	if err != nil {
		return fmt.Errorf("failed to dial SSH server: %w", err)
	}

	// The SSH handshake and command run are not ctx-aware on their own; closing
	// the connection on cancellation unblocks a blocked handshake, NewSession or
	// CombinedOutput. The watcher exits when Run returns, so it does not outlive
	// the call.
	runDone := make(chan struct{})
	defer close(runDone)

	go func() {
		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-runDone:
		}
	}()

	sshConn, chans, reqs, err := ssh.NewClientConn(conn, s.addr, s.config)
	if err != nil {
		_ = conn.Close()

		return fmt.Errorf("failed to establish SSH connection: %w", err)
	}

	client := ssh.NewClient(sshConn, chans, reqs)
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create SSH session: %w", err)
	}
	defer session.Close()

	l.Info(fmt.Sprintf("executing %q on %s", args[0], s.Host))

	output, err := session.CombinedOutput(args[0])
	if err != nil {
		// Still show any output that might have been generated before the error
		if len(output) > 0 {
			sesh.Print(string(output))
		}

		return fmt.Errorf("failed to execute command: %w", err)
	}

	sesh.Print(string(output))

	return nil
}

// evalConfiguration evaluates the configuration of the SSH module and sets default values if necessary.
func (s *SSH) evalConfiguration() error {
	if s.Host == "" {
		return errors.New("host is required")
	}

	if s.Port == 0 {
		s.Port = 22
	}

	if s.User == "" {
		s.User = "root"
	}

	s.addr = fmt.Sprintf("%s:%d", s.Host, s.Port)

	if s.Password == "" && s.PrivateKey == "" {
		return errors.New("unable to authenticate, either password or private key must be configured")
	}

	// x/crypto drops names it doesn't know without a word.
	known := slices.Concat(ssh.SupportedAlgorithms().HostKeys, ssh.InsecureAlgorithms().HostKeys)
	for _, a := range s.HostKeyAlgorithms {
		if !slices.Contains(known, a) {
			return fmt.Errorf("unknown host key algorithm %q, known: %s", a, strings.Join(known, ", "))
		}
	}

	return nil
}
