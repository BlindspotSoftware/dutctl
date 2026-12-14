// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/BlindspotSoftware/dutctl/internal/auth"
	"github.com/BlindspotSoftware/dutctl/internal/dutagent/locker"
	"github.com/BlindspotSoftware/dutctl/internal/dutagent/session"
	"github.com/BlindspotSoftware/dutctl/pkg/dut"

	pb "github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/v1"
)

func newTestService() *rpcService {
	return &rpcService{
		devices:  dut.Devlist{"devA": dut.Device{}, "otherDev": dut.Device{}},
		locker:   locker.New(),
		aborting: context.Background(),
	}
}

// userCtx seeds a context with the caller identity the way the header
// interceptor does on the real request path, so the handlers under test read it
// back via auth.FromContext.
func userCtx(user string) context.Context {
	return auth.NewContext(context.Background(), auth.Named(user))
}

func anonCtx() context.Context {
	return auth.NewContext(context.Background(), auth.Anonymous())
}

func lockReq(device string, durSeconds int64) *connect.Request[pb.LockRequest] {
	return connect.NewRequest(&pb.LockRequest{Device: device, DurationSeconds: durSeconds})
}

func unlockReq(device string, force bool) *connect.Request[pb.UnlockRequest] {
	return connect.NewRequest(&pb.UnlockRequest{Device: device, Force: force})
}

func TestLockRPC(t *testing.T) {
	svc := newTestService()

	res, err := svc.Lock(userCtx("alice"), lockReq("devA", 60))
	if err != nil {
		t.Fatalf("Lock: unexpected error: %v", err)
	}

	if res.Msg.GetLock().GetOwner() != "alice" {
		t.Errorf("owner = %q, want alice", res.Msg.GetLock().GetOwner())
	}

	if res.Msg.GetLock().GetExpiresAt() == 0 {
		t.Error("expires_at = 0, want a timed expiry")
	}
}

func TestLockRPCUnknownDevice(t *testing.T) {
	svc := newTestService()

	_, err := svc.Lock(userCtx("alice"), lockReq("ghost", 60))
	if connect.CodeOf(err) != connect.CodeNotFound {
		t.Errorf("code = %v, want NotFound", connect.CodeOf(err))
	}
}

func TestLockRPCDifferentOwnerRejected(t *testing.T) {
	svc := newTestService()

	if _, err := svc.Lock(userCtx("alice"), lockReq("devA", 60)); err != nil {
		t.Fatalf("first Lock: %v", err)
	}

	_, err := svc.Lock(userCtx("bob"), lockReq("devA", 60))
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("code = %v, want FailedPrecondition", connect.CodeOf(err))
	}
}

func TestLockRPCRejectsAnonymous(t *testing.T) {
	svc := newTestService()

	// An anonymous caller gets a fresh identity per request, so it could never
	// release a lock it took; Lock rejects it rather than create a stuck lock.
	_, err := svc.Lock(anonCtx(), lockReq("devA", 60))
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Errorf("code = %v, want Unauthenticated", connect.CodeOf(err))
	}
}

func TestUnlockRPCAnonymous(t *testing.T) {
	t.Run("non_force_rejected", func(t *testing.T) {
		svc := newTestService()

		_, err := svc.Unlock(anonCtx(), unlockReq("devA", false))
		if connect.CodeOf(err) != connect.CodeUnauthenticated {
			t.Errorf("code = %v, want Unauthenticated", connect.CodeOf(err))
		}
	})

	t.Run("force_allowed", func(t *testing.T) {
		svc := newTestService()

		// alice holds the lock; an anonymous caller may still force-release it.
		if _, err := svc.Lock(userCtx("alice"), lockReq("devA", 60)); err != nil {
			t.Fatalf("setup Lock: %v", err)
		}

		if _, err := svc.Unlock(anonCtx(), unlockReq("devA", true)); err != nil {
			t.Errorf("anonymous force-unlock: unexpected error: %v", err)
		}
	})
}

