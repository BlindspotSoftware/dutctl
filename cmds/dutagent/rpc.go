// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"connectrpc.com/connect"
	"github.com/BlindspotSoftware/dutctl/internal/auth"
	"github.com/BlindspotSoftware/dutctl/internal/dutagent/locker"
	"github.com/BlindspotSoftware/dutctl/internal/dutagent/session"
	"github.com/BlindspotSoftware/dutctl/internal/keyword"
	"github.com/BlindspotSoftware/dutctl/internal/log"
	"github.com/BlindspotSoftware/dutctl/internal/rpc"
	"github.com/BlindspotSoftware/dutctl/pkg/dut"

	pb "github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/v1"
)

// rpcService is the service implementation for the RPCs provided by dutagent.
type rpcService struct {
	devices dut.Devlist
	locker  *locker.Locker
	// aborting is done once the agent aborts its running commands (the second
	// stop stage, see stopper); each run is then cancelled with its cause.
	aborting context.Context //nolint:containedctx // agent-lifetime stop stage, not a request context
}

// rpcLogger returns a logger scoped to the RPC subsystem and tagged with the
// handler's method name, derived from the logger carried in ctx.
func rpcLogger(ctx context.Context, method string) *slog.Logger {
	return log.Scope(log.FromContext(ctx), "rpc").With("rpc", method)
}

// caller returns the identity of the RPC caller, attached to ctx by the
// identity interceptor. A missing identity means the interceptor was not
// installed on the service, which is a server bug, so it maps to CodeInternal.
func caller(ctx context.Context) (auth.Identity, error) {
	id, ok := auth.FromContext(ctx)
	if !ok {
		return auth.Identity{}, connect.NewError(connect.CodeInternal, errors.New("no caller identity in request context"))
	}

	return id, nil
}

// requireNamed rejects an anonymous (header-less) caller with CodeUnauthenticated.
// Lock and a normal Unlock require a stable identity: an anonymous caller is
// minted a fresh identity per request, so it could never release a lock it took.
// Run and a forced Unlock do not call this — Run's auto-lock lives within one
// request, and force-release is the cooperative escape hatch open to anyone.
func requireNamed(id auth.Identity) error {
	if id.IsAnonymous() {
		return connect.NewError(connect.CodeUnauthenticated,
			errors.New("operation requires an identified caller; set the From header"))
	}

	return nil
}

// expiresAtUnix renders a lock's expiry as Unix seconds, mapping the zero time —
// a lock with no time-based expiry, such as an auto-lock — to 0 rather than a
// spurious year-1 timestamp. This matches the proto contract, where 0 on an
// expires_at field means no expiry.
func expiresAtUnix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}

	return t.Unix()
}

// List is the handler for the List RPC. It never returns an error.
func (a *rpcService) List(
	ctx context.Context,
	_ *connect.Request[pb.ListRequest],
) (*connect.Response[pb.ListResponse], error) {
	l := rpcLogger(ctx, "List")
	l.Info("request received")

	locks := a.locker.StatusAll()

	names := a.devices.Names()
	infos := make([]*pb.DeviceInfo, 0, len(names))

	for _, name := range names {
		info := &pb.DeviceInfo{Name: name, Desc: a.devices[name].Desc}

		// StatusAll already collapses to the effective hold, so a busy device
		// never reads as free: a reservation surfaces with its expiry, while a
		// Busy hold carries a zero expiry, which the client renders as "in use".
		if hold, held := locks[name]; held {
			info.Lock = &pb.LockState{
				Owner:     hold.Owner,
				LockedAt:  hold.LockedAt.Unix(),
				ExpiresAt: expiresAtUnix(hold.ExpiresAt),
			}
		}

		infos = append(infos, info)
	}

	res := connect.NewResponse(&pb.ListResponse{
		Devices: infos,
	})

	l.Info("request finished")

	return res, nil
}

// Commands is the handler for the Commands RPC.
//
// Errors: CodeNotFound for an unknown device (dut.ErrDeviceNotFound);
// CodeInternal otherwise.
func (a *rpcService) Commands(
	ctx context.Context,
	req *connect.Request[pb.CommandsRequest],
) (*connect.Response[pb.CommandsResponse], error) {
	l := rpcLogger(ctx, "Commands")
	l.Info("request received")

	device := req.Msg.GetDevice()

	cmds, err := a.devices.CmdNames(device)
	if err != nil {
		var code connect.Code
		if errors.Is(err, dut.ErrDeviceNotFound) {
			code = connect.CodeNotFound
		} else {
			code = connect.CodeInternal
		}

		e := connect.NewError(
			code,
			fmt.Errorf("device %q: %w", device, err),
		)

		return nil, e
	}

	// CmdNames found the device, and every name it returned is one of its commands.
	dev := a.devices[device]
	infos := make([]*pb.CommandInfo, 0, len(cmds))

	for _, name := range cmds {
		infos = append(infos, &pb.CommandInfo{Name: name, Desc: dev.Cmds[name].Desc})
	}

	res := connect.NewResponse(&pb.CommandsResponse{
		Commands:     cmds,
		CommandInfos: infos,
	})

	l.Info("request finished")

	return res, nil
}

