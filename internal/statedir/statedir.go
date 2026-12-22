// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package statedir finds where the dutctl programs keep what they remember
// between runs, such as the history of the TUI.
package statedir

import (
	"os"
	"path/filepath"
)

// Path returns where the state file name lives: $XDG_STATE_HOME/dutctl/name,
// by default under $HOME/.local/state, or "" without either. A relative
// XDG_STATE_HOME is ignored.
func Path(name string) string {
	dir := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(dir) {
		home := os.Getenv("HOME")
		if home == "" {
			return ""
		}

		dir = filepath.Join(home, ".local", "state")
	}

	return filepath.Join(dir, "dutctl", name)
}
