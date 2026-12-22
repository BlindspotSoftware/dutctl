// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/BlindspotSoftware/dutctl/internal/rpc"
	"github.com/BlindspotSoftware/dutctl/pkg/dut"
	"github.com/BlindspotSoftware/dutctl/pkg/module"
	relaypb "github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/relay/v1alpha1"
	"github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/relay/v1alpha1/relayv1alpha1connect"
)

// runAgent runs the agent with args, in a state directory of its own, until it
// calls its exit function and returns the exit code. start never returns on its
// own, so the injected exit function terminates the goroutine via
// runtime.Goexit, which still runs the deferred clean-up in start.
func runAgent(t *testing.T, args ...string) int {
	t.Helper()

	return runAgentIn(t, t.TempDir(), args...)
}

// runAgentIn runs the agent as runAgent does, with state as its state
// directory.
func runAgentIn(t *testing.T, state string, args ...string) int {
	t.Helper()

	t.Setenv("XDG_STATE_HOME", state)

	code := make(chan int, 1)

	go func() {
		exit := func(c int) {
			code <- c

			runtime.Goexit()
		}

		newAgent(io.Discard, exit, append([]string{"dutagent", "-log", "error"}, args...)).start()
	}()

	select {
	case c := <-code:
		return c
	case <-time.After(time.Minute):
		t.Fatal("the agent did not exit")
	}

	return 0
}

func TestExitCodes(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{
			name: "check-config valid",
			args: []string{"-check-config", "-c", filepath.Join("testdata", "valid_config.yaml")},
			want: 0,
		},
		{
			name: "check-config invalid",
			args: []string{"-check-config", "-c", filepath.Join("testdata", "invalid_config_empty_devices.yaml")},
			want: 1,
		},
		{
			name: "check-config missing file",
			args: []string{"-check-config", "-c", filepath.Join("testdata", "does-not-exist.yaml")},
			want: 1,
		},
		{
			name: "server address without host",
			args: []string{"-check-config", "-c", filepath.Join("testdata", "valid_config.yaml"), "-server", ":2024"},
			want: 1,
		},
		{
			name: "malformed listen address",
			args: []string{"-check-config", "-c", filepath.Join("testdata", "valid_config.yaml"), "-a", "a:b:c"},
			want: 1,
		},
		{
			name: "dry-run valid",
			args: []string{"-dry-run", "-c", filepath.Join("testdata", "valid_config.yaml")},
			want: 0,
		},
		{
			name: "dry-run module init fails",
			args: []string{"-dry-run", "-c", filepath.Join("testdata", "invalid_module_init_config.yaml")},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runAgent(t, tt.args...)
			if got != tt.want {
				t.Errorf("exit code: want %d, got %d", tt.want, got)
			}
		})
	}
}

// A configuration check or a dry run creates no key: the key is the service's.
func TestChecksCreateNoKey(t *testing.T) {
	for _, check := range []string{"-check-config", "-dry-run"} {
		t.Run(check, func(t *testing.T) {
			state := t.TempDir()

			if got := runAgentIn(t, state, check, "-c", filepath.Join("testdata", "valid_config.yaml")); got != 0 {
				t.Fatalf("exit code = %d, want 0", got)
			}

			if _, err := os.Stat(filepath.Join(state, "dutctl", "key.pem")); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("key file: %v, want none", err)
			}
		})
	}
}

// A key the agent cannot load ends the startup with exit code 1, and the agent
// leaves the file as it is.
func TestBrokenKeyEndsTheStartup(t *testing.T) {
	state := t.TempDir()
	path := filepath.Join(state, "dutctl", "key.pem")

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := runAgentIn(t, state, "-a", "127.0.0.1:0", "-c", filepath.Join("testdata", "valid_config.yaml")); got != 1 {
		t.Errorf("exit code = %d, want 1", got)
	}

	if data, err := os.ReadFile(path); err != nil || string(data) != "garbage" {
		t.Errorf("key file = %q, %v, want it unchanged", data, err)
	}
}

// Without a place to keep a key, the agent goes on without one and serves
// cleartext only.
func TestNoPlaceForAKeyLeavesTheAgentWithoutOne(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("HOME", "")

	agt := &agent{}
	if err := agt.loadKey(); err != nil || agt.key != nil {
		t.Errorf("loadKey() = %v with key %v, want nil and no key", err, agt.key)
	}
}

