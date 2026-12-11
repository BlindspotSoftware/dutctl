// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
package dut

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/BlindspotSoftware/dutctl/pkg/module"
)

func TestNames(t *testing.T) {
	devs := Devlist{
		"device3": {},
		"device1": {},
		"device2": {},
	}

	result := devs.Names()

	expected := []string{"device1", "device2", "device3"}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestCmdNames(t *testing.T) {
	devs := Devlist{
		"device1": {Cmds: map[string]Command{
			"cmd3": {},
			"cmd1": {},
			"cmd2": {},
		}},
		"device2": {Cmds: map[string]Command{}},
	}

	tests := []struct {
		name     string
		device   string
		expected []string
		err      error
	}{
		{
			name:     "device found with commands",
			device:   "device1",
			expected: []string{"cmd1", "cmd2", "cmd3"},
			err:      nil,
		},
		{
			name:     "device found with no commands",
			device:   "device2",
			expected: []string{},
			err:      nil,
		},
		{
			name:     "device not found",
			device:   "device3",
			expected: []string{},
			err:      ErrDeviceNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := devs.CmdNames(tt.device)
			if !reflect.DeepEqual(result, tt.expected) || !errors.Is(err, tt.err) {
				t.Errorf("expected %v, %v; got %v, %v", tt.expected, tt.err, result, err)
			}
		})
	}
}

func TestFindCmd(t *testing.T) {
	devs := Devlist{
		"device1": Device{
			Cmds: map[string]Command{
				"cmd1": {
					Modules: []Module{
						{
							Config: ModuleConfig{
								Passthrough: true,
							},
						},
					},
				},
				"cmd2": {
					Modules: []Module{},
				},
				"cmd3": {
					Modules: []Module{
						{
							Config: ModuleConfig{
								Passthrough: true,
							},
						},
						{
							Config: ModuleConfig{
								Passthrough: true,
							},
						},
					},
				},
			},
		},
	}

	tests := []struct {
		name    string
		device  string
		command string
		wantDev Device
		wantCmd Command
		err     error
	}{
		{
			name:    "device and command found",
			device:  "device1",
			command: "cmd1",
			wantDev: devs["device1"],
			wantCmd: devs["device1"].Cmds["cmd1"],
			err:     nil,
		},
		{
			name:    "device found, command not found",
			device:  "device1",
			command: "nonexistent",
			wantDev: devs["device1"],
			wantCmd: Command{},
			err:     ErrCommandNotFound,
		},
		{
			name:    "device not found",
			device:  "device2",
			command: "cmd1",
			wantDev: Device{},
			wantCmd: Command{},
			err:     ErrDeviceNotFound,
		},
		{
			name:    "invalid command with no modules",
			device:  "device1",
			command: "cmd2",
			wantDev: devs["device1"],
			wantCmd: devs["device1"].Cmds["cmd2"],
			err:     ErrNoModules,
		},
		{
			name:    "invalid command with multiple passthrough modules",
			device:  "device1",
			command: "cmd3",
			wantDev: devs["device1"],
			wantCmd: devs["device1"].Cmds["cmd3"],
			err:     ErrMultiplePassthroughModules,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resultDev, resultCmd, err := devs.FindCmd(tt.device, tt.command)
			if !reflect.DeepEqual(resultDev, tt.wantDev) || !reflect.DeepEqual(resultCmd, tt.wantCmd) || !errors.Is(err, tt.err) {
				t.Errorf("expected %v, %v, %v; got %v, %v, %v", tt.wantDev, tt.wantCmd, tt.err, resultDev, resultCmd, err)
			}
		})
	}
}