// Details is the handler for the Details RPC.
//
// Errors: CodeInvalidArgument for an unknown keyword; CodeNotFound for an unknown
// device or command (dut.ErrDeviceNotFound / dut.ErrCommandNotFound); CodeInternal
// otherwise.
func (a *rpcService) Details(
	ctx context.Context,
	req *connect.Request[pb.DetailsRequest],
) (*connect.Response[pb.DetailsResponse], error) {
	l := rpcLogger(ctx, "Details")
	l.Info("request received")

	wantDev := req.Msg.GetDevice()
	wantCmd := req.Msg.GetCommand()
	wantKeyword := req.Msg.GetKeyword()

	if wantKeyword != keyword.Help {
		e := connect.NewError(
			connect.CodeInvalidArgument,
			fmt.Errorf("unknown keyword %q, possible values are: %q", wantKeyword, keyword.Help),
		)

		return nil, e
	}

	cmd, err := findCommand(a.devices, wantDev, wantCmd)
	if err != nil {
		return nil, err
	}

	helpStr := cmd.HelpText()

	res := connect.NewResponse(&pb.DetailsResponse{
		Details: helpStr,
	})

	l.Info("request finished")

	return res, nil
}

// defaultLockDuration is applied when a Lock request carries no duration
// (duration_seconds == 0). Clients that omit the duration defer this policy to
// the agent.
const defaultLockDuration = 30 * time.Minute

// Lock is the handler for the Lock RPC.
//
// A zero duration means "unset": the agent substitutes defaultLockDuration. A
// negative duration is rejected. An anonymous caller is rejected: a lock must be
// releasable by its taker, which an anonymous, per-request identity cannot be.
//
// Errors: CodeUnauthenticated for an anonymous caller; CodeNotFound for an unknown
// device (dut.ErrDeviceNotFound); CodeInvalidArgument for a negative duration
// (locker.ErrInvalidDuration); CodeFailedPrecondition when another owner holds the
// device (locker.ErrWrongOwner) or the agent is shutting down
// (locker.ErrShuttingDown); CodeInternal otherwise.
func (a *rpcService) Lock(
	ctx context.Context,
	req *connect.Request[pb.LockRequest],
) (*connect.Response[pb.LockResponse], error) {
	l := rpcLogger(ctx, "Lock")
	l.Info("request received")

	device := req.Msg.GetDevice()

	identity, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	err = requireNamed(identity)
	if err != nil {
		return nil, err
	}

	user := identity.User()

	_, err = a.devices.Find(device)
	if err != nil {
		code := connect.CodeInternal
		if errors.Is(err, dut.ErrDeviceNotFound) {
			code = connect.CodeNotFound
		}

		return nil, connect.NewError(code, fmt.Errorf("device %q: %w", device, err))
	}

	dur := time.Duration(req.Msg.GetDurationSeconds()) * time.Second
	if dur == 0 {
		dur = defaultLockDuration
	}

	info, lockErr := a.locker.Lock(device, user, dur)
	if lockErr != nil {
		switch {
		// ErrWrongOwner is CodeFailedPrecondition on acquire (the device is busy) —
		// deliberately different from release in Unlock, which is CodePermissionDenied
		// (you may not unlock another user's lock). A shutting-down agent is
		// busy the same way: the client may try again once it is back.
		case errors.Is(lockErr, locker.ErrWrongOwner), errors.Is(lockErr, locker.ErrShuttingDown):
			return nil, connect.NewError(connect.CodeFailedPrecondition, lockErr)
		case errors.Is(lockErr, locker.ErrInvalidDuration):
			return nil, connect.NewError(connect.CodeInvalidArgument, lockErr)
		default:
			return nil, connect.NewError(connect.CodeInternal, lockErr)
		}
	}

	res := connect.NewResponse(&pb.LockResponse{
		Device: device,
		Lock: &pb.LockState{
			Owner:     info.Owner,
			LockedAt:  info.LockedAt.Unix(),
			ExpiresAt: expiresAtUnix(info.ExpiresAt),
		},
	})

	l.Info("lock acquired", "device", device, "owner", info.Owner)

	return res, nil
}

