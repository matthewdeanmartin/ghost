# Ser Horse with Granite on AlmaLinux

The operator runs one llama.cpp server. Both Ghost sites can use it.
Each realm has its own charter, diary, note and SQLite database. On a
waking, Go measures the host and Granite reads the charter, recent diary
and measurements before writing. A failed reflection leaves a partial
run with explicit attribution. The sites remain readable without inference.

## Shared admin site

Linux and Windows build the same Angular application. On startup it asks
the running server for `/api/v1/capabilities`. The [provider flags](../../../src/internal/features/admin.go)
reflect the platform dispatcher and this installation’s machine config.
The Linux dispatcher selects observation mode. A local model enables the
model page. A full installation can have Docker without an Immich directory.
Changing a preference in Settings cannot install a provider.

[Navigation and routes](../../../ui/src/app/capabilities.ts) use the same
flags, including redirects and links inside pages. The server separately
enforces same-user access and read-only endpoints. The standalone Pages
demo keeps its simulated providers. To add a provider, expose its read API
and flag, map its pages and links, then test both enabled and absent cases.

Use **Ghost → Diary** for history and **Workflows → Wakings** to see what
the model received. **Observability → Sensors → linux_thermal** charts
each labelled temperature. Theme preferences are saved per browser origin.

## First install

Run from the repository root as the desktop user with Go, Node 26, npm
and curl installed. Review [the model unit](ser-granite.service) first.
It expects a Vulkan build of llama-server in `~/.local/bin` and the
Granite 4.1 3B Q3_K_S GGUF in `~/GhostBench/models`. Its 5120-token
context and Vulkan0 selection were tested here. The model API listens
on loopback without user authentication. Use only on a trusted host.

Use a fresh application directory or review the existing private config
before switching from the [console canary](../README.md). Stop the old
canary site and disable any old ghost-canary and ghost-pulse timers first.
Keep existing charters and history.

```sh
set -e
umask 077
app="$HOME/.local/lib/ghost"
units="$HOME/.config/systemd/user"
state="$HOME/.local/state"
mkdir -p "$app" "$units" "$state/ser-granite/slots" "$state/ghost-canary"
make ui
(cd src && go build -o "$app/ghost" ./cmd/ghost)
cp config.json "$app/"
cp -n deploy/linux/local/config.example.json "$app/config.local.json"
cmp deploy/linux/local/config.example.json "$app/config.local.json"
cp -n BUDDHA_NATURE.template.md "$state/ghost-canary/buddha_nature.md"
cp -r deploy/linux/local/ser-* "$units/"
systemctl --user daemon-reload
systemctl --user enable --now ser-granite.service
curl --noproxy '*' -fsS --retry 10 --retry-connrefused --retry-delay 3 http://127.0.0.1:18800/health
GHOST_REALM=canary GHOST_STATE="$state/ghost" "$app/ghost" doctor
GHOST_REALM=canary GHOST_STATE="$state/ghost" "$app/ghost" run --once --canary
systemctl --user enable --now ser-site@canary.service ser-observe@canary.timer
```

If `cmp` stops the install, reconcile the local profile by hand before
continuing. Check [canary](http://127.0.0.1:8788/) for the correct name,
Granite byline, diary, note and readings. A manual run bypasses scheduling.

## Production

After accepting canary, use the same shell to seed an independent charter.
Starting the production oneshot creates a real scheduled observation if due.

```sh
mkdir -p "$state/ghost"
cp -n BUDDHA_NATURE.template.md "$state/ghost/buddha_nature.md"
systemctl --user start ser-observe@prod.service
systemctl --user enable --now ser-site@prod.service ser-observe@prod.timer
systemctl --user list-timers 'ser-*'
```

Open [production](http://127.0.0.1:8787/) in the same signed-in Linux
account. Both sites require local socket ownership and are read-only.
Refresh to see new entries. Chat, mail, repairs and build tracking are off.

Production opportunities occur at 03:00, 09:00, 15:00 and 21:00 local time.
Canary runs daily at 15:30. Neither wakes the machine. Persistent timers
can catch up when the user manager returns. The canary drop-in orders
simultaneous catch-up after production. A shared lock prevents concurrent
model requests. A recent successful scheduled observation
suppresses duplicate work within half the configured six-hour interval.
No availability pulse runs. Times without measurements remain unknown.

## Optional HTTPS and hub

For HTTPS, put a trusted certificate and its private key in the production
state directory under `tls/ghost.pem` and `tls/ghost-key.pem`. Set
`GHOST_TLS_HOST` in both site units to a name on that certificate that
resolves to loopback. Restart both sites. Production uses port 8443 and
canary uses 8444. A missing certificate or key stops startup. Leave the
variable unset to keep the HTTP ports above.

To share cases, [enroll the production state directory](../../../hub/README.md).
With the same working directory and environment as the production service,
run `ghost hub sync` to check in and `ghost hub status` to check the result.
Each new observation syncs disk, memory and drive health cases and collects
replies. It also sends a [profile](../../../hub/README.md#what-it-holds) of the
computer. Drive health comes from udisks, if it is installed.
The canary has its own state directory and never uses the production key.

## Inspect or stop

```sh
systemctl --user status ser-granite.service 'ser-site@*' 'ser-observe@*.timer'
systemctl --user show ser-observe@prod.service -p Result -p ExecMainStartTimestamp
systemctl --user --failed
```

Check the private server log in `~/.local/state/ser-granite/server.log`
if inference fails. After fixing the cause, start the affected observation
service to retry a partial run. To retire the installation, disable both
timers, wait for active observations to finish and stop the sites and
dedicated server. Leave state intact.

```sh
systemctl --user disable --now ser-observe@prod.timer ser-observe@canary.timer
systemctl --user list-units 'ser-observe@*.service'
# Continue after active observations finish.
systemctl --user disable --now ser-site@prod.service ser-site@canary.service ser-granite.service
```