func TestFind(t *testing.T) {
	devs := Devlist{
		"device1": {Cmds: map[string]Command{"cmd1": {}}},
		"device2": {Cmds: map[string]Command{"cmd2": {}}},
	}

	tests := []struct {
		name    string
		device  string
		wantDev Device
		err     error
	}{
		{
			name:    "device found",
			device:  "device1",
			wantDev: devs["device1"],
			err:     nil,
		},
		{
			name:    "device not found",
			device:  "device3",
			wantDev: Device{},
			err:     ErrDeviceNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dev, err := devs.Find(tt.device)
			if !reflect.DeepEqual(dev, tt.wantDev) || !errors.Is(err, tt.err) {
				t.Errorf("expected %v, %v; got %v, %v", tt.wantDev, tt.err, dev, err)
			}
		})
	}
}

func TestAllModules(t *testing.T) {
	devs := Devlist{
		"device1": {Cmds: map[string]Command{
			"cmd1": {Modules: []Module{
				{Config: ModuleConfig{Name: "modA"}},
				{Config: ModuleConfig{Name: "modB"}},
			}},
			"cmd2": {Modules: []Module{
				{Config: ModuleConfig{Name: "modC"}},
			}},
		}},
		"device2": {Cmds: map[string]Command{
			"cmd3": {Modules: []Module{
				{Config: ModuleConfig{Name: "modD"}},
			}},
		}},
	}

	// AllModules yields every module across all devices/commands; iteration order
	// is unspecified (map iteration), so compare as a set keyed by location.
	type key struct{ dev, cmd, mod string }

	want := map[key]bool{
		{"device1", "cmd1", "modA"}: true,
		{"device1", "cmd1", "modB"}: true,
		{"device1", "cmd2", "modC"}: true,
		{"device2", "cmd3", "modD"}: true,
	}

	got := make(map[key]bool)
	count := 0

	for ref := range devs.AllModules() {
		got[key{ref.Device, ref.Command, ref.Module.Config.Name}] = true
		count++
	}

	if count != len(want) {
		t.Errorf("expected %d modules, iterated %d", len(want), count)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("module set mismatch:\n want %v\n  got %v", want, got)
	}
}

func TestAllModulesEarlyStop(t *testing.T) {
	devs := Devlist{
		"device1": {Cmds: map[string]Command{
			"cmd1": {Modules: []Module{
				{Config: ModuleConfig{Name: "modA"}},
				{Config: ModuleConfig{Name: "modB"}},
				{Config: ModuleConfig{Name: "modC"}},
			}},
		}},
	}

	// Breaking out of the range must stop iteration (the yield contract).
	seen := 0

	for range devs.AllModules() {
		seen++

		break
	}

	if seen != 1 {
		t.Errorf("expected iteration to stop after 1, saw %d", seen)
	}
}

func TestModuleArgs(t *testing.T) {
	tests := []struct {
		name        string
		cmd         Command
		runtimeArgs []string
		want        [][]string
		err         error
	}{
		{
			name: "single passthrough module gets runtime args",
			cmd: Command{Modules: []Module{
				{Config: ModuleConfig{Passthrough: true}},
			}},
			runtimeArgs: []string{"a", "b"},
			want:        [][]string{{"a", "b"}},
		},
		{
			name: "non-passthrough gets static args",
			cmd: Command{Modules: []Module{
				{Config: ModuleConfig{Args: []string{"x"}}},
			}},
			runtimeArgs: []string{"a"},
			want:        nil,
			err:         ErrNoReceiverForArgs,
		},
		{
			name: "mixed passthrough and non-passthrough",
			cmd: Command{Modules: []Module{
				{Config: ModuleConfig{Passthrough: true}},
				{Config: ModuleConfig{Args: []string{"static1", "static2"}}},
			}},
			runtimeArgs: []string{"run1"},
			want:        [][]string{{"run1"}, {"static1", "static2"}},
		},
		{
			name: "template substitution in non-passthrough module",
			cmd: Command{
				Args: []ArgDecl{
					{Name: "file", Desc: "Input file"},
					{Name: "device", Desc: "Device ID"},
				},
				Modules: []Module{
					{Config: ModuleConfig{Passthrough: true}},
					{Config: ModuleConfig{Args: []string{"flash", "${file}", "--device=${device}"}}},
				},
			},
			runtimeArgs: []string{"firmware.bin", "dev123"},
			want:        [][]string{{"firmware.bin", "dev123"}, {"flash", "firmware.bin", "--device=dev123"}},
		},
		{
			name:        "empty modules",
			cmd:         Command{},
			runtimeArgs: []string{"a"},
			want:        nil,
			err:         ErrNoReceiverForArgs,
		},
		{
			name: "error when runtime args provided but no passthrough module",
			cmd: Command{Modules: []Module{
				{Config: ModuleConfig{}},
			}},
			runtimeArgs: []string{"a"},
			want:        nil,
			err:         ErrNoReceiverForArgs,
		},
		{
			name: "passthrough module with no runtime args",
			cmd: Command{Modules: []Module{
				{Config: ModuleConfig{Passthrough: true}},
			}},
			runtimeArgs: nil,
			want:        [][]string{nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.cmd.ModuleArgs(tt.runtimeArgs)
			if !reflect.DeepEqual(result, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, result)
			}

			if tt.err != nil && !errors.Is(err, tt.err) {
				t.Errorf("expected error %v, got %v", tt.err, err)
			} else if tt.err == nil && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		})
	}
}