func TestUnlockRPC(t *testing.T) {
	svc := newTestService()

	if _, err := svc.Lock(userCtx("alice"), lockReq("devA", 60)); err != nil {
		t.Fatalf("Lock: %v", err)
	}

	if _, err := svc.Unlock(userCtx("alice"), unlockReq("devA", false)); err != nil {
		t.Errorf("Unlock by owner: %v", err)
	}
}

func TestUnlockRPCWrongOwner(t *testing.T) {
	svc := newTestService()

	if _, err := svc.Lock(userCtx("alice"), lockReq("devA", 60)); err != nil {
		t.Fatalf("Lock: %v", err)
	}

	_, err := svc.Unlock(userCtx("bob"), unlockReq("devA", false))
	if connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Errorf("code = %v, want PermissionDenied", connect.CodeOf(err))
	}
}

func TestUnlockRPCNotLocked(t *testing.T) {
	svc := newTestService()

	_, err := svc.Unlock(userCtx("alice"), unlockReq("devA", false))
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("code = %v, want FailedPrecondition", connect.CodeOf(err))
	}
}

func TestUnlockRPCForce(t *testing.T) {
	svc := newTestService()

	if _, err := svc.Lock(userCtx("alice"), lockReq("devA", 60)); err != nil {
		t.Fatalf("Lock: %v", err)
	}

	if _, err := svc.Unlock(userCtx("bob"), unlockReq("devA", true)); err != nil {
		t.Errorf("forced Unlock by non-owner: %v", err)
	}
}

// A forced unlock breaks a reservation, never a running command: on a device
// that only runs a command it fails as a precondition, and on one that is also
// reserved it releases the reservation and leaves the device in use.
func TestUnlockRPCForceWhileRunning(t *testing.T) {
	t.Run("running only", func(t *testing.T) {
		svc := newTestService()

		if _, err := svc.locker.AutoLock("devA", "alice", "cmd"); err != nil {
			t.Fatalf("AutoLock: %v", err)
		}

		_, err := svc.Unlock(userCtx("bob"), unlockReq("devA", true))
		if connect.CodeOf(err) != connect.CodeFailedPrecondition || !errors.Is(err, locker.ErrBusy) {
			t.Errorf("forced Unlock: code = %v (err = %v), want FailedPrecondition matching ErrBusy", connect.CodeOf(err), err)
		}

		if hold, ok := svc.locker.StatusAll()["devA"]; !ok || hold.Kind != locker.Busy {
			t.Errorf("hold = %+v (ok=%v) after the forced Unlock, want alice's Busy hold", hold, ok)
		}
	})

	t.Run("reserved and running", func(t *testing.T) {
		svc := newTestService()

		if _, err := svc.Lock(userCtx("alice"), lockReq("devA", 60)); err != nil {
			t.Fatalf("Lock: %v", err)
		}

		if _, err := svc.locker.AutoLock("devA", "alice", "cmd"); err != nil {
			t.Fatalf("AutoLock: %v", err)
		}

		if _, err := svc.Unlock(userCtx("bob"), unlockReq("devA", true)); err != nil {
			t.Fatalf("forced Unlock: unexpected error: %v", err)
		}

		if hold, ok := svc.locker.StatusAll()["devA"]; !ok || hold.Kind != locker.Busy {
			t.Errorf("hold = %+v (ok=%v) after the forced Unlock, want alice's Busy hold", hold, ok)
		}
	})
}

