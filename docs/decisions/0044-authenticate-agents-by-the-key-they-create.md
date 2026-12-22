---
status: accepted
date: 2026-12-11
---

# Authenticate agents by the key they create

## Context and problem statement

dutagent and dutserver serve TLS beside h2c
([ADR-0043](0043-serve-tls-beside-cleartext-http-2-on-one-port.md)). TLS
encrypts a connection, but it does not tell the client whom it reached: any
machine that answers at an agent's address can pose as the agent. The agent
names the files the client reads and writes
([ADR-0014](0014-let-the-agent-access-client-files-the-user-did-not-name.md)),
so such a machine can read and write the user's files.

Clients are laptops, CI job containers that start empty for every job, and the
dutserver relay. Agents run on single-board computers that get reinstalled, and
are reached over VPNs and lab networks by a DNS name, a short name or an IP
address.

How does a client know that it reached the agent it means, without setup on
either side?

## Decision drivers

- No setup and no new flag on agents or clients.
- Callers that keep no state, such as CI job containers, can still check an
  agent.
- Caller identity stays as [ADR-0026](0026-defer-authentication-to-mtls.md)
  decided.

## Considered options

- **A certificate from a public CA**: each agent gets a certificate for its DNS
  name through ACME, which every client already trusts.
- **A private CA**: a certificate authority of the lab signs each agent's
  certificate, and every client gets its root certificate.
- **A key the agent creates**: each agent creates its own key, and a client
  checks it against a pin, a hash of the agent's public key.
- **Encryption only**: TLS with a certificate that no client checks.

## Decision outcome

Chosen option: **a key the agent creates**, because it needs no certificate
authority, no DNS name and no setup, on the agent or on any client. A public CA
needs an issuer with credentials for the lab's DNS zone that renews each
agent's certificate every few weeks and copies it to the agent, and it puts the
agents' names into public logs. A private CA has to reach every client first:
each laptop, each CI job container and each custom job image. Encryption only
lets any machine that answers at the agent's address read and write the
client's files.

- On its first start, dutagent creates an ECDSA P-256 key in
  `$XDG_STATE_HOME/dutctl/key.pem`, by default
  `~/.local/state/dutctl/key.pem`, readable by its user only, and keeps it from
  then on. dutserver uses the same file, so a host has one key, whichever of
  them serves. At every start the server makes a self-signed certificate for
  the key in memory. There is no flag. A key file that the server cannot read
  or parse, or that others may read or write, ends the start; it is never
  replaced, as a new key would change the pin that clients know. The checks
  `-check-config` and `-dry-run` create no key.
- Without a place for a key, no state directory, neither `XDG_STATE_HOME` nor
  `HOME`, or one it cannot create the key in, the server warns and serves h2c
  only. An agent that ran as a service without `HOME` before keeps serving its
  callers, rather than failing to start after an update.
- The pin of a key is `sha256:` and the SHA-256 hash of its public key, the
  certificate's SubjectPublicKeyInfo, in base64url without padding. dutagent
  and dutserver log it as `pin` in the line that names the address they listen
  on.
- An address is `[http://]host[:port][#<pin>]`, wherever an agent's or
  dutserver's address goes: `dutctl -s`, a host in the TUI, `dutagent -server`
  and the address an agent registers with dutserver. A pin after `http://`,
  and any scheme but `http://`, is refused.
- Over TLS, the client checks the key of the agent's first certificate and
  nothing else of it: no name, no issuer, no expiry. It checks the key once the
  handshake has proved that the agent holds it, and before a request is sent.
  With a pin in the address, the key must match the pin.
- The pin is optional, because a pin in every address is setup for every user.
  Without one, dutctl trusts the key on first use, as ssh does: it appends the
  address with the pin to `$XDG_STATE_HOME/dutctl/known_agents` and warns with
  that address. From then on the first line for the address decides, and
  another key fails with an error that names the file and the line to delete.
  A line that is no address with a pin, or a file dutctl cannot read, fails
  every check until it is fixed. Without a place for the file, or with a file
  it cannot write, dutctl trusts the key for that run only and warns. An
  address with a pin never touches the file.
- dutagent and dutserver trust no key on first use: they have nobody to warn.
  `dutagent -server` takes the server's pin or `http://`. An agent registers
  its address with its pin, and dutserver dials it over TLS and checks the
  key; an agent without a key registers its address alone, and dutserver dials
  it over h2c.
