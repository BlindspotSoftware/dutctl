// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package log_test

import (
	"context"
	"log/slog"
	"os"

	"github.com/BlindspotSoftware/dutctl/internal/log"
)

// A module logs through the logger on the context its Init, Run and Deinit
// get. The agent has scoped it to the module and tagged it with the device,
// command and module, so the module adds only what is its own.
func ExampleFromContext() {
	// The agent's side, done before it calls the module. Its logger comes
	// from New; this one leaves out the time, so that the output is stable.
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}

			return a
		},
	}))
	ctx := log.Into(context.Background(), logger)
	ctx = log.WithScope(log.With(ctx, "device", "board", "module", "gpio-switch"), "module")

	// The module's side, in Init for instance.
	log.FromContext(ctx).Debug("initializing pin", "pin", 17)

	// Output:
	// level=DEBUG msg="[module] initializing pin" device=board module=gpio-switch pin=17
}

// A component tags the logger on its context once, at its boundary: what it
// calls with that context logs with the tags, without passing them on.
func ExampleWith() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}

			return a
		},
	}))
	ctx := log.Into(context.Background(), logger)

	ctx = log.With(ctx, "device", "board", "command", "power")
	powerOn(ctx)

	// Output:
	// level=INFO msg="switching power on" device=board command=power
}

// powerOn stands for code the component calls with its context.
func powerOn(ctx context.Context) {
	log.FromContext(ctx).Info("switching power on")
}

// A scope names the component a record comes from. It is a single label: a
// new scope replaces the one before. The text output puts it before the
// message, and the JSON output of a logger from New carries it as the
// "scope" attribute.
func ExampleWithScope() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}

			return a
		},
	}))
	ctx := log.Into(context.Background(), logger)

	ctx = log.WithScope(ctx, "rpc")
	ctx = log.WithScope(ctx, "session")
	log.FromContext(ctx).Info("console opened")

	// Output:
	// level=INFO msg="[session] console opened"
}