func TestLockRPCDurationBoundaries(t *testing.T) {
	t.Run("zero_applies_agent_default", func(t *testing.T) {
		svc := newTestService()

		before := time.Now()

		res, err := svc.Lock(userCtx("alice"), lockReq("devA", 0))
		if err != nil {
			t.Fatalf("Lock with zero duration: unexpected error: %v", err)
		}

		got := time.Unix(res.Msg.GetLock().GetExpiresAt(), 0).Sub(before)
		if got < defaultLockDuration-time.Minute || got > defaultLockDuration+time.Minute {
			t.Errorf("expiry in %v, want about the agent default %v", got, defaultLockDuration)
		}
	})

	t.Run("negative_rejected", func(t *testing.T) {
		svc := newTestService()

		_, err := svc.Lock(userCtx("alice"), lockReq("devA", -5))
		if connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Errorf("code = %v, want InvalidArgument", connect.CodeOf(err))
		}
	})
}

func TestListRPCShowsAutoOnlyLock(t *testing.T) {
	svc := newTestService()

	if _, err := svc.locker.AutoLock("devA", "alice", "cmd"); err != nil {
		t.Fatalf("AutoLock: %v", err)
	}

	res, err := svc.List(context.Background(), connect.NewRequest(&pb.ListRequest{}))
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	var got *pb.LockState

	for _, info := range res.Msg.GetDevices() {
		if info.GetName() == "devA" {
			got = info.GetLock()
		}
	}

	if got == nil {
		t.Fatal("auto-only lock hidden in List, want it surfaced as busy")
	}

	if got.GetOwner() != "alice" {
		t.Errorf("owner = %q, want alice", got.GetOwner())
	}

	// An auto-lock has no time-based expiry; it surfaces as 0 ("in use").
	if got.GetExpiresAt() != 0 {
		t.Errorf("expires_at = %d, want 0 for an auto-lock", got.GetExpiresAt())
	}
}

func TestListRPCExplicitShadowsAuto(t *testing.T) {
	svc := newTestService()

	if _, err := svc.locker.AutoLock("devA", "alice", "cmd"); err != nil {
		t.Fatalf("AutoLock: %v", err)
	}

	if _, err := svc.locker.Lock("devA", "alice", time.Minute); err != nil {
		t.Fatalf("Lock: %v", err)
	}

	res, err := svc.List(context.Background(), connect.NewRequest(&pb.ListRequest{}))
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	var got *pb.LockState

	for _, info := range res.Msg.GetDevices() {
		if info.GetName() == "devA" {
			got = info.GetLock()
		}
	}

	if got.GetExpiresAt() == 0 {
		t.Error("expected explicit-slot expires_at to win, got 0")
	}
}

// A stopping agent answers a new reservation as it answers a busy device, so a
// client can try again once the agent is back, while the owner of a job under way
// may still extend its reservation.
func TestLockRPCWhileShuttingDown(t *testing.T) {
	svc := newTestService()

	if _, err := svc.Lock(userCtx("alice"), lockReq("devA", 60)); err != nil {
		t.Fatalf("Lock before the shutdown: %v", err)
	}

	svc.locker.Drain()

	_, err := svc.Lock(userCtx("bob"), lockReq("otherDev", 60))
	if connect.CodeOf(err) != connect.CodeFailedPrecondition || !errors.Is(err, locker.ErrShuttingDown) {
		t.Errorf("new reservation: err = %v, want FailedPrecondition matching ErrShuttingDown", err)
	}

	if _, err := svc.Lock(userCtx("alice"), lockReq("devA", 120)); err != nil {
		t.Errorf("owner extending the reservation: %v", err)
	}
}