- Callers stay unauthenticated, as ADR-0026 decided: the agent takes the name in
  the From header as before. A client key can later be checked in the same TLS
  handshake, and the interceptor of ADR-0026 then takes the identity from it.

This adds to
[ADR-0001](0001-split-dut-control-into-an-agent-and-a-thin-client.md): the
client keeps the keys of the agents it reached, but still no knowledge of their
devices. It adds to ADR-0026: agents are authenticated now, callers not yet.

### Consequences

- Good, because a new agent and a new client talk over TLS without setup, and a
  client that pinned an agent, or reached it once, notices another machine at
  its address.
- Good, because the pin goes wherever an address already goes, without a new
  flag, field or configuration key.
- Bad, because an address without a pin checks nothing on first contact: a
  machine that answers first gets the access to the user's files that ADR-0014
  gives the agent. Each call from a fresh CI container is a first contact, and
  so is each spelling of an address, a short name, a DNS name or an IP
  address: only a pin protects them.
- Bad, because callers with a client of their own, such as the dutctl step of
  FirmwareCI, keep speaking h2c, without encryption or a check of the agent,
  until they change.
- Bad, because an agent that lost its key file has a new key, and every client
  and configuration that knows the old one fails until it takes the new pin.
  There is no second key to roll over to.
- Bad, because agents installed from one copied image share its key, and each
  can pose as the others, unless the key is deleted from the image.
- Bad, because dutserver does not authenticate a registration: anyone who
  reaches it can register devices with an address and a pin of their choice.
  It keeps the pin an agent registered first, so an agent with a new key is
  refused until dutserver restarts.
- Bad, because whoever can read the key file can pose as the agent, and so can
  every command the agent runs, as it runs as the same user.
- Bad, because dutctl trusts a key for one run when it cannot write
  `known_agents`, and so checks the next run as a first contact again.
- Bad, because an agent without a place for its key, as a service without
  `HOME`, serves h2c only, and a client fails to reach it over TLS until its
  admin gives it one or the client writes `http://`.
- Neutral, because the address grammar and `known_agents` belong to the command
  line, the best-effort tier of
  [ADR-0028](0028-tier-the-public-interfaces-for-v1-0-0.md), and the address
  an agent registers to the relay protocol, which is alpha
  ([ADR-0034](0034-version-the-relay-protocol-as-alpha.md)). The RPC protocol
  `dutctl.v1` does not change.

### Confirmation

[internal/rpc/key_test.go](../../internal/rpc/key_test.go) covers the key file.
`TestClientChecksThePin`, `TestClientChecksOnlyTheLeaf`,
`TestClientAsksTrustWithoutAPin` and `TestClientAsksTrustOnlyAfterTheProof` in
[internal/rpc/client_external_test.go](../../internal/rpc/client_external_test.go)
cover the client's check, and the `TestKnownAgents` tests in
[cmds/dutctl/known_agents_test.go](../../cmds/dutctl/known_agents_test.go) the
trust on first use. `TestRPCTrustsAnAgentOnFirstUse` and
`TestRPCChecksAPinnedAgent` in
[test/integration/rpc_test.go](../../test/integration/rpc_test.go) run dutctl
against dutagent.

## More information

- [ADR-0043](0043-serve-tls-beside-cleartext-http-2-on-one-port.md): the TLS
  that the key is served with.
- [ADR-0001](0001-split-dut-control-into-an-agent-and-a-thin-client.md) and
  [ADR-0026](0026-defer-authentication-to-mtls.md): the decisions this record
  adds to.
- [ADR-0014](0014-let-the-agent-access-client-files-the-user-did-not-name.md):
  why the client has to know its agent.
- [ADR-0018](0018-identify-callers-by-the-http-from-header.md): the caller's
  identity, still the name it asserts.
- [docs/agent-keys.md](../agent-keys.md) describes the keys for users, and
  [packaging/README.md](../../packaging/README.md#the-agents-key) for admins
  of a packaged agent; [internal/rpc/key.go](../../internal/rpc/key.go) and
  [cmds/dutctl/known_agents.go](../../cmds/dutctl/known_agents.go) implement
  them.
