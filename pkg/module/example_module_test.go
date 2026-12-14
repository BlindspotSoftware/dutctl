// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package module_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/BlindspotSoftware/dutctl/internal/log"
	"github.com/BlindspotSoftware/dutctl/internal/test/mock"
	"github.com/BlindspotSoftware/dutctl/pkg/module"
)

// A module package registers each of its modules in an init function. The ID
// is what the agent's configuration names in a command's "uses" list.
func init() {
	module.Register(module.Record{
		ID:  "example-greeter",
		New: func() module.Module { return &Greeter{} },
	})
}

// Greeter greets the name it is passed. Its exported fields are its options:
// the agent sets them from the "with" map of the module in the configuration.
type Greeter struct {
	Greeting string // The word to greet with, such as "Hello".
}

// Help describes the module as it is configured.
func (g *Greeter) Help() string {
	return fmt.Sprintf("Greet someone.\n\nARGUMENTS:\n\t<name>\n\nThe greeting is %q.\n", g.Greeting)
}

// Init checks the options once, when the agent starts, so that a dry run of
// the agent reports a configuration that cannot work.
func (g *Greeter) Init(ctx context.Context) error {
	if g.Greeting == "" {
		return errors.New("option greeting is missing")
	}

	log.FromContext(ctx).Debug("greeter ready", "greeting", g.Greeting)

	return nil
}

// Deinit releases what Init allocated. Greeter allocates nothing.
func (g *Greeter) Deinit(_ context.Context) error {
	return nil
}

// Run carries out the command with the user's arguments and talks to the user
// through the session.
func (g *Greeter) Run(ctx context.Context, s module.Session, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("want one name, got %d arguments", len(args))
	}

	log.FromContext(ctx).Info("greeting", "name", args[0])
	s.Printf("%s, %s!\n", g.Greeting, args[0])

	return nil
}

// This example is a whole module: its type, the four methods of the Module
// interface and its registration. The example itself does what the agent does
// with it, with a mock session in place of the agent's session.
func Example() {
	ctx := context.Background()

	// The agent creates the module by its ID, sets the options of the
	// configuration on its fields and initializes it once.
	mod, err := module.New("example-greeter")
	if err != nil {
		fmt.Println(err)

		return
	}

	mod.(*Greeter).Greeting = "Hello"

	if err := mod.Init(ctx); err != nil {
		fmt.Println(err)

		return
	}

	// A user runs the command: dutctl <device> <command> Ada.
	s := &mock.Session{}
	if err := mod.Run(ctx, s, "Ada"); err != nil {
		fmt.Println(err)
	}

	fmt.Print(s.PrintText)

	// The agent deinitializes the module when it stops.
	if err := mod.Deinit(ctx); err != nil {
		fmt.Println(err)
	}

	// Output:
	// Hello, Ada!
}
