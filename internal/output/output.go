// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package output provides interfaces and implementations for different output formats.
package output

import (
	"encoding/json"
	"io"
	"os"
)

// ContentType is an identifier for different kinds of formatted output.
type ContentType string

const (
	// TypeGeneral represents general text output.
	TypeGeneral ContentType = "general"

	// TypeDeviceList represents a list of available devices.
	TypeDeviceList ContentType = "device-list"

	// TypeCommandList represents a list of commands for a device.
	TypeCommandList ContentType = "command-list"

	// TypeCommandDetail represents detailed help for a command.
	TypeCommandDetail ContentType = "command-detail"

	// TypeModuleOutput represents output from a command execution.
	TypeModuleOutput ContentType = "module-output"

	// TypeVersion represents version information.
	TypeVersion ContentType = "version"

	// TypeLockResult represents the result of a lock or unlock operation.
	TypeLockResult ContentType = "lock-result"

	// TypeFileTransfer represents a file transferred between client and agent.
	TypeFileTransfer ContentType = "file-transfer"
)

// Metadata keys the text formatter renders as one context sentence. Any other
// key is printed on its own line.
const (
	// MetaServer is the address of the dutagent server.
	MetaServer = "server"

	// MetaMsg is a message or description of the remote procedure call.
	MetaMsg = "msg"

	// MetaDevice is the target device identifier.
	MetaDevice = "device"

	// MetaCommand is the command being executed.
	MetaCommand = "command"

	// MetaArgs holds the command arguments.
	MetaArgs = "args"
)

// DeviceEntry describes a device and its lock state for TypeDeviceList output.
type DeviceEntry struct {
	Name      string
	Locked    bool
	Owner     string
	ExpiresAt int64  // Unix seconds, 0 means no expiry.
	Desc      string // The device's description, empty if it has none.
}

// CommandEntry describes a command for TypeCommandList output. The structured
// formats render it as its bare name, so a command list stays the list of
// strings that scripts parse; only the text output shows the description.
type CommandEntry struct {
	Name string
	Desc string // The command's description, empty if it has none.
}

// MarshalJSON renders e as its name; see [CommandEntry].
func (e CommandEntry) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.Name)
}

// MarshalYAML renders e as its name; see [CommandEntry].
func (e CommandEntry) MarshalYAML() (interface{}, error) {
	return e.Name, nil
}

// FileTransfer describes a file sent to or received from the agent for
// TypeFileTransfer output. Direction is "sent" or "received".
type FileTransfer struct {
	Direction string `json:"direction" yaml:"direction"`
	Path      string `json:"path"      yaml:"path"`
	Bytes     int    `json:"bytes"     yaml:"bytes"`
}

// Content is a structured data unit to be formatted and displayed.
type Content struct {
	// Type identifies the category of this content.
	Type ContentType

	// Data holds the actual content, which can be a string or structured data like []string.
	Data interface{}

	// IsError indicates whether this content represents an error.
	IsError bool

	// Metadata contains additional contextual information about the content.
	// Common keys are:
	//
	//   - [MetaServer]
	//   - [MetaMsg]
	//   - [MetaDevice]
	//   - [MetaCommand]
	//   - [MetaArgs]
	Metadata map[string]string
}

// Formatter provides methods to format and output content in different styles.
type Formatter interface {
	// WriteContent formats and outputs a structured content object.
	WriteContent(content Content)

	// Write sends plain text to standard output as a convenience method.
	Write(text string)

	// WriteErr sends plain text to standard error as a convenience method.
	WriteErr(text string)

	// Buffer enables output buffering mode, accumulating content instead of immediate output.
	Buffer()

	// IsBuffering returns whether the formatter is currently in buffering mode.
	IsBuffering() bool

	// Flush writes all buffered content and returns to immediate mode. A write or
	// marshal failure is logged as a client diagnostic and the affected content is
	// dropped; there is no error for the caller to act on.
	Flush()
}

// Config contains the configuration options for output formatters.
type Config struct {
	// Stdout is the writer for standard output.
	Stdout io.Writer

	// Stderr is the writer for standard error.
	Stderr io.Writer

	// NoColor disables colored output when set to true.
	NoColor bool

	// Format specifies the output format (text, json, yaml).
	Format string

	// Verbose enables additional details in the output.
	Verbose bool
}

// withDefaultWriters fills in os.Stdout / os.Stderr for any writer the caller
// left nil, so a formatter never writes to a nil io.Writer.
func withDefaultWriters(config Config) Config {
	if config.Stdout == nil {
		config.Stdout = os.Stdout
	}

	if config.Stderr == nil {
		config.Stderr = os.Stderr
	}

	return config
}

// streamFor returns the writer for immediate (non-buffered) output: stderr when
// isError is set, otherwise stdout. Buffered output is routed by each formatter
// separately, as the buffer shapes differ.
func streamFor(stdout, stderr io.Writer, isError bool) io.Writer {
	if isError {
		return stderr
	}

	return stdout
}

// IsText reports whether format selects the text formatter, which writes
// content as it is; the structured formatters, json, yaml, csv and oneline,
// wrap every piece of content in a record of their own. The empty format is
// text, the default, and so is any other value. The client asks it before a
// raw console takes the terminal, which only text output can share.
func IsText(format string) bool {
	switch format {
	case "json", "yaml", "csv", "oneline":
		return false
	default:
		return true
	}
}

// New creates an appropriate output formatter based on the provided configuration.
func New(config Config) Formatter {
	switch {
	case IsText(config.Format):
		return newTextFormatter(config)
	case config.Format == "json":
		return newJSONFormatter(config)
	case config.Format == "yaml":
		return newYAMLFormatter(config)
	default: // csv and oneline, the one line formatter's two names
		return newOneLineFormatter(config)
	}
}
