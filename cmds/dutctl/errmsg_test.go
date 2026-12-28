// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"errors"
	"fmt"
	"testing"

	"connectrpc.com/connect"
)

// agentStatus returns the error a status the agent sent arrives as: a connect
// error carrying the gRPC trailers that brought it.
func agentStatus(code connect.Code, message string) *connect.Error {
	err := connect.NewError(code, errors.New(message))
	err.Meta().Set("Grpc-Status", fmt.Sprint(int(code)))
	err.Meta().Set("Content-Type", "application/grpc")

	return err
}

// TestUserFacingError verifies error rendering: a non-connect error passes through
// unchanged, a connect error drops its "code:" prefix (via Message),
// CodeUnavailable gets the friendly "cannot reach" line naming the server address,
// and a connection that broke mid-call reads as a lost connection instead of
// connect's own words, while a fault the agent reported keeps its message.
func TestUserFacingError(t *testing.T) {
	const addr = "host:1234"

	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "non-connect error unchanged",
			err:  errors.New("invalid command line"),
			want: "invalid command line",
		},
		{
			name: "connect error drops code prefix",
			err:  connect.NewError(connect.CodeInvalidArgument, errors.New("bad args")),
			want: "bad args",
		},
		{
			name: "unavailable gets friendly line",
			err:  connect.NewError(connect.CodeUnavailable, errors.New("connection refused")),
			want: "cannot reach dutagent at host:1234 (connection refused)",
		},
		{
			name: "a failed send reads as a lost connection",
			err:  connect.NewError(connect.CodeUnknown, errors.New("write envelope: EOF")),
			want: "lost the connection to the dutagent at host:1234",
		},
		{
			name: "a broken stream reads as a lost connection",
			err: fmt.Errorf("receiving RPC message: %w",
				connect.NewError(connect.CodeInternal, errors.New("protocol error: incomplete envelope: http2: client conn is closed"))),
			want: "lost the connection to the dutagent at host:1234",
		},
		{
			name: "a fault the agent reported keeps its message",
			err:  agentStatus(connect.CodeInternal, "no caller identity in request context"),
			want: "no caller identity in request context",
		},
		{
			name: "a status the agent sent keeps its message",
			err:  agentStatus(connect.CodeAborted, "module failed: the device did not answer"),
			want: "module failed: the device did not answer",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := userFacingError(tt.err, addr); got != tt.want {
				t.Errorf("userFacingError = %q, want %q", got, tt.want)
			}
		})
	}
}