// helpModule is a minimal test double implementing module.Module for HelpText tests.
type helpModule struct {
	text string
}

func (m *helpModule) Help() string                                               { return m.text }
func (m *helpModule) Init(_ context.Context) error                               { return nil }
func (m *helpModule) Deinit(_ context.Context) error                             { return nil }
func (m *helpModule) Run(_ context.Context, _ module.Session, _ ...string) error { return nil }

func TestHelpText(t *testing.T) {
	tests := []struct {
		name     string
		cmd      Command
		wantText string
	}{
		{
			name:     "no modules",
			cmd:      Command{},
			wantText: "Command with 0 module(s): ",
		},
		{
			name: "passthrough module exists",
			cmd: Command{Modules: []Module{
				{
					Module: &helpModule{text: "usage: flash <image>"},
					Config: ModuleConfig{Name: "flash", Passthrough: true},
				},
			}},
			wantText: "usage: flash <image>",
		},
		{
			name: "no passthrough module",
			cmd: Command{Modules: []Module{
				{
					Module: &helpModule{text: "helper"},
					Config: ModuleConfig{Name: "helper"},
				},
			}},
			wantText: "Command with 1 module(s): helper",
		},
		{
			name: "multiple modules without passthrough",
			cmd: Command{Modules: []Module{
				{
					Module: &helpModule{text: "setup"},
					Config: ModuleConfig{Name: "setup"},
				},
				{
					Module: &helpModule{text: "cleanup"},
					Config: ModuleConfig{Name: "cleanup"},
				},
			}},
			wantText: "Command with 2 module(s): setup, cleanup",
		},
		{
			name: "passthrough among multiple modules",
			cmd: Command{Modules: []Module{
				{
					Module: &helpModule{text: "helper"},
					Config: ModuleConfig{Name: "helper"},
				},
				{
					Module: &helpModule{text: "passthrough help"},
					Config: ModuleConfig{Name: "pt", Passthrough: true},
				},
			}},
			wantText: "passthrough help",
		},
		{
			name: "description before the passthrough module's help",
			cmd: Command{
				Desc: "Flash the BIOS chip",
				Modules: []Module{
					{
						Module: &helpModule{text: "usage: flash <image>"},
						Config: ModuleConfig{Name: "flash", Passthrough: true},
					},
				},
			},
			wantText: "Flash the BIOS chip\n\nusage: flash <image>",
		},
		{
			name: "description before the module overview",
			cmd: Command{
				Desc: "Switch write protection on",
				Modules: []Module{
					{
						Module: &helpModule{text: "switch"},
						Config: ModuleConfig{Name: "demo-switch"},
					},
				},
			},
			wantText: "Switch write protection on\n\nCommand with 1 module(s): demo-switch",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := tt.cmd.HelpText()
			if text != tt.wantText {
				t.Errorf("text: expected %q, got %q", tt.wantText, text)
			}
		})
	}
}