// Unlock is the handler for the Unlock RPC. A normal release requires a named
// caller; a forced release (the cooperative override) does not. A forced release
// breaks a reservation only: it never ends a running command, whose device stays
// busy until the command returns.
//
// Errors: CodeUnauthenticated for an anonymous non-force release;
// CodePermissionDenied when another owner holds the lock (locker.ErrWrongOwner);
// CodeFailedPrecondition when the device is not locked (locker.ErrNotLocked) or,
// for a forced release, has no reservation but is running a command
// (locker.ErrBusy); CodeInternal otherwise.
func (a *rpcService) Unlock(
	ctx context.Context,
	req *connect.Request[pb.UnlockRequest],
) (*connect.Response[pb.UnlockResponse], error) {
	l := rpcLogger(ctx, "Unlock")
	l.Info("request received")

	device := req.Msg.GetDevice()

	identity, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	user := identity.User()

	if req.Msg.GetForce() {
		err = a.locker.ForceClearLock(device)
	} else {
		err = requireNamed(identity)
		if err != nil {
			return nil, err
		}

		err = a.locker.ClearLock(device, user)
	}

	if err != nil {
		switch {
		// ErrWrongOwner is CodePermissionDenied on release (you may not unlock
		// another user's lock) — deliberately different from acquire in Lock/Run,
		// where a device held by someone else is CodeFailedPrecondition (busy).
		case errors.Is(err, locker.ErrWrongOwner):
			return nil, connect.NewError(connect.CodePermissionDenied, err)
		// A device that runs a command is busy until the command returns,
		// which a forced release does not change: the same code as a device
		// with nothing to release, and the message tells the client which it is.
		case errors.Is(err, locker.ErrNotLocked), errors.Is(err, locker.ErrBusy):
			return nil, connect.NewError(connect.CodeFailedPrecondition, err)
		default:
			return nil, connect.NewError(connect.CodeInternal, err)
		}
	}

	l.Info("lock released", "device", device, "user", user, "forced", req.Msg.GetForce())

	return connect.NewResponse(&pb.UnlockResponse{}), nil
}

// Run is the handler for the Run RPC. It receives the command, resolves it,
// takes the device's auto-lock and runs the command's modules while a
// session.Broker carries their I/O over the stream (see run).
//
// Errors: CodeInvalidArgument if the first message is not a command, the
// arguments cannot be resolved (Command.ModuleArgs) or the client breaks the file
// transfer protocol (session.ErrBadFileTransfer); CodeNotFound for an unknown
// device or command; CodeFailedPrecondition when another owner holds the device,
// it is already running the same command for the caller or the agent is
// shutting down; CodeAborted if the initial receive or a module fails, or the
// agent aborts the run while it stops;
// CodeCanceled/CodeDeadlineExceeded on cancellation; a failed stream keeps the
// transport's connect code; CodeInternal otherwise.
func (a *rpcService) Run(
	ctx context.Context,
	stream *connect.BidiStream[pb.RunRequest, pb.RunResponse],
) error {
	identity, err := caller(ctx)
	if err != nil {
		return err
	}

	user := identity.User()

	// Set the RPC scope once; it flows through run, the session backend and the
	// modules on ctx, so each only logs its own concern.
	ctx = log.With(log.WithScope(ctx, "rpc"), "rpc", "Run", "user", user)
	l := log.FromContext(ctx)
	l.Info("request received")

	err = a.run(ctx, rpc.NewRunStream(stream), user)
	logRunSummary(l, err)

	return err
}

// logRunSummary logs how a Run ended, at a level that tells an operator
// whether the agent is at fault: a run that was cancelled, that the agent
// refused because of the request or the device's state, or that the client
// broke off with a protocol error is a warning, and only a failure, such as a
// failed module or a broken stream, is an error.
func logRunSummary(l *slog.Logger, err error) {
	switch code := connect.CodeOf(err); {
	case err == nil:
		l.Info("request finished successfully")
	case code == connect.CodeCanceled, code == connect.CodeDeadlineExceeded, errors.Is(err, errAbortedByShutdown):
		// Ended from outside, by its client or by the agent stopping: expected,
		// not a fault.
		l.Warn("request cancelled", "err", err)
	case errors.Is(err, session.ErrBadFileTransfer):
		// The client broke the file transfer protocol while its command ran:
		// the client's fault, but not a refusal, as the modules had started.
		l.Warn("request ended by a client protocol error", "err", err)
	case code == connect.CodeInvalidArgument, code == connect.CodeNotFound, code == connect.CodeFailedPrecondition:
		// Refused because of the request or the device's state: the client
		// must change the request or wait, and the agent has nothing to fix.
		l.Warn("request refused", "err", err)
	default:
		l.Error("request finished with error", "err", err)
	}
}
