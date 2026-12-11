// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"connectrpc.com/connect"
	"golang.org/x/mod/semver"

	"github.com/BlindspotSoftware/dutctl/internal/buildinfo"
	"github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/v1/dutctlv1connect"

	relaypb "github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/relay/v1alpha1"
	pb "github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/v1"
)

// TestRegisterAgentAddr verifies that Register stores an agent's address with
// the default port if it names none, and rejects one without a host, at which
// the server could not reach the agent.
func TestRegisterAgentAddr(t *testing.T) {
	tests := []struct {
		addr     string
		want     string
		wantCode connect.Code
	}{
		{addr: "agent:2025", want: "agent:2025"},
		{addr: "agent", want: "agent:2024"},
		{addr: ":2024", wantCode: connect.CodeInvalidArgument},
		{addr: "", wantCode: connect.CodeInvalidArgument},
	}

	for _, tt := range tests {
		t.Run(tt.addr, func(t *testing.T) {
			s := &rpcService{agents: make(map[string]*agent)}
			req := connect.NewRequest(&relaypb.RegisterRequest{Address: tt.addr, Devices: []string{"dev"}})

			_, err := s.Register(context.Background(), req)
			if tt.wantCode != 0 {
				if got := connect.CodeOf(err); got != tt.wantCode {
					t.Fatalf("Register(%q) code = %v, want %v", tt.addr, got, tt.wantCode)
				}

				return
			}

			if err != nil {
				t.Fatalf("Register(%q) = %v, want nil", tt.addr, err)
			}

			if got := s.agents["dev"].address; got != tt.want {
				t.Errorf("registered address = %q, want %q", got, tt.want)
			}
		})
	}
}

// stubAgent answers Commands and Details with empty lists.
type stubAgent struct {
	dutctlv1connect.UnimplementedDeviceServiceHandler
}

func (stubAgent) Commands(
	context.Context,
	*connect.Request[pb.CommandsRequest],
) (*connect.Response[pb.CommandsResponse], error) {
	return connect.NewResponse(&pb.CommandsResponse{}), nil
}

func (stubAgent) Details(
	context.Context,
	*connect.Request[pb.DetailsRequest],
) (*connect.Response[pb.DetailsResponse], error) {
	return connect.NewResponse(&pb.DetailsResponse{}), nil
}

// TestForwardsReuseTheAgentsClient verifies that the calls dutserver forwards
// to the devices of one agent share one connection to it.
func TestForwardsReuseTheAgentsClient(t *testing.T) {
	var conns atomic.Int32

	mux := http.NewServeMux()
	mux.Handle(dutctlv1connect.NewDeviceServiceHandler(stubAgent{}))

	srv := httptest.NewUnstartedServer(mux)
	srv.Config.Protocols = new(http.Protocols)
	srv.Config.Protocols.SetHTTP1(true)
	srv.Config.Protocols.SetUnencryptedHTTP2(true)
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			conns.Add(1)
		}
	}
	srv.Start()
	t.Cleanup(srv.Close)

	s := &rpcService{agents: make(map[string]*agent)}
	reg := connect.NewRequest(&relaypb.RegisterRequest{Address: srv.Listener.Addr().String(), Devices: []string{"a", "b"}})

	if _, err := s.Register(t.Context(), reg); err != nil {
		t.Fatalf("Register() = %v, want nil", err)
	}

	for _, device := range []string{"a", "b", "a"} {
		if _, err := s.Commands(t.Context(), connect.NewRequest(&pb.CommandsRequest{Device: device})); err != nil {
			t.Fatalf("Commands(%q) = %v, want nil", device, err)
		}

		if _, err := s.Details(t.Context(), connect.NewRequest(&pb.DetailsRequest{Device: device})); err != nil {
			t.Fatalf("Details(%q) = %v, want nil", device, err)
		}
	}

	if got := conns.Load(); got != 1 {
		t.Errorf("connections to the agent = %d, want 1", got)
	}
}

// TestCheckMajorMismatch verifies that a major dutctl version gap is reported as a
// CodeFailedPrecondition error, and that a compatible, empty, or unparsable peer
// is accepted.
func TestCheckMajorMismatch(t *testing.T) {
	// Derive the peer versions from the build version's major so a release-please
	// major bump (which rewrites buildinfo.Version) cannot invert these cases.
	self := buildinfo.Version
	if !strings.HasPrefix(self, "v") {
		self = "v" + self
	}

	major, err := strconv.Atoi(strings.TrimPrefix(semver.Major(self), "v"))
	if err != nil {
		t.Fatalf("cannot parse major from buildinfo.Version %q: %v", buildinfo.Version, err)
	}

	sameMajor := fmt.Sprintf("%d.999.0", major)
	otherMajor := fmt.Sprintf("%d.0.0", major+1)

	tests := []struct {
		name    string
		peer    string
		wantErr bool
	}{
		{"same version", buildinfo.Version, false},
		{"same major, higher minor", sameMajor, false},
		{"major mismatch", otherMajor, true},
		{"empty peer tolerated", "", false},
		{"unparsable peer tolerated", "not-a-version", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkMajorMismatch(tt.peer)

			switch {
			case tt.wantErr && err == nil:
				t.Fatalf("checkMajorMismatch(%q) = nil, want error", tt.peer)
			case tt.wantErr:
				if got := connect.CodeOf(err); got != connect.CodeFailedPrecondition {
					t.Errorf("code = %v, want FailedPrecondition", got)
				}
			case err != nil:
				t.Errorf("checkMajorMismatch(%q) = %v, want nil", tt.peer, err)
			}
		})
	}
}
