// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"errors"
	"fmt"

	"connectrpc.com/connect"
)

// userFacingError renders err for display. For a connect RPC error it drops the
// gRPC status-code prefix that err.Error() carries (e.g. "unavailable: ...") and
// gives the two cases that are about the connection, not about the work, a line
// that names the agent: an agent that cannot be reached and a connection that
// broke while the call was in flight. Other errors — including client-side ones
// like a bad command line or a missing local file — render unchanged.
func userFacingError(err error, serverAddr string) string {
	var connErr *connect.Error
	if !errors.As(err, &connErr) {
		return err.Error()
	}

	switch {
	case connErr.Code() == connect.CodeUnavailable:
		return fmt.Sprintf("cannot reach dutagent at %s (%s)", serverAddr, connErr.Message())
	case lostConnection(connErr):
		return fmt.Sprintf("lost the connection to the dutagent at %s", serverAddr)
	}

	return connErr.Message()
}

// lostConnection reports whether err is the failure of the connection itself
// rather than a status the agent sent. A status arrives with the gRPC trailers
// that carry it, so connect records them as the error's metadata; a connection
// that broke has none, and connect describes it in words of its own, "write
// envelope: EOF" or "protocol error: incomplete envelope: http2: client conn is
// closed", which tell a user nothing. Such a failure is always Unknown or
// Internal: every other code on a lost connection is Unavailable, which the
// caller renders as an agent that cannot be reached.
//
// The agent does send Internal for a fault of its own, and that message is
// worth showing, so the metadata, not the code alone, decides. The connect
// text stays available as a debug log where the failure is caught.
func lostConnection(connErr *connect.Error) bool {
	if len(connErr.Meta()) > 0 {
		return false
	}

	code := connErr.Code()

	return code == connect.CodeUnknown || code == connect.CodeInternal
}
