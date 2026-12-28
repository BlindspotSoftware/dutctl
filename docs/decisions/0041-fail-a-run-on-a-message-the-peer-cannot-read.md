---
status: accepted
date: 2026-12-11
---

# Fail a run on a message the peer cannot read

## Context and problem statement

`RunRequest` and `RunResponse` carry their payload in a `oneof`. A peer that
receives a field number its generated code does not have reads an empty
`oneof`: the message parsed, but there is nothing in it to act on. Both ends
logged such a message and went on, which is safe only as long as the sender
does not wait for an answer to it.

Nothing held that line. After
[ADR-0040](0040-transfer-files-in-chunks-over-the-run-stream.md) replaced
`FileRequest` with `FileTransferRequest`, a client and an agent from either
side of that change deadlocked: the agent asked for a flash image and waited
in `RequestFile`, the client dropped the request it could not read with a
warning, and the run hung until the agent was restarted, holding its device
the whole time. The version handshake of
[ADR-0023](0023-reject-rpcs-from-another-major-version.md) did not see it,
because `buildinfo.Version` is the version of the last release and the change
landed between two of them: both builds advertised the same version.

What does a peer do with a message it cannot read, and what keeps the version
it advertises worth comparing?

## Considered options

- **Ignore it, as before**: log the message and go on.
- **Ignore it, and bound every wait**: keep ignoring, and give each side that
  waits for an answer a timeout.
- **Fail the run**: end the run on the first message the peer cannot read.

## Decision outcome

Chosen option: **fail the run**, because a message that cannot be read means
the two builds do not share one protocol, and nothing that follows on that
stream is trustworthy either. Timeouts would turn each deadlock into a long
wait and still leave the user without the cause.

- A `RunRequest` or `RunResponse` whose `oneof` this build cannot read ends the
  run, on whichever side receives it, with a message that names the remedy:
  the two have to come from the same release.
- The agent answers with `FailedPrecondition`, the code it already gives a
  client of another major version: the request is well formed, and only a
  rebuilt peer can serve it
  ([ADR-0025](0025-map-errors-to-connect-codes-only-in-rpc-handlers.md)).
- This narrows rule 2 of ADR-0040, "a peer ignores fields and messages it does
  not know", to fields. An unknown field inside a message the peer knows is
  still ignored, so the transfer protocol keeps growing by optional fields; a
  new kind of `RunRequest` or `RunResponse` is a breaking change from now on.
  The other four rules of that list stand.
- A change that breaks the protocol between dutctl and dutagent is a breaking
  change, so release-please gives the next release a version of its own and the
  handshake has something to compare. `buildinfo.Version` names the last
  release until it does, so the handshake guards released pairs and the
  unreadable message guards every pair, builds from a branch included.

### Consequences

- Good, because protocol drift fails on the first message that shows it, with
  a line that names the remedy, instead of hanging a run and holding a device
  until an admin restarts the agent.
- Good, because the guard does not rest on the versions the two advertise,
  which builds between two releases cannot keep honest.
- Bad, because a new kind of `RunRequest` or `RunResponse` can no longer reach
  one side before the other, so such a change updates both ends together.
- Bad, because a client written outside this repository that sends a message of
  its own now fails its run instead of being ignored.

### Confirmation

`TestUnknownMessageFromClientFailsRun` in
[internal/dutagent/session](../../internal/dutagent/session) drives the broker
with a `RunRequest` the agent cannot read and checks that the worker ends the
run and tears the session down. The row "client sends a message the agent
cannot read" of `TestRunHoldsDeviceUntilModulesReturn` in
[cmds/dutagent/run_test.go](../../cmds/dutagent/run_test.go) answers a module
waiting in `RequestFile` with such a message and checks that the module is
released, the device freed and the run failed with `FailedPrecondition`.
`TestRunRPCUnreadableMessageEndsTheRun` in
[cmds/dutctl](../../cmds/dutctl) checks the other direction.

## More information

- [ADR-0023](0023-reject-rpcs-from-another-major-version.md): the version
  handshake this backs up where it cannot see, between two releases.
- [ADR-0040](0040-transfer-files-in-chunks-over-the-run-stream.md): the
  transfer protocol whose rule 2 this narrows, and the change that first made
  the deadlock reachable.
- [CONTRIBUTING.md](../../CONTRIBUTING.md#breaking-changes): what a breaking
  change is and how it is committed.
