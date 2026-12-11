// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssh

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BlindspotSoftware/dutctl/internal/test/mock"
	"golang.org/x/crypto/ssh"
)

// offeredByRun runs s against a fake SSH server and returns the host key algorithms Run offered.
func offeredByRun(t *testing.T, s *SSH) []string {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	offered := make(chan []string, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			offered <- nil
			return
		}
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(10 * time.Second))
		offered <- hostKeyAlgorithmsOffered(c)
	}()

	s.Host, s.Port, s.Password = "127.0.0.1", ln.Addr().(*net.TCPAddr).Port, "secret"
	if err := s.Init(t.Context()); err != nil {
		t.Fatalf("Init: %v", err)
	}

	if err := s.Run(t.Context(), &mock.Session{}, "true"); err == nil {
		t.Fatal("Run returned nil, want an error: the fake server hangs up after the key exchange init")
	}
	ln.Close() // so a Run that never dialed doesn't leave Accept waiting

	return <-offered
}

func TestRunOffersAllHostKeyAlgorithmsByDefault(t *testing.T) {
	got := offeredByRun(t, &SSH{})
	for _, want := range ssh.SupportedAlgorithms().HostKeys {
		if !slices.Contains(got, want) {
			t.Errorf("offered %v, want %s among them", got, want)
		}
	}
}

func TestRunOffersTheConfiguredHostKeyAlgorithms(t *testing.T) {
	want := []string{ssh.KeyAlgoED25519, ssh.KeyAlgoRSASHA256, ssh.KeyAlgoRSA}
	if got := offeredByRun(t, &SSH{HostKeyAlgorithms: want}); !slices.Equal(got, want) {
		t.Fatalf("offered %v, want %v", got, want)
	}
}

func TestInitRefusesUnknownHostKeyAlgorithms(t *testing.T) {
	s := &SSH{Host: "dut", Password: "secret", HostKeyAlgorithms: []string{ssh.KeyAlgoED25519, "ssh-ed2559"}}

	err := s.Init(t.Context())
	if err == nil || !strings.Contains(err.Error(), `unknown host key algorithm "ssh-ed2559"`) {
		t.Fatalf("Init: %v, want an error naming ssh-ed2559", err)
	}
}

// hostKeyAlgorithmsOffered greets the client and returns the host key algorithms of its KEXINIT.
func hostKeyAlgorithmsOffered(conn net.Conn) []string {
	if _, err := io.WriteString(conn, "SSH-2.0-fake\r\n"); err != nil {
		return nil
	}

	r := bufio.NewReader(conn)
	if _, err := r.ReadString('\n'); err != nil {
		return nil
	}

	var header [5]byte // packet length, padding length
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil
	}

	n := binary.BigEndian.Uint32(header[:4])
	if n <= uint32(header[4]) || n > 1<<16 {
		return nil
	}

	packet := make([]byte, n-1)
	if _, err := io.ReadFull(r, packet); err != nil {
		return nil
	}

	var kexInit struct {
		Cookie                  [16]byte `sshtype:"20"`
		KexAlgos                []string
		ServerHostKeyAlgos      []string
		CiphersClientServer     []string
		CiphersServerClient     []string
		MACsClientServer        []string
		MACsServerClient        []string
		CompressionClientServer []string
		CompressionServerClient []string
		LanguagesClientServer   []string
		LanguagesServerClient   []string
		FirstKexFollows         bool
		Reserved                uint32
	}
	if err := ssh.Unmarshal(packet[:len(packet)-int(header[4])], &kexInit); err != nil {
		return nil
	}

	return kexInit.ServerHostKeyAlgos
}

// TestRunEndsOnCancelDuringHandshake checks that a cancelled Run returns while
// the host has accepted the connection but never answers the SSH handshake.
func TestRunEndsOnCancelDuringHandshake(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	accepted := make(chan net.Conn, 1)
	go func() {
		c, err := ln.Accept()
		if err == nil {
			accepted <- c
		}
	}()

	s := &SSH{Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, Password: "secret"}
	if err := s.Init(t.Context()); err != nil {
		t.Fatalf("Init: %v", err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx, &mock.Session{}, "true") }()

	c := <-accepted
	defer c.Close()

	cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Run returned nil after cancel, want an error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}