// The summary of a run tells an operator whether the agent is at fault: a run
// that was cancelled, that the agent refused because of the request or the
// device's state, or that the client broke off with a protocol error is a
// warning, and only a failure is an error.
func TestLogRunSummary(t *testing.T) {
	aborted, abort := context.WithCancelCause(context.Background())
	abort(errAbortedByShutdown)

	tests := []struct {
		name      string
		err       error
		wantLevel slog.Level
		wantMsg   string
	}{
		{"success", nil, slog.LevelInfo, "request finished successfully"},
		{"cancelled by the client", connect.NewError(connect.CodeCanceled, context.Canceled), slog.LevelWarn, "request cancelled"},
		{"deadline passed", connect.NewError(connect.CodeDeadlineExceeded, context.DeadlineExceeded), slog.LevelWarn, "request cancelled"},
		{"aborted by the agent stopping", cancelError(aborted), slog.LevelWarn, "request cancelled"},
		{"first message not a command", connect.NewError(connect.CodeInvalidArgument, errors.New("first run request must contain a command")), slog.LevelWarn, "request refused"},
		{"unknown device", connect.NewError(connect.CodeNotFound, dut.ErrDeviceNotFound), slog.LevelWarn, "request refused"},
		{"arguments that do not resolve", connect.NewError(connect.CodeInvalidArgument, dut.ErrNoReceiverForArgs), slog.LevelWarn, "request refused"},
		{
			"client breaks the file protocol",
			brokerError(fmt.Errorf("%w: received file-message without a former request", session.ErrBadFileTransfer)),
			slog.LevelWarn, "request ended by a client protocol error",
		},
		{"device held by another user", connect.NewError(connect.CodeFailedPrecondition, locker.ErrWrongOwner), slog.LevelWarn, "request refused"},
		{"agent shutting down", connect.NewError(connect.CodeFailedPrecondition, locker.ErrShuttingDown), slog.LevelWarn, "request refused"},
		{"module failed", moduleError(errors.New("flash tool exited with code 1")), slog.LevelError, "request finished with error"},
		{"broken stream", brokerError(errors.New("connection reset")), slog.LevelError, "request finished with error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			logRunSummary(slog.New(slog.NewTextHandler(&buf, nil)), tt.err)

			out := buf.String()
			if strings.Count(out, "\n") != 1 || !strings.Contains(out, "level="+tt.wantLevel.String()) ||
				!strings.Contains(out, tt.wantMsg) {
				t.Errorf("log = %q, want one %v line %q", out, tt.wantLevel, tt.wantMsg)
			}
		})
	}
}

func TestListRPCCarriesDescriptions(t *testing.T) {
	svc := newTestService()
	svc.devices = dut.Devlist{
		"board": dut.Device{Desc: "Raspberry Pi 4 test rig"},
		"plain": dut.Device{},
	}

	res, err := svc.List(context.Background(), connect.NewRequest(&pb.ListRequest{}))
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	got := map[string]string{}
	for _, info := range res.Msg.GetDevices() {
		got[info.GetName()] = info.GetDesc()
	}

	want := map[string]string{"board": "Raspberry Pi 4 test rig", "plain": ""}
	if len(got) != len(want) || got["board"] != want["board"] || got["plain"] != want["plain"] {
		t.Errorf("descriptions = %v, want %v", got, want)
	}
}

func TestCommandsRPCCarriesDescriptions(t *testing.T) {
	svc := newTestService()
	svc.devices = dut.Devlist{
		"board": dut.Device{Cmds: map[string]dut.Command{
			"protect": {Desc: "Switch write protection on"},
			"reset":   {},
		}},
	}

	res, err := svc.Commands(context.Background(), connect.NewRequest(&pb.CommandsRequest{Device: "board"}))
	if err != nil {
		t.Fatalf("Commands: %v", err)
	}

	// Old clients read only the names, so they stay as they were.
	if names := res.Msg.GetCommands(); strings.Join(names, ",") != "protect,reset" {
		t.Errorf("commands = %v, want [protect reset]", names)
	}

	infos := res.Msg.GetCommandInfos()
	if len(infos) != 2 {
		t.Fatalf("command_infos has %d entries, want 2", len(infos))
	}

	if infos[0].GetName() != "protect" || infos[0].GetDesc() != "Switch write protection on" {
		t.Errorf("command_infos[0] = %v, want protect with its description", infos[0])
	}

	if infos[1].GetName() != "reset" || infos[1].GetDesc() != "" {
		t.Errorf("command_infos[1] = %v, want reset without a description", infos[1])
	}
}
