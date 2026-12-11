// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"connectrpc.com/connect"

	"github.com/BlindspotSoftware/dutctl/internal/rpc"
)

// failedPost is the error a call fails with when its connection fails for err:
// connect drops the *url.Error of the failed request and wraps err itself.
func failedPost(err error) error {
	return connect.NewError(connect.CodeUnavailable, err)
}

// TestUserFacingError verifies error rendering: a non-connect error passes through
// unchanged, a connect error drops its "code:" prefix (via Message), and
// CodeUnavailable gets the friendly "cannot reach" line naming the server address,
// unless the agent showed another key: then the check says why.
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
			name: "another key names the check",
			err:  failedPost(fmt.Errorf("%w: host:1234 shows the key A, not B", rpc.ErrWrongKey)),
			want: "wrong key: host:1234 shows the key A, not B",
		},
		{
			name: "a broken known_agents names the line",
			err:  failedPost(fmt.Errorf("%w: line 3 of known_agents is no address with a pin", errKnownAgents)),
			want: errKnownAgents.Error() + ": line 3 of known_agents is no address with a pin",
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

// An agent that answers without TLS gets the hint to connect without it only
// if dutctl knows no key of it.
func TestUserFacingErrorAgentWithoutTLS(t *testing.T) {
	writeFile(t, knownAgentsIn(t), "known:2024#"+pinA+"\n")

	err := failedPost(http.ErrSchemeMismatch)

	for addr, want := range map[string]string{
		"new:2024": "dutagent at new:2024 serves no TLS: it runs an older release, or has no place to keep a key; " +
			"if its log shows no pin, connect to http://new:2024",
		"known:2024": "dutagent at known:2024 answers without TLS, though dutctl knows its key: " +
			"check that it runs a release with TLS; if it does, something else answers there",
		"new:2024#" + pinA: "dutagent at new:2024 answers without TLS, though dutctl knows its key: " +
			"check that it runs a release with TLS; if it does, something else answers there",
	} {
		if got := userFacingError(err, addr); got != want {
			t.Errorf("userFacingError for %s = %q, want %q", addr, got, want)
		}
	}
}
