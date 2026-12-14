---
status: accepted
date: 2026-12-11
---

# Serve TLS beside cleartext HTTP/2 on one port

## Context and problem statement

Client and agent speak gRPC with connect-go over HTTP/2 without TLS (h2c)
([ADR-0002](0002-speak-grpc-over-cleartext-http-2-with-connect-go.md)).
Commands, their output, console input and flash images cross the network
readable by anyone on the path.

Agents are called by clients of every age: dutctl from before TLS, the dutserver
relay, and other programs with a client generated from the proto, some of them
over HTTP/1.1. They cannot all change at once, and an agent that serves TLS
only shuts out each of them until it changes.

Where do dutagent and dutserver serve TLS, and what happens to callers that
speak only h2c?

## Decision drivers

- Callers that speak only h2c or HTTP/1.1 keep working with new agents.
- No new flag, and no second port to open in a firewall or to register.

## Considered options

- **TLS only**: the server speaks TLS on its port, and h2c ends.
- **A second port**: TLS on a port of its own, beside h2c on the old one.
- **One port, chosen by the first byte**: a connection that starts with a TLS
  handshake gets TLS, any other h2c.

## Decision outcome

Chosen option: **one port, chosen by the first byte**, because callers that
speak only h2c keep working and an agent keeps the one port it has. TLS only
shuts those callers out. A second port needs a flag, a firewall rule and a
second address wherever an agent's address goes.

- dutagent and dutserver serve TLS 1.3, with HTTP/2 or HTTP/1.1, and cleartext,
  h2c or HTTP/1.1, on the port they listen on. A connection whose first byte is
  0x16, the type of a TLS handshake record, gets TLS; any other gets cleartext,
  as before. No HTTP request starts with that byte.
- The server reads the first byte on the first read of the connection, in the
  HTTP server's goroutine for it, so the server's header timeout bounds it. A
  connection that sends nothing holds up no other.
- A server without a key serves cleartext only.
- A client speaks TLS to an address without a scheme and h2c to one with
  `http://`, so whoever writes no scheme gets TLS, and cleartext is what one
  asks for. Each client has a transport for its one protocol: with one
  transport for both, Go's HTTP client sends a request for a TLS address over an
  h2c connection that is already open to the same host and port.
- The TLS handshake is part of the connection setup, which the dial bound of
  [ADR-0027](0027-cancel-work-through-contexts-without-a-deadline-on-run.md)
  covers: 10 seconds for the connection and its handshake together.

This supersedes ADR-0002, which served h2c only. Its other points stay in
force:

- connect-go on the standard `net/http` package, with the gRPC protocol
  (`connect.WithGRPC()`).
- The contract in
  [protobuf/dutctl/v1/dutctl.proto](../../protobuf/dutctl/v1/dutctl.proto), in
  the package `dutctl.v1`.
- buf lints the proto and generates the Go code, which is committed under
  `protobuf/gen`.

### Consequences

- Good, because clients from before TLS, and other gRPC tools, reach new agents
  over h2c or HTTP/1.1 as before.
- Good, because an agent keeps its one port: no new flag, and no firewall rule
  to change.
- Bad, because an address without a scheme no longer reaches an agent from
  before TLS: such an agent needs `http://` before its address.
- Bad, because every agent still serves h2c, so a caller that writes `http://`
  gets neither encryption nor a check of the agent.
- Bad, because TLS costs a round trip more when a client connects, and the
  agent's CPU time for encrypting all it sends, most on small boards.
- Bad, because a handler cannot tell TLS from h2c: a later check of client keys
  has to pass the TLS state on.
- Bad, because the servers wrap every connection, so a change in how `net/http`
  reads a new connection reaches them, as the header timeout in ADR-0002 did.

### Confirmation

`TestListenAndServeServesTLSAndCleartext`,
`TestListenAndServeServesBesideASilentClient`,
`TestListenAndServeWithoutKeyServesCleartextOnly` and
`TestListenAndServeRefusesTLS12` in
[internal/rpc/server_external_test.go](../../internal/rpc/server_external_test.go)
cover the server. `TestClientKeepsTLSAndCleartextApart` and
`TestClientReportsAnAgentWithoutTLS` in
[internal/rpc/client_external_test.go](../../internal/rpc/client_external_test.go)
cover the client. `TestRPCServesCleartext` in
[test/integration/rpc_test.go](../../test/integration/rpc_test.go) runs dutctl
against dutagent over `http://`. The proto is checked as before: `buf lint`,
then `buf generate`.

## More information

- Supersedes [ADR-0002](0002-speak-grpc-over-cleartext-http-2-with-connect-go.md).
- [ADR-0044](0044-authenticate-agents-by-the-key-they-create.md): the key that
  dutagent and dutserver serve TLS with, and how a client checks it.
- [ADR-0027](0027-cancel-work-through-contexts-without-a-deadline-on-run.md):
  the dial bound that covers the handshake.
- [internal/rpc/server.go](../../internal/rpc/server.go): the listener that
  tells TLS from h2c; [internal/rpc/client.go](../../internal/rpc/client.go):
  the client's transport.
