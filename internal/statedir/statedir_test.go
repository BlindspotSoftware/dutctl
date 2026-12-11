// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package statedir

import "testing"

func TestPath(t *testing.T) {
	tests := []struct {
		name, state, home, want string
	}{
		{"state home", "/state", "/home/ada", "/state/dutctl/history"},
		{"home", "", "/home/ada", "/home/ada/.local/state/dutctl/history"},
		{"relative state home is ignored", "state", "/home/ada", "/home/ada/.local/state/dutctl/history"},
		{"neither", "", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("XDG_STATE_HOME", tt.state)
			t.Setenv("HOME", tt.home)

			if got := Path("history"); got != tt.want {
				t.Errorf("Path(%q) = %q, want %q", "history", got, tt.want)
			}
		})
	}
}