// completeAddrs gives both addresses the default port, so the agent listens on
// and registers the completed address. It refuses a dutserver address that
// neither pins a key nor names http://: the agent has nobody to ask whether to
// trust a key.
func TestCompleteAddrs(t *testing.T) {
	pin := "sha256:" + strings.Repeat("A", 43)

	tests := []struct {
		server  string
		want    string
		wantErr bool
	}{
		{server: "dutserver#" + pin, want: "dutserver:2024#" + pin},
		{server: "http://dutserver", want: "http://dutserver:2024"},
		{server: "dutserver", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.server, func(t *testing.T) {
			agt := &agent{address: "0.0.0.0", server: tt.server}

			err := agt.completeAddrs()
			if (err != nil) != tt.wantErr {
				t.Fatalf("completeAddrs = %v, want error: %t", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			if want := "0.0.0.0:2024"; agt.address != want {
				t.Errorf("address = %q, want %q", agt.address, want)
			}

			if agt.server != tt.want {
				t.Errorf("server = %q, want %q", agt.server, tt.want)
			}
		})
	}
}

// stopDuringInitModule sends the agent a stop signal from its Init and, once
// the signal has ended the startup context, returns as a module would that
// ignores its context.
type stopDuringInitModule struct{ lifecycleModule }

func (*stopDuringInitModule) Init(ctx context.Context) error {
	err := syscall.Kill(os.Getpid(), syscall.SIGTERM)
	if err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		return nil
	case <-time.After(5 * time.Second):
		return errors.New("the stop signal did not end the startup context")
	}
}

func init() {
	module.Register(module.Record{ID: "test-stop-during-init", New: func() module.Module { return &stopDuringInitModule{} }})
}

// A stop signal during the startup ends it right after Init, with exit code 0,
// even if a module's Init ignored its context: the agent does not go on to
// register with a dutserver, which at an address nobody listens on would fail
// with exit code 1.
func TestStopSignalDuringStartup(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "cfg.yaml")

	err := os.WriteFile(cfg, []byte(
		"version: 1.0.0-alpha.1\ndevices:\n  dev:\n    cmds:\n      cmd:\n        uses:\n          - module: test-stop-during-init\n",
	), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	got := runAgent(t, "-c", cfg, "-server", "http://127.0.0.1:1")
	if got != 0 {
		t.Errorf("exit code = %d, want 0", got)
	}
}

// A stop signal during the registration with a dutserver ends the startup at
// once, with exit code 0: the registration is cancelled, not waited for.
func TestStopSignalDuringRegistration(t *testing.T) {
	// A dutserver that accepts the registration and, instead of answering,
	// sends the agent the stop signal.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}

		defer conn.Close()

		_ = syscall.Kill(os.Getpid(), syscall.SIGTERM) // a failure shows as a registration that runs its full time
		_, _ = io.Copy(io.Discard, conn)
	}()

	started := time.Now()
	got := runAgent(t, "-c", filepath.Join("testdata", "valid_config.yaml"), "-server", "http://"+ln.Addr().String())

	if got != 0 {
		t.Errorf("exit code = %d, want 0", got)
	}

	if took := time.Since(started); took > registerTimeout/2 {
		t.Errorf("the startup took %v, want the stop signal to end the registration well within registerTimeout", took)
	}
}

// recordingRelay is a RelayService that passes on the address each agent
// registers.
type recordingRelay struct {
	relayv1alpha1connect.UnimplementedRelayServiceHandler

	addrs chan string
}

func (r recordingRelay) Register(
	_ context.Context, req *connect.Request[relaypb.RegisterRequest],
) (*connect.Response[relaypb.RegisterResponse], error) {
	r.addrs <- req.Msg.GetAddress()

	return connect.NewResponse(&relaypb.RegisterResponse{}), nil
}

// An agent with a key registers its address with the pin, so dutserver dials it
// over TLS and checks the key; an agent without one registers its address
// alone.
func TestRegistrationPinsTheKey(t *testing.T) {
	relay := recordingRelay{addrs: make(chan string, 1)}

	mux := http.NewServeMux()
	mux.Handle(relayv1alpha1connect.NewRelayServiceHandler(relay))

	srv := httptest.NewUnstartedServer(mux)
	srv.Config.Protocols = new(http.Protocols)
	srv.Config.Protocols.SetUnencryptedHTTP2(true)
	srv.Start()
	t.Cleanup(srv.Close)

	t.Setenv("XDG_STATE_HOME", t.TempDir())

	key, err := rpc.LoadKey()
	if err != nil {
		t.Fatalf("LoadKey() = %v", err)
	}

	for _, agentKey := range []*rpc.Key{key, nil} {
		agt := &agent{address: "127.0.0.1:2024", server: "http://" + srv.Listener.Addr().String(), key: agentKey}

		err := agt.registerWithServer(context.Background())
		if err != nil {
			t.Fatalf("registerWithServer() = %v", err)
		}

		want := "127.0.0.1:2024"
		if agentKey != nil {
			want += "#" + agentKey.Pin()
		}

		if got := <-relay.addrs; got != want {
			t.Errorf("registered %q, want %q", got, want)
		}
	}
}

// cleanup bounds Deinit: a module whose Deinit ignores its context is left
// behind, and the agent exits with 1 for the unknown state. The parent
// context's shorter deadline stands in for deinitTimeout.
func TestCleanupLeavesStuckModuleBehind(t *testing.T) {
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(slog.DiscardHandler))

	stuck := &stuckDeinitModule{release: make(chan struct{})}
	t.Cleanup(func() { close(stuck.release) })

	agt := &agent{modulesNeedDeinit: true}
	agt.config.Devices = dut.Devlist{"devA": {Cmds: map[string]dut.Command{
		"cmd": {Modules: []dut.Module{wrap("stuck", stuck)}},
	}}}

	code := make(chan int, 1)
	agt.exit = func(c int) {
		code <- c

		runtime.Goexit()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	go agt.cleanup(ctx, exit0)

	select {
	case got := <-code:
		if got != 1 {
			t.Errorf("exit code = %d, want 1 for a Deinit that did not finish", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cleanup waited for a Deinit that ignores its context")
	}
}
