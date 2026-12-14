# Ghost on Linux

[Scope and acceptance](../../spec/ser/EPIC.md) · [Engineering plan](../../spec/ser/PLAN.md)

For the native Ser Horse deployment, follow [Granite, canary and production](local/README.md).
That installation uses the explicit `local` profile and separate user units.

The console and Docker path below uses the `go-only` profile. It supports
canary observations without model calls. Both paths require Docker checks
off and exclude mail, repairs, Windows jobs and filing. Keep private
configuration out of the Docker context.

## Develop from the repository root

```sh
docker compose build dev canary
docker compose run --rm dev
docker compose run --rm dev go test -count=1 ./...
docker compose run --rm dev python3 -X utf8 /work/build-cost.py
docker compose run --rm dev sh /work/check-peer.sh /out/ghost
docker compose run --rm canary doctor
docker compose run --rm canary
docker compose run --rm canary run --canary --opportunity
docker compose run --rm canary run --canary --opportunity
```

The dev service mounts source and public fixtures read-only and caches Go
builds. Edit on the host. Tests see changes immediately. Rebuild for changed
dependencies, the compiled `/out/ghost` or the AlmaLinux 10 image.
The latter runs as UID 10001 with no capabilities, a read-only root and a
private named volume. No Docker socket, published port or external network
is needed at runtime. Internet access is needed for a cold build.
`docker compose down` preserves the volumes.

Container counters can describe the Linux VM, shared kernel, overlay
filesystem or volume. These are neither physical HP readings nor measurements
of Ser Horse. A missing labelled thermometer or pressure file is ordinary.
Use a real host for resource cost, systemd, suspend, login and shutdown.
The container image is a console build. The dev peer check runs on loopback
inside a disposable namespace and drops privileges for the second request.

## Build cost

Run `python3 -X utf8 ../deploy/linux/build-cost.py` from `src` on the
actual Linux machine. The script warms the Go cache and a scratch
canary, alternates the order of three matched pairs and reports medians.
The Docker Desktop development screen on 13 December 2026 took 0.685 s
without collection and 0.725 s with collection. The observer used 14.4 ms
of CPU, peaked at 14,860 KiB RSS and accounted for 0 input and 552 output
blocks via wait4. These are short warm builds in a VM. Repeat with the
real workload before choosing a host budget.

## Native Go-only canary as the signed-in user

From a Linux checkout with Go, Node and npm installed, build into a fresh
private installation directory. Keep an existing private configuration.
The example avatar can be changed without changing capabilities.

```sh
umask 077
app="$HOME/.local/lib/ghost"
mkdir -p "$app" "$HOME/.config/systemd/user"
make ui
(cd src && go build -o "$app/ghost" ./cmd/ghost)
cp config.json "$app/"
cp -n deploy/linux/config.example.json "$app/config.local.json"
export GHOST_STATE="$HOME/.local/state/ghost" GHOST_REALM=canary
"$app/ghost" doctor
"$app/ghost" probe
"$app/ghost" run --once --canary
"$app/ghost" serve --canary
```

Use the same state environment for every manual command. The on-disk suffix
is `-canary`. The optional [observation site](http://127.0.0.1:8788/)
shows the last observation, job receipts, sensor history and findings.
Only the same Linux UID on IPv4 loopback is admitted. An unavailable socket
diagnostic, uncertain identity or different UID denies access. Keep the
browser in the same network namespace. There is no mail listener. The
shared Angular app skips chat polling on observation sites. Stop the foreground site
with Ctrl+C. The timers work without it.

## Scheduling, status and recovery

Review units before installing. The default six-hour cadence is paired with
`schedule.every_hours` in config.json. Change both together. Keep background
work disabled until the host build-cost comparison has been reviewed.

```sh
sh deploy/linux/verify-units.sh "$app/ghost"
cp deploy/linux/ghost-*.service deploy/linux/ghost-*.timer "$HOME/.config/systemd/user/"
systemctl --user daemon-reload
systemctl --user enable --now ghost-canary.timer
systemctl --user list-timers 'ghost-*'
journalctl --user -u ghost-canary.service -u ghost-pulse.service -n 50
```

The Go-only observer runs every six hours. Each observation records
available labelled temperatures in °C alongside CPU, memory and storage.
A missing thermometer is deferred. These snapshots can miss short peaks.

The optional `ghost-pulse.timer` checks availability every five minutes.
Leave it off on idle machines. If already enabled, stop it with
`systemctl --user disable --now ghost-pulse.timer`. Without pulses, Ghost
cannot establish continuous availability for a missed-schedule warning.
On machines using the pulse, gaps over seven minutes break continuity.
A late warning needs more than two eligible intervals without a scheduled
observation.

Login and calendar opportunities coalesce after success. A failed or
partial run can retry. Manual runs bypass the
opportunity check. No wake alarm or linger change. A failed unit is visible
in `systemctl --user --failed`. Check `doctor`, correct the failing resource
and start `ghost-canary.service` once for a scheduled retry.

```sh
systemctl --user disable --now ghost-canary.timer ghost-pulse.timer
```

Allow any running oneshot to finish. Keep the state and unit files for
diagnosis. No production promotion is included.

## Interpreting readings

CPU and swap use a 250 ms delta. Busy CPU, high allocated swap or one hot
sample alone generates no finding. Two consecutive samples below 10%
available memory with paging generate a warning. Restored headroom produces
an informational finding. These thresholds need field validation. Storage
uses space available to the current UID on root, home and state, once per
filesystem, with the configured warning and critical thresholds. No free
inodes on a filesystem reporting inode counts is critical. A required read
failure makes the wake partial. Only reduced measurements and role labels
are stored. No process arguments or file contents are collected.
