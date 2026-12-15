// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package time

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/BlindspotSoftware/dutctl/internal/log"
	"github.com/BlindspotSoftware/dutctl/pkg/module"
)

func init() {
	module.Register(module.Record{
		ID:  "time-wait",
		New: func() module.Module { return &Wait{} },
	})
}

// DefaultDuration is the default duration for the Wait module if none is set via configuration
// or provided via the command line.
const DefaultDuration = "1s"

// Wait is a module that waits for a specified amount of time.
type Wait struct {
	Duration string // Duration is the amount of time to wait. Must conform to time.ParseDuration.
	duration time.Duration
}

// Ensure implementing the Module interface.
var _ module.Module = &Wait{}

const abstract = `Wait for a certain amount of time
`
const usage = `
SYNOPSIS:
	time-wait [duration]

`
const description1 = `
Pass a duration as the first argument. If no duration is passed, the configured duration is used.
`

const description2 = `
A duration string is a possibly signed sequence of decimal numbers, each with optional fraction
and a unit suffix, such as "300ms", "-1.5h" or "2h45m".
Valid time units are "ns", "us" (or "µs"), "ms", "s", "m", "h".`

func (w *Wait) Help() string {
	help := strings.Builder{}
	help.WriteString(abstract)
	help.WriteString(usage)
	help.WriteString(description1)
	fmt.Fprintf(&help, "Configured duration is %s\n", w.duration)
	help.WriteString(description2)

	return help.String()
}

// Init parses the configured Duration into an internal value, defaulting to
// DefaultDuration when Duration is unset. It returns the error from
// time.ParseDuration if the configured value is not a valid duration string.
func (w *Wait) Init(ctx context.Context) error {
	if w.Duration == "" {
		w.Duration = DefaultDuration
		log.FromContext(ctx).Debug("no duration configured, using default " + DefaultDuration)
	}

	d, err := time.ParseDuration(w.Duration)
	if err != nil {
		return err
	}

	w.duration = d

	return nil
}

func (w *Wait) Deinit(_ context.Context) error {
	return nil
}

// Run waits for the given duration and then returns. If args[0] is present it is
// parsed as the wait duration and overrides the value set during Init; otherwise
// the configured (or default) duration is used.
//
// The wait honors ctx: if ctx is cancelled before the duration elapses, Run
// returns ctx.Err() instead of waiting out the full duration.
func (w *Wait) Run(ctx context.Context, s module.Session, args ...string) error {
	var duration time.Duration

	// Override default duration or configured duration with value passed via cmd line.
	if len(args) > 0 {
		d, err := time.ParseDuration(args[0])
		if err != nil {
			return err
		}

		duration = d
	} else {
		duration = w.duration
	}

	s.Printf("Waiting for %s\n", duration)
	log.FromContext(ctx).Info(fmt.Sprintf("waiting for %s", duration))

	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
