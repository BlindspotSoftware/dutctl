// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// dutserver is EXPERIMENTAL! It serves as a relay for dutctl requests to
// multiple registered DUT agents.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/BlindspotSoftware/dutctl/internal/log"
	"github.com/BlindspotSoftware/dutctl/internal/rpc"
	"github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/relay/v1alpha1/relayv1alpha1connect"
	"github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/v1/dutctlv1connect"
)

const (
	addressInfo = `Server address in the format: address[:port], the port defaults to ` + rpc.DefaultPort +
		`; an empty address as in :port means all interfaces`
	logLevelInfo = `Log level: debug, info, warn, or error`
	logJSONInfo  = `Emit logs as JSON instead of human-readable text`
)

func newServer(exitFunc func(int), args []string) *server {
	var svr server

	svr.exit = exitFunc

	f := flag.NewFlagSet(args[0], flag.ExitOnError)
	f.StringVar(&svr.address, "s", "localhost:"+rpc.DefaultPort, addressInfo)
	f.StringVar(&svr.logLevel, "log", "info", logLevelInfo)
	f.BoolVar(&svr.logJSON, "log-json", false, logJSONInfo)

	//nolint:errcheck // flag.Parse never returns an error because of flag.ExitOnError
	f.Parse(args[1:])

	return &svr
}

// server represents the dutserver application.
type server struct {
	exit func(int)

	// flags
	address  string
	logLevel string
	logJSON  bool

	// state
	key *rpc.Key // nil without a place to keep it: the server serves cleartext only
}

type exitCode int

const (
	exit0 exitCode = 0
	exit1 exitCode = 1
)

// cleanup takes care of a graceful shutdown of svr and its running service.
// Afterwards svr.exit is called. If clean-up fails, svr.exit is called with code 1,
// otherwise with provided exitCode.
func (svr *server) cleanup(code exitCode) {
	// TODO: save registered agents to a file, so we can restore them on next start
	svr.exit(int(code))
}

// startRPCService starts the RPC service and serves until ctx is cancelled (a
// signal), draining in-flight requests, or until the server stops on its own. It
// returns the server error, if any; the caller classifies a graceful stop via
// ctx.Err().
func (svr *server) startRPCService(ctx context.Context) error {
	// TODO: load registered DUTs from a file.
	service := &rpcService{
		agents: make(map[string]*agent),
	}

	mux := http.NewServeMux()
	// Register the RPC service handler used by the dutctl client to
	// communicate with the server. dutserver relays the version headers between
	// client and agent (see rpcService.Run).
	path, handler := dutctlv1connect.NewDeviceServiceHandler(service)
	mux.Handle(path, handler)
	// Register the RPC service handler used by dut agents to register themselves
	// and their devices with the server.
	path, handler = relayv1alpha1connect.NewRelayServiceHandler(service)
	mux.Handle(path, handler)

	return rpc.ListenAndServe(ctx, svr.address, svr.key, mux)
}

// loadKey loads the key the server serves TLS with, which it creates on its
// first start. Without a place to keep it, the server serves cleartext only.
func (svr *server) loadKey() error {
	var err error

	svr.key, err = rpc.LoadKey()
	if errors.Is(err, rpc.ErrNoKeyPlace) {
		slog.Warn("serving cleartext only", "err", err)

		return nil
	}

	return err
}

// start orchestrates the dutserver execution.
func (svr *server) start() {
	// Install the process-wide structured logger. Service diagnostics go to
	// stderr; the default scope is "server" and request handlers replace the
	// scope as control enters their subsystem. See package internal/log.
	base := log.New(os.Stderr, log.ParseLevel(svr.logLevel), svr.logJSON)
	slog.SetDefault(log.Scope(base, "server"))

	addr, err := rpc.ListenAddr(svr.address)
	if err != nil {
		slog.Error("invalid address", "err", fmt.Errorf("-s: %w", err))
		svr.cleanup(exit1)
	}

	svr.address = addr

	err = svr.loadKey()
	if err != nil {
		slog.Error("loading the key failed", "err", err)
		svr.cleanup(exit1)
	}

	// A signal (Ctrl-C / SIGTERM / SIGQUIT) cancels ctx, which drives a graceful
	// shutdown: the RPC service drains in-flight requests before returning. This
	// replaces an out-of-band signal handler, so shutdown runs on this goroutine
	// rather than racing the running service.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)
	defer stop()

	// TODO: Load registered agents and their list of DUTs from a file.
	// - Handle name conflicts, e.g., if the same device name is present on multiple registered agents.
	// - The device names over all registered agents should be unique in the for they are maintained in the server.

	err = svr.startRPCService(ctx)
	if ctx.Err() != nil {
		// A signal cancelled ctx: graceful shutdown. A non-nil err means the drain
		// did not fully complete within the grace period, which we accept — the
		// process exit closes what remains.
		if err != nil {
			slog.Warn("graceful shutdown did not fully drain in time", "err", err)
		}

		slog.Info("shutting down")
		svr.cleanup(exit0)
	}

	// Reached only if the server stopped on its own (e.g. failed to bind).
	slog.Error("rpc service stopped", "err", err)
	svr.cleanup(exit1)
}

func main() {
	newServer(os.Exit, os.Args).start()
}
