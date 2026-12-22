# Packaging

This directory contains files that are included in Linux distribution packages, such as systemd service. These files are designed to make an application run correctly and securely.

The various distribution packages are created with [GoReleaser](https://goreleaser.com/), which internally uses [nFPM](https://nfpm.goreleaser.com/) packager. For more information see `.goreleaser.yaml` configuration file.

NOTE: We do not use `GoReleaser` to create releases, only to create Linux distribution packages.


## `dutagent.service`
A systemd service to run `dutagent`. It is hardened and locked down, so that it runs with least privilege possible, under non-root user. Defines arguments for the `dutagent`, networking port to use, location of configuration file, restart conditions, and so on.

### Stopping and restarting
With this unit, `systemctl stop` and `systemctl restart` do not cut running work short: `dutagent` takes no new work and waits until the running commands and device reservations have ended, then stops. Meanwhile the owner of a reservation can still run commands on that device, so a job can finish. An idle agent stops at once. To update a worker without waiting for the restart to finish, use `systemctl restart --no-block dutagent`. A reboot stops the agent the same way, but systemd forces the reboot after 30 minutes; stop the agent first.

To abort the running commands instead, signal `dutagent` once more; signalling it again while it aborts makes it exit at once:

```
systemctl kill --kill-whom=main dutagent
```

Leave out `--kill-whom=main` (`--kill-who=main` before systemd 252) and the signal also reaches the tools `dutagent` runs, such as a flash programmer, which then stop mid-operation. The unit sets `KillMode=mixed` and `TimeoutStopSec=infinity` for this; dutagent itself does not depend on systemd. The configuration is read only at start, so a changed configuration takes effect with the restart. [docs/dutagent-shutdown.md](../docs/dutagent-shutdown.md) shows the stages in detail.

### The agent's key
On its first start, `dutagent` creates the key it serves TLS with in `/var/lib/dutagent/.local/state/dutctl/key.pem`, under the `HOME` the unit sets, readable by the `dutagent` user only. It logs the key's pin next to the address it listens on:

```
sudo journalctl -u dutagent -g 'rpc service listening' -n 1
```

The same pin, read from the key file:

```
echo sha256:$(sudo openssl pkey -in /var/lib/dutagent/.local/state/dutctl/key.pem -pubout -outform DER | openssl dgst -sha256 -binary | openssl base64 -A | tr '+/' '-_' | tr -d =)
```

Give users the address with the pin, `worker#sha256:...`, so dutctl checks the key from the first connection on; see [docs/agent-keys.md](../docs/agent-keys.md).

An upgrade does not restart a running `dutagent`: restart it, then read the pin. The key stays when the package is removed, purged or installed again, as everything under `/var/lib/dutagent` does, so the worker keeps its pin. Keep the file when you set a worker up anew, and put it back owned by the `dutagent` user with mode 0400: with a new key, every client that knows the old one fails until it takes the new pin. When you copy the system of one worker to another, delete the key from the copy, not on the worker you copy from, so that each creates a key of its own. Run `dutagent` by hand as the `dutagent` user only: under another user, such as root, it finds another `HOME` and creates another key. The commands `dutagent` runs, such as a shell command in its configuration, run as the same user and can read the key.


## `packaging/dutagent.sysusers`
The systemd service needs a non-root user to run, with correct privileges (for example to access serial devices). For this we use `systemd-sysusers` tool to create a user and group with correct privileges. This is done automatically by `systemd` on installation of the distribution package.


## `packaging/dutagent.tmpfiles`
Just like with `sysusers` case, we use `systemd-tmpfiles` tool to create directories needed by `dutagent`, with correct ownership and permissions. This is done automatically by `systemd` on installation of the distribution package.


## `packaging/dutagent.modules-load`
`dutagent.service` allows USB serial ports with `DeviceAllow=char-ttyUSB`, and systemd looks up the `ttyUSB` class only when the service starts. If no USB serial adapter was present at that time, for example because the adapter sits on a board that is still switched off after a reboot of the worker, the class does not exist yet, and every later open of a `/dev/ttyUSB*` fails with "operation not permitted" until `dutagent` restarts. This file is installed to `/usr/lib/modules-load.d/dutagent.conf`, so `systemd-modules-load` loads `usbserial`, which registers the `ttyUSB` class, at every boot before `dutagent` starts.
