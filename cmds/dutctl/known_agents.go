// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/BlindspotSoftware/dutctl/internal/rpc"
	"github.com/BlindspotSoftware/dutctl/internal/statedir"
)

// knownAgentsFile is the file in the state directory with the keys of the
// agents dutctl trusts, one address with its pin per line, host:port#pin. Like
// ssh's known_hosts, it holds the key an agent showed first, and only that key
// is trusted from then on.
const knownAgentsFile = "known_agents"

// errKnownAgents is wrapped in the error of a check that cannot read
// known_agents, or finds a line in it that is no address with a pin. The check
// fails then rather than trust a key the file may know another of.
var errKnownAgents = errors.New("cannot check the agent's key against known_agents")

// knownAgentsMu serializes the checks against known_agents and the lines
// appended to it within the process, and guards trustedForRun, the keys
// trusted for this run only by the address of their agent.
//
//nolint:gochecknoglobals // known_agents is one file for all clients of the process, and so is its lock
var (
	knownAgentsMu sync.Mutex
	trustedForRun = map[string]string{}
)

// trustOnFirstUse is the trust of the agent clients of dutctl, for an address
// without a pin (see rpc.NewDeviceClient). It trusts the key the agent at addr
// shows if known_agents names it for addr, and the first key an agent shows:
// it appends that one and warns. Another key fails with an error that matches
// rpc.ErrWrongKey and says which lines to delete if the agent has a new key.
// If it cannot append the key, it trusts it for this run and warns.
func trustOnFirstUse(addr, pin string) error {
	path := statedir.Path(knownAgentsFile)

	knownAgentsMu.Lock()
	defer knownAgentsMu.Unlock()

	if known, ok := trustedForRun[addr]; ok {
		if known != pin {
			return fmt.Errorf("%w: %s shows the key %s, not %s that this run trusts", rpc.ErrWrongKey, addr, pin, known)
		}

		return nil
	}

	data, err := readKnownAgents(path)
	if err != nil {
		return err
	}

	known, line, err := knownPin(data, path, addr)
	if err != nil {
		return err
	}

	switch {
	case line == 0:
		trustNew(path, data, addr, pin)

		return nil
	case known != pin:
		return fmt.Errorf("%w: %s shows the key %s, not %s that line %d of %s trusts; "+
			"if the agent's log shows the new key, delete the lines for %s",
			rpc.ErrWrongKey, addr, pin, known, line, path, addr)
	default:
		return nil
	}
}

// trustNew trusts pin, the key of the agent at addr, which known_agents at path
// has no line for, data being its content. It appends the line and warns, or,
// if it cannot, trusts the key for this run and warns.
func trustNew(path string, data []byte, addr, pin string) {
	pinned := addr + "#" + pin

	entry := pinned + "\n"
	if len(data) > 0 && data[len(data)-1] != '\n' {
		// The last line has no newline; the new one must not run into it.
		entry = "\n" + entry
	}

	err := appendKnownAgent(path, entry)
	if err != nil {
		trustedForRun[addr] = pin

		slog.Warn("trusting the agent's key for this run only", "address", pinned, "err", err)

		return
	}

	slog.Warn("trusting the agent's key on first use", "address", pinned)
}

// knownAgent reports whether known_agents names a key for addr, or cannot tell.
func knownAgent(addr string) bool {
	path := statedir.Path(knownAgentsFile)

	data, err := readKnownAgents(path)
	if err != nil {
		return true
	}

	_, line, err := knownPin(data, path, addr)

	return err != nil || line != 0
}

// readKnownAgents returns the content of the file at path, none if there is no
// file.
func readKnownAgents(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("%w: %w", errKnownAgents, err)
	}

	return data, nil
}

// knownPin returns the pin that data, the content of the file at path, names
// for addr, and the number of its line, 0 if no line names addr. The first line
// for addr counts, its host in any case. It skips empty lines and fails on any
// other that is no address with a pin.
func knownPin(data []byte, path, addr string) (string, int, error) {
	for idx, text := range strings.Split(string(data), "\n") {
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}

		known, err := rpc.DialAddr(text)
		host, pin, pinned := strings.Cut(known, "#")

		if err != nil || !pinned {
			return "", 0, fmt.Errorf("%w: line %d of %s is no address with a pin, fix or delete it", errKnownAgents, idx+1, path)
		}

		if strings.EqualFold(host, addr) {
			return pin, idx + 1, nil
		}
	}

	return "", 0, nil
}

// appendKnownAgent appends entry to the file at path in one write, so the lines
// of two dutctl that append at once stay whole. The directory is private to the
// user, the file as well.
func appendKnownAgent(path, entry string) error {
	const (
		dirMode  = 0o700
		fileMode = 0o600
	)

	if path == "" {
		return errors.New("no place to keep it, set XDG_STATE_HOME or HOME")
	}

	err := os.MkdirAll(filepath.Dir(path), dirMode)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, fileMode)
	if err != nil {
		return err
	}

	_, err = file.WriteString(entry)

	return errors.Join(err, file.Close())
}
