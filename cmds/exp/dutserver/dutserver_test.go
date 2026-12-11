// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Without a place to keep a key, the server goes on without one and serves
// cleartext only.
func TestNoPlaceForAKeyLeavesTheServerWithoutOne(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("HOME", "")

	svr := &server{}
	if err := svr.loadKey(); err != nil || svr.key != nil {
		t.Errorf("loadKey() = %v with key %v, want nil and no key", err, svr.key)
	}
}

// A key the server cannot load ends the startup with exit code 1.
func TestBrokenKeyEndsTheServerStartup(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)

	path := filepath.Join(state, "dutctl", "key.pem")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}

	code := make(chan int, 1)

	go func() {
		exit := func(c int) {
			code <- c

			runtime.Goexit()
		}

		newServer(exit, []string{"dutserver", "-log", "error", "-s", "127.0.0.1:0"}).start()
	}()

	select {
	case got := <-code:
		if got != 1 {
			t.Errorf("exit code = %d, want 1", got)
		}
	case <-time.After(time.Minute):
		t.Fatal("the server did not exit")
	}
}
