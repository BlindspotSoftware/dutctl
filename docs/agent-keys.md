# Agent keys

For users of dutctl: how dutctl knows that it talks to the agent you meant, and
what to do when it refuses one.

> **In short.** dutctl speaks TLS to an agent and checks the key the agent
> shows. An address may pin the key, as in `rpi#sha256:...`. Without a pin,
> dutctl trusts the key an agent shows first, as ssh does, and refuses any other
> key from then on. An agent without TLS takes an address with `http://`. The
> key tells you who the agent is; nothing tells the agent who you are.

## Addresses

| `-s`                 | dutctl                                                     |
| -------------------- | ---------------------------------------------------------- |
| `rpi`, `rpi:2025`    | speaks TLS, trusts the agent's key on first use            |
| `rpi#sha256:...`     | speaks TLS to the agent with that key only                 |
| `http://rpi`         | speaks cleartext HTTP/2 and checks no key                  |
| `https://rpi`        | refuses it: an address without a scheme is dialed over TLS |

The port defaults to 2024. A pin is `sha256:` and 43 characters, the SHA-256
hash of the agent's public key in base64url. The agent creates its key on its
first start and logs the pin at every start, `pin=sha256:...`, next to the
address it listens on. For an agent installed from a package, see
[the agent's key](../packaging/README.md#the-agents-key). A dutctl older than
this one takes neither a pin nor `http://`.

In scripts and CI, pin the address: a fresh runner knows no agent and trusts
whatever answers first.

## First use

Without a pin, dutctl trusts the key an agent shows the first time and warns:

```
⚠ 1 warning(s) during run:
  - trusting the agent's key on first use address=rpi:2024#sha256:...
```

It keeps the address with its pin in `$XDG_STATE_HOME/dutctl/known_agents`, by
default `~/.local/state/dutctl/known_agents`, a file it creates for you alone.
Compare the pin with the one the agent logs. From then on the file decides: the
key passes without a word, and any other key is refused. The file holds one
address per line, as `-s` takes it, so you may add the line of an agent yourself
before you first connect, with the pin its admin gave you. A line that is no
address with a pin stops every check until you fix or delete it.

If dutctl cannot write the file, without a home directory for instance, it
trusts the key for the run, refuses another key in the same run, and warns every
time.

An address with a pin never touches the file.

## A changed key

```
wrong key: rpi:2024 shows the key sha256:B..., not sha256:A... that line 3 of /home/you/.local/state/dutctl/known_agents trusts; if the agent's log shows the new key, delete the lines for rpi:2024
```

An agent gets a new key when it lost its key file: it was set up anew, it runs
as another user, or its system was copied from another agent, or another host
answers at the address. Ask the agent's admin for the new pin before you delete
the lines. For an address with a pin, the message names the pin of the address
instead of the line.

The file holds one key for each address. If one address leads to different
agents, a port forward that changes for instance, give each agent an address of
its own, with its pin.

## Agents without TLS

An agent older than this dutctl serves no TLS, and neither does an agent without
a place to keep its key. dutctl says so:

```
dutagent at rpi:2024 serves no TLS: it runs an older release, or has no place to keep a key; if its log shows no pin, connect to http://rpi:2024
```

Over `http://`, nothing is encrypted and no key is checked. If dutctl knows a
key of the agent, it says instead that the agent answers without TLS, though
dutctl knows its key. Then the agent went back to a release without TLS, or
something between you and the agent may be posing as it: find out which before
you fall back to `http://`.

An agent serves TLS and cleartext HTTP/2 on one port, so a dutctl from before
TLS reaches it as before.

## The relay

dutctl talks to a [dutserver](../cmds/exp/dutserver/README.md) as to an agent,
over TLS with the dutserver's key, pinned or trusted on first use. dutserver and
dutagent keep their key in the same file, so the agent and the dutserver of one
user on a host show the same pin. The dutserver's pin covers the dutserver
only: the agents behind it are checked by dutserver, against the pins they
registered.

An agent registers with `-server host#sha256:...`, with the pin the dutserver
logs, or with `-server http://host` for a dutserver without TLS: the agent has
nobody to ask whether to trust a key. It registers its own address with its pin,
and dutserver dials it over TLS and checks the key. An agent without a key
registers its address alone, and dutserver dials it over cleartext. Update
dutserver before its agents: an older dutserver refuses an address with a pin.

## Limits

- The agent does not check you: it takes the name dutctl sends, see
  [device-access.md](./device-access.md#who-you-are). Nor does dutserver check
  an agent that registers: anyone who reaches it can register devices.
- dutserver refuses an agent that registers its devices again, with a new key
  or not, until dutserver restarts.
- Whoever can read the key file can act as the agent. The commands the agent
  runs, a shell command in its configuration for instance, can read it.
- A first contact through someone in between trusts their key, and they may do
  what an agent may: read and write files of yours during a run, `known_agents`
  included, see
  [ADR-0014](./decisions/0014-let-the-agent-access-client-files-the-user-did-not-name.md).
  Pin the address where that matters.
- There is no second key to roll over to: after a new key, every client needs
  the new pin.
