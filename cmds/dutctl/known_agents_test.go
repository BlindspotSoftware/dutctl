// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/BlindspotSoftware/dutctl/internal/rpc"
)

// pinA and pinB are well-formed pins that match no keys. pinB ends in A: the
// last of 43 base64 characters carries 4 bits only.
var (
	pinA = "sha256:" + strings.Repeat("A", 43)
	pinB = "sha256:" + strings.Repeat("B", 42) + "A"
)

// logTo sends what is logged while t runs to the buffer it returns.
func logTo(t *testing.T) *bytes.Buffer {
	t.Helper()

	prev := slog.Default()
	t.Cleanup(func() { slog.SetDefault(prev) })

	var buf bytes.Buffer

	slog.SetDefault(slog.New(newCLIHandler(&buf, logModeDebug, false)))

	return &buf
}

// knownAgentsIn gives t a state directory of its own and returns the path of
// its known_agents.
func knownAgentsIn(t *testing.T) string {
	t.Helper()

	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)

	return filepath.Join(state, "dutctl", knownAgentsFile)
}

// The first key an agent shows is trusted, kept and warned about with the
// address to pin it; from then on that key passes without a word, and another
// one fails, naming the line that trusts the first.
func TestKnownAgentsTrustTheFirstKey(t *testing.T) {
	path := knownAgentsIn(t)
	log := logTo(t)

	if err := trustOnFirstUse("rpi:2024", pinA); err != nil {
		t.Fatalf("first use: %v, want the key trusted", err)
	}

	if !strings.Contains(log.String(), "rpi:2024#"+pinA) {
		t.Errorf("first use logged %q, want a warning with the address and its pin", log.String())
	}

	log.Reset()

	if err := trustOnFirstUse("rpi:2024", pinA); err != nil || log.Len() != 0 {
		t.Errorf("the same key again: %v, logged %q, want it trusted without a word", err, log.String())
	}

	err := trustOnFirstUse("rpi:2024", pinB)
	if !errors.Is(err, rpc.ErrWrongKey) || !strings.Contains(err.Error(), "line 1 of "+path) {
		t.Errorf("another key: %v, want ErrWrongKey naming line 1 of %s", err, path)
	}

	if data, err := os.ReadFile(path); err != nil || string(data) != "rpi:2024#"+pinA+"\n" {
		t.Errorf("known_agents = %q, %v, want the first key alone", data, err)
	}

	for name, want := range map[string]os.FileMode{path: 0o600, filepath.Dir(path): 0o700} {
		if info, err := os.Stat(name); err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: %v, want mode %v", name, err, want)
		}
	}
}

// Empty lines, spaces around a line and the case of a host do not count, and
// the first line for an address counts, also a line without the default port,
// as a user may write it.
func TestKnownAgentsReadLinesAsWritten(t *testing.T) {
	path := knownAgentsIn(t)
	text := "\n  RPI#" + pinA + "\r\nrpi:2024#" + pinB + "\n"
	writeFile(t, path, text)

	if err := trustOnFirstUse("rpi:2024", pinA); err != nil {
		t.Errorf("the key of the first line: %v, want it trusted", err)
	}

	if err := trustOnFirstUse("rpi:2024", pinB); !errors.Is(err, rpc.ErrWrongKey) || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("the key of a later line: %v, want ErrWrongKey naming line 2", err)
	}

	if data, _ := os.ReadFile(path); string(data) != text {
		t.Errorf("known_agents = %q, want it unchanged", data)
	}
}

// A line that is no address with a pin, one cut short included, fails every
// check: the agent it names could show any key otherwise.
func TestKnownAgentsFailOnABrokenLine(t *testing.T) {
	path := knownAgentsIn(t)
	text := "rpi:2024#" + pinB[:20] + "\n"
	writeFile(t, path, text)

	err := trustOnFirstUse("rpi:2024", pinA)
	if !errors.Is(err, errKnownAgents) || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("trustOnFirstUse = %v, want errKnownAgents naming line 1", err)
	}

	if data, _ := os.ReadFile(path); string(data) != text {
		t.Errorf("known_agents = %q, want it unchanged", data)
	}
}

// A new line goes on a line of its own after a last line without its newline,
// and both keys stay.
func TestKnownAgentsAppendAfterALineWithoutNewline(t *testing.T) {
	path := knownAgentsIn(t)
	logTo(t)
	writeFile(t, path, "pi:2024#"+pinB)

	if err := trustOnFirstUse("rpi:2024", pinA); err != nil {
		t.Fatalf("first use: %v, want the key trusted", err)
	}

	if data, _ := os.ReadFile(path); string(data) != "pi:2024#"+pinB+"\nrpi:2024#"+pinA+"\n" {
		t.Errorf("known_agents = %q, want each key on a line of its own", data)
	}

	if err := trustOnFirstUse("pi:2024", pinA); !errors.Is(err, rpc.ErrWrongKey) {
		t.Errorf("another key for the first line: %v, want ErrWrongKey", err)
	}
}

// A known_agents that cannot be read fails the check, and counts as one that
// knows the agent.
func TestKnownAgentsUnreadable(t *testing.T) {
	path := knownAgentsIn(t)

	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}

	if err := trustOnFirstUse("rpi:2024", pinA); !errors.Is(err, errKnownAgents) {
		t.Errorf("trustOnFirstUse = %v, want errKnownAgents", err)
	}

	if !knownAgent("rpi:2024") {
		t.Error("knownAgent = false, want true for a file it cannot read")
	}
}

// Clients that meet a new agent at once append one line for it.
func TestKnownAgentsAppendOnceForClientsAtOnce(t *testing.T) {
	path := knownAgentsIn(t)
	logTo(t)

	var wg sync.WaitGroup

	for range 8 {
		wg.Go(func() {
			if err := trustOnFirstUse("rpi:2024", pinA); err != nil {
				t.Errorf("trustOnFirstUse = %v", err)
			}
		})
	}

	wg.Wait()

	if data, err := os.ReadFile(path); err != nil || string(data) != "rpi:2024#"+pinA+"\n" {
		t.Errorf("known_agents = %q, %v, want one line", data, err)
	}
}

// Without a state directory, the key is trusted for this run, with a warning,
// and another key fails for the rest of it.
func TestKnownAgentsWithoutStateDir(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("HOME", "")
	t.Cleanup(func() { clear(trustedForRun) })

	log := logTo(t)

	if err := trustOnFirstUse("rpi:2024", pinA); err != nil {
		t.Errorf("trustOnFirstUse = %v, want the key trusted", err)
	}

	if !strings.Contains(log.String(), "for this run only") {
		t.Errorf("logged %q, want a warning that the key is trusted for this run only", log.String())
	}

	if err := trustOnFirstUse("rpi:2024", pinB); !errors.Is(err, rpc.ErrWrongKey) {
		t.Errorf("another key in the same run: %v, want ErrWrongKey", err)
	}
}
