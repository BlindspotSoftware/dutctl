// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package output

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestWriteMetadata(t *testing.T) {
	tests := []struct {
		name       string
		verbose    bool
		metadata   map[string]string
		wantOutput string
	}{
		{
			name:       "no metadata",
			verbose:    true,
			metadata:   map[string]string{},
			wantOutput: "",
		},
		{
			name:       "not verbose",
			verbose:    false,
			metadata:   map[string]string{"server": "localhost:1024", "msg": "test message"},
			wantOutput: "",
		},
		{
			name:    "server only",
			verbose: true,
			metadata: map[string]string{
				"server": "localhost:1024",
			},
			wantOutput: "# connected to localhost:1024\n",
		},
		{
			name:    "message only",
			verbose: true,
			metadata: map[string]string{
				"msg": "test message",
			},
			wantOutput: "# (test message)\n",
		},
		{
			name:    "device only",
			verbose: true,
			metadata: map[string]string{
				"device": "device1",
			},
			wantOutput: "# device \"device1\"\n",
		},
		{
			name:    "command only",
			verbose: true,
			metadata: map[string]string{
				"command": "status",
			},
			wantOutput: "# executing 'status'\n",
		},
		{
			name:    "command with args",
			verbose: true,
			metadata: map[string]string{
				"command": "flash",
				"args":    "firmware.bin",
			},
			wantOutput: "# executing 'flash firmware.bin'\n",
		},
		{
			name:    "device and command",
			verbose: true,
			metadata: map[string]string{
				"device":  "device1",
				"command": "power",
			},
			wantOutput: "# device \"device1\" executing 'power'\n",
		},
		{
			name:    "device with command",
			verbose: true,
			metadata: map[string]string{
				"device":  "device1",
				"command": "status",
			},
			wantOutput: "# device \"device1\" executing 'status'\n",
		},
		{
			name:    "device with command and args",
			verbose: true,
			metadata: map[string]string{
				"device":  "device1",
				"command": "exec",
				"args":    "--verbose",
			},
			wantOutput: "# device \"device1\" executing 'exec --verbose'\n",
		},
		{
			name:    "server with device and command",
			verbose: true,
			metadata: map[string]string{
				"server":  "localhost:1024",
				"device":  "device1",
				"command": "status",
			},
			wantOutput: "# connected to localhost:1024 device \"device1\" executing 'status'\n",
		},
		{
			name:    "full known key sentence",
			verbose: true,
			metadata: map[string]string{
				"server":  "localhost:1024",
				"msg":     "test message",
				"device":  "device1",
				"command": "exec",
				"args":    "--verbose",
			},
			wantOutput: "# connected to localhost:1024 (test message) device \"device1\" executing 'exec --verbose'\n",
		},
		{
			name:    "only other keys",
			verbose: true,
			metadata: map[string]string{
				"key1": "value1",
				"key2": "value2",
				"key3": "value3",
			},
			wantOutput: "# key1: value1\n# key2: value2\n# key3: value3\n",
		},
		{
			name:    "mixed known and other keys",
			verbose: true,
			metadata: map[string]string{
				"server":  "localhost:1024",
				"device":  "device1",
				"command": "exec",
				"key1":    "value1",
				"key2":    "value2",
				"key3":    "value3",
			},
			wantOutput: "# connected to localhost:1024 device \"device1\" executing 'exec'\n# key1: value1\n# key2: value2\n# key3: value3\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			formatter := &TextFormatter{
				stdout:        &buf,
				stderr:        &buf, // Using same buffer for simplicity
				verbose:       tt.verbose,
				metadataCache: make(map[string]string), // Initialize the metadata cache map
			}

			content := Content{
				Type:     TypeGeneral,
				Data:     "test data",
				Metadata: tt.metadata,
			}

			formatter.writeMetadata(content, &buf)

			if got := buf.String(); got != tt.wantOutput {
				t.Errorf("writeMetadata() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

// TestMetadataCaching verifies the TextFormatter metadata caching:
//
//	metadata is printed on the first write
//	the same metadata is suppressed on later writes to the same writer
//	metadata is printed again when it changes
//	metadata is printed when switching between stdout and stderr
//	metadata is printed after the cache is cleared
func TestMetadataCaching(t *testing.T) {
	// Create buffers for stdout and stderr
	stdoutBuf := &bytes.Buffer{}
	stderrBuf := &bytes.Buffer{}

	// Create formatter with our buffers
	formatter := newTextFormatter(Config{
		Stdout:  stdoutBuf,
		Stderr:  stderrBuf,
		Verbose: true,
	})

	// Test case 1: First write includes metadata
	content1 := Content{
		Metadata: map[string]string{
			"server":  "test-server",
			"device":  "test-device",
			"command": "test-command",
		},
		Data:    "First message",
		Type:    TypeGeneral,
		IsError: false,
	}
	formatter.WriteContent(content1)
	firstOutput := stdoutBuf.String()

	// Test case 2: Second write with same metadata does not include metadata
	content2 := Content{
		Metadata: map[string]string{
			"server":  "test-server",
			"device":  "test-device",
			"command": "test-command",
		},
		Data:    "Second message with same metadata",
		Type:    TypeGeneral,
		IsError: false,
	}
	formatter.WriteContent(content2)
	secondOutput := stdoutBuf.String()[len(firstOutput):] // Get just the new content

	// Test case 3: Third write with different metadata includes new metadata
	content3 := Content{
		Metadata: map[string]string{
			"server":  "different-server",
			"device":  "test-device",
			"command": "test-command",
		},
		Data:    "Third message with different metadata",
		Type:    TypeGeneral,
		IsError: false,
	}
	formatter.WriteContent(content3)
	thirdOutput := stdoutBuf.String()[len(firstOutput)+len(secondOutput):] // Get just the newest content

	// Test case 4: Writing to stderr includes metadata even with same content
	errorContent := Content{
		Metadata: map[string]string{
			"server":  "different-server",
			"device":  "test-device",
			"command": "test-command",
		},
		Data:    "Error message",
		Type:    TypeGeneral,
		IsError: true, // This will make it write to stderr
	}
	formatter.WriteContent(errorContent)
	stderrOutput := stderrBuf.String()

	// Test case 5: Back to stdout also includes metadata because writer changed
	stdoutAgainContent := Content{
		Metadata: map[string]string{
			"server":  "different-server",
			"device":  "test-device",
			"command": "test-command",
		},
		Data:    "Back to stdout",
		Type:    TypeGeneral,
		IsError: false,
	}
	formatter.WriteContent(stdoutAgainContent)
	fourthOutput := stdoutBuf.String()[len(firstOutput)+len(secondOutput)+len(thirdOutput):] // Get newest content

	// Test case 6: Clearing cache causes metadata to be printed again
	formatter.clearMetadataCache()

	clearCacheContent := Content{
		Metadata: map[string]string{
			"server":  "different-server",
			"device":  "test-device",
			"command": "test-command",
		},
		Data:    "After cache clear",
		Type:    TypeGeneral,
		IsError: false,
	}
	formatter.WriteContent(clearCacheContent)
	fifthOutput := stdoutBuf.String()[len(firstOutput)+len(secondOutput)+len(thirdOutput)+len(fourthOutput):] // Get newest content

	// Verify test case 1: First output contains metadata (with # prefix)
	if !strings.Contains(firstOutput, "# ") || !strings.Contains(firstOutput, "test-server") || !strings.Contains(firstOutput, "test-device") || !strings.Contains(firstOutput, "test-command") {
		t.Errorf("First output should contain metadata with # prefix. Got: %q", firstOutput)
	}

	// Verify test case 2: Second output does NOT contain metadata (cached)
	if strings.Contains(secondOutput, "test-server") || strings.Contains(secondOutput, "test-device") || strings.Contains(secondOutput, "test-command") {
		t.Errorf("Second output should NOT contain metadata (should be cached). Got: %q", secondOutput)
	} else if !strings.Contains(secondOutput, "Second message") {
		t.Errorf("Second output missing message content. Got: %q", secondOutput)
	}

	// Verify test case 3: Third output contains changed metadata (with # prefix)
	if !strings.Contains(thirdOutput, "# ") || !strings.Contains(thirdOutput, "different-server") {
		t.Errorf("Third output missing expected changed metadata with # prefix. Got: %q", thirdOutput)
	}

	// Verify test case 4: Stderr output includes metadata (with # prefix)
	if !strings.Contains(stderrOutput, "# ") || !strings.Contains(stderrOutput, "different-server") {
		t.Errorf("Stderr output missing expected metadata with # prefix. Got: %q", stderrOutput)
	}

	// Verify test case 5: Fourth output includes metadata due to writer change (with # prefix)
	if !strings.Contains(fourthOutput, "# ") || !strings.Contains(fourthOutput, "different-server") {
		t.Errorf("Fourth output should include metadata (with # prefix) due to writer change. Got: %q", fourthOutput)
	}

	// Verify test case 6: Fifth output includes metadata due to cache clear (with # prefix)
	if !strings.Contains(fifthOutput, "# ") || !strings.Contains(fifthOutput, "different-server") {
		t.Errorf("Fifth output should include metadata (with # prefix) due to cache clear. Got: %q", fifthOutput)
	}
}

func TestWriteDeviceList(t *testing.T) {
	stdout := &bytes.Buffer{}
	// NoColor for deterministic output: the muted lock annotation is asserted
	// without ANSI codes interleaving with the bracket text.
	formatter := newTextFormatter(Config{Stdout: stdout, Stderr: &bytes.Buffer{}, NoColor: true})

	formatter.WriteContent(Content{
		Type: TypeDeviceList,
		Data: []DeviceEntry{
			{Name: "my-board", Locked: true, Owner: "alice@host", ExpiresAt: time.Now().Add(25 * time.Minute).Unix()},
			{Name: "auto-board", Locked: true, Owner: "bob@host"},
			{Name: "free-board"},
		},
	})

	got := stdout.String()

	for _, want := range []string{
		`- my-board [locked by "alice@host" for 25m]`,
		`- auto-board [in use by "bob@host"]`,
		"- free-board\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("device list output missing %q.\nGot:\n%s", want, got)
		}
	}
}

func TestWriteLockResult(t *testing.T) {
	tests := []struct {
		name string
		data DeviceEntry
		want string
	}{
		{
			name: "timed lock",
			data: DeviceEntry{Name: "my-board", Locked: true, Owner: "alice@host", ExpiresAt: time.Now().Add(30 * time.Minute).Unix()},
			want: `✓ Device "my-board" locked by "alice@host" for 30m`,
		},
		{
			name: "auto lock without expiry",
			data: DeviceEntry{Name: "my-board", Locked: true, Owner: "alice@host"},
			want: `✓ Device "my-board" in use by "alice@host"` + "\n",
		},
		{
			name: "unlock",
			data: DeviceEntry{Name: "my-board"},
			want: `✓ Device "my-board" unlocked`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			// NoColor for deterministic output: the success marker and text are
			// asserted without ANSI codes interleaving.
			formatter := newTextFormatter(Config{Stdout: stdout, Stderr: &bytes.Buffer{}, NoColor: true})

			formatter.WriteContent(Content{Type: TypeLockResult, Data: tt.data})

			if got := stdout.String(); !strings.Contains(got, tt.want) {
				t.Errorf("lock result output = %q, want substring %q", got, tt.want)
			}
		})
	}
}

func TestWriteError(t *testing.T) {
	var stdout, stderr bytes.Buffer

	f := newTextFormatter(Config{Stdout: &stdout, Stderr: &stderr, NoColor: true})
	f.WriteContent(Content{Type: TypeGeneral, Data: "unavailable: connection refused", IsError: true})

	// Errors carry the error marker, go to stderr, and never touch stdout.
	if stdout.Len() != 0 {
		t.Errorf("error leaked to stdout: %q", stdout.String())
	}

	if got, want := stderr.String(), "✗ unavailable: connection refused\n"; got != want {
		t.Errorf("error output = %q, want %q", got, want)
	}
}

func TestWriteFileTransfer(t *testing.T) {
	tests := []struct {
		name string
		data FileTransfer
		want string
	}{
		{
			name: "sent",
			data: FileTransfer{Direction: "sent", Path: "firmware.bin", Bytes: 1258291},
			want: "↑ sent \"firmware.bin\" (1.2 MiB)\n",
		},
		{
			name: "received",
			data: FileTransfer{Direction: "received", Path: "result.log", Bytes: 4096},
			want: "↓ received \"result.log\" (4.0 KiB)\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			f := newTextFormatter(Config{Stdout: &stdout, Stderr: &stderr, NoColor: true})
			f.WriteContent(Content{Type: TypeFileTransfer, Data: tt.data})

			if got := stdout.String(); got != tt.want {
				t.Errorf("file-transfer output = %q, want %q", got, tt.want)
			}

			if stderr.Len() != 0 {
				t.Errorf("unexpected stderr output: %q", stderr.String())
			}
		})
	}
}

func TestWriteFileTransferColored(t *testing.T) {
	var stdout, stderr bytes.Buffer

	f := newTextFormatter(Config{Stdout: &stdout, Stderr: &stderr, NoColor: false})
	f.WriteContent(Content{
		Type: TypeFileTransfer,
		Data: FileTransfer{Direction: "sent", Path: "fw.bin", Bytes: 1024},
	})

	out := stdout.String()
	if !strings.Contains(out, "\033[36m") || !strings.Contains(out, "\033[0m") {
		t.Errorf("expected ANSI colour codes when colour enabled, got %q", out)
	}
}

func TestHumanBytes(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1023, "1023 B"},
		{1024, "1.0 KiB"},
		{4096, "4.0 KiB"},
		{1258291, "1.2 MiB"},
		{1024 * 1024, "1.0 MiB"},
		{1024 * 1024 * 1024, "1.0 GiB"},
	}

	for _, tt := range tests {
		if got := humanBytes(tt.in); got != tt.want {
			t.Errorf("humanBytes(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestWriteDeviceListWithDescriptions(t *testing.T) {
	stdout := &bytes.Buffer{}
	formatter := newTextFormatter(Config{Stdout: stdout, Stderr: &bytes.Buffer{}, NoColor: true})

	formatter.WriteContent(Content{
		Type: TypeDeviceList,
		Data: []DeviceEntry{
			{Name: "rig", Locked: true, Owner: "bob@host", Desc: "Pi 4 B\nwired to J3"},
			{Name: "spare-board", Desc: "Spare"},
			{Name: "plain"},
		},
	})

	// The descriptions start in one column, after the lock note; the second
	// line of a description is indented to it, and a device without one ends
	// after its name.
	want := `- rig [in use by "bob@host"]  Pi 4 B
                              wired to J3
- spare-board                 Spare
- plain
`
	if got := stdout.String(); got != want {
		t.Errorf("device list output:\n%s\nwant:\n%s", got, want)
	}
}

func TestWriteCommandList(t *testing.T) {
	tests := []struct {
		name string
		data []CommandEntry
		want string
	}{
		{
			name: "without descriptions",
			data: []CommandEntry{{Name: "power"}, {Name: "console"}},
			want: "- power\n- console\n",
		},
		{
			name: "with descriptions",
			data: []CommandEntry{{Name: "protect", Desc: "Switch write protection on"}, {Name: "console"}, {Name: "fw", Desc: "Flash"}},
			want: "- protect  Switch write protection on\n- console\n- fw       Flash\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			formatter := newTextFormatter(Config{Stdout: stdout, Stderr: &bytes.Buffer{}, NoColor: true})

			formatter.WriteContent(Content{Type: TypeCommandList, Data: tt.data})

			if got := stdout.String(); got != tt.want {
				t.Errorf("command list output = %q, want %q", got, tt.want)
			}
		})
	}
}
