# S13 — the ghost moves in

PI1. This laptop is the app's final installation site. The ghost stops being
something an agent starts by hand. It runs from logon, watches its own
service, keeps tests out of the real record, and serves its site over HTTPS
to its owner only.

## Asked for (2026-12-09)

> add a monitoring target for "ghost's harness- the shedule, log, sqlite
> database, admin UI" … come up with a way to deploy to a permanent
> webserver, somethin with a trust https cert … separate Canary (ghost avatars
> that are unit tests, integration tests, bench runs, simulations, etc) vs
> production ghost. Right now they share the same db.

Decisions (operator's answers): separate state dirs; manual runs are canary
unless `--prod`; mkcert, `ghost.local`, port 443, Windows auth without a
prompt; site and model both as logon tasks, shown on a new admin tab.

## Built

### 1. The harness sensor (`internal/sensor/harness.go`)

Tier 0, so it reads on every run. It checks:

- **Tasks.** All three, through `schtasks /query /FO CSV /V`, read by header name.
  Host name and run-as user are dropped.
- **Schedule.** The newest *finished* scheduled run, from the store.
- **Logs.** `ghost.log` and `llama-server.log`.
- **Database.** Size, WAL size and `PRAGMA quick_check`.
- **Admin site.** Whether it answers on 443 or 8787.

Go names every problem (`HarnessPayload.Problems`). The letter and the tasks
page both use that one list.

| Severity | Condition |
|---|---|
| critical | `quick_check` is not ok; the wake-up task is missing |
| warning | a logon task is missing or its last result is a failure; no scheduled run for 3× the interval; site down; a log over 512 MB; WAL over 256 MB |

The 512 MB log threshold is about 5,000 days of normal llama-server logging.
Crossing it means something is spewing, which is the shape of the 70 GB
console incident.

### 2. Production and canary (`cmd/ghost/realm.go`, `config.UseCanary`)

| Invocation | Realm |
|---|---|
| `ghost run` (the scheduled task runs `run --prod`) | production |
| `ghost run --once` | **canary** |
| `ghost run --once --prod` | production |
| `ghost run --fixtures NAME` | canary, always; `--prod` is refused |
| `GHOST_REALM=canary` | canary; `--prod` is refused |

The canary is a separate avatar in `%USERPROFILE%\.ghost-canary`, with its own
DB, Maildir, diary and logs. Its `buddha_nature.md` is seeded from the repo
template and marked CANARY, never copied from production. Three things stay
machine-wide in the production dir:

- **The run lock.** There is one GPU and one resident model.
- **The TLS certificate.**
- **Recorded fixtures.** They are recorded from production and replayed into
  the canary.

`ghost serve --canary` shows the canary's record under an orange banner, on
8443 with a certificate or 8788 without one.

Verified live: a `--once` run delivered its letter to the canary Maildir.
Production's mail count and diary size were unchanged.

### 3. Tasks (`cmd/ghost/schedule.go`)

`ghost schedule install|status|remove|xml` manages three tasks. All run as
the operator, unelevated, and only while the operator is logged on.

| Task | Trigger | Action |
|---|---|---|
| Ghost | daily, every N h | `ghost.exe run --prod` |
| Ghost admin site | logon, repeat every 5 min, IgnoreNew | `conhost --headless ghost.exe serve` |
| Ghost model server | logon | `conhost --headless bash start-model.sh` |

Lessons learned building this:

- **RestartOnFailure is not a watchdog.** It fires only when a task fails to
  launch. A repeating trigger with IgnoreNew is the watchdog: repetitions are
  ignored while the site runs and start it again if it has died. The model task
  has no repetition, so it never restarts a server that the operator stopped
  for a bench run.
- **`conhost --headless`** hosts a console program with no window. Without it,
  a logon task leaves a console window on the desktop for as long as it runs.
- **`schtasks /End` kills conhost, not its child.** An orphaned `ghost serve`
  kept the port, and the "restarted" site went on serving the old binary.
  `ghost serve` now exits when a conhost parent exits
  (`cmd/ghost/parent_windows.go`).
- **Registering the wake-up task with `StartWhenAvailable`** runs the missed
  slot at once. That run is real; expect a letter.
- **schtasks CSV does not escape quotes** inside "Task To Run". The parser
  uses LazyQuotes.

### 4. The tasks tab (`/tasks`)

The page shows what's wrong, the three tasks, sizes and integrity, the last
scheduled run, and how the site is served (address, certificate, who it
answers). The web package still executes nothing: `ghost serve` re-reads the
harness sensor every 5 minutes outside any request, and the page renders the
latest reading.

### 5. HTTPS and "Windows auth without a prompt"

**TLS.** `ghost serve` serves HTTPS whenever
`%USERPROFILE%\.ghost\tls\ghost.pem` and `ghost-key.pem` exist. Production
then uses 443, still on 127.0.0.1; Windows has no privileged ports, so this
needs no elevation. `ghost tls` shows the certificate's status and prints the
steps. The ghost installs nothing itself, because trusting a root CA and
editing the hosts file are the operator's decisions:

1. `winget install FiloSottile.mkcert`
2. `mkcert -install`
3. hosts entry `127.0.0.1 ghost.local` (elevated editor), or skip and use
   `https://ghost.localhost/`, which browsers resolve to loopback by themselves
4. `mkcert -cert-file … -key-file … ghost.local ghost.localhost 127.0.0.1`

**No mDNS.** Advertising `ghost.local` would announce the laptop on every
network it joins, hotel Wi-Fi included.

**Who the site answers** (`internal/winauth`). Every connection is loopback, so
Windows can say which process opened it (`GetExtendedTcpTable`). That
process's token gives the user's SID, and the site serves only its own SID.
This is the Windows counterpart of `SO_PEERCRED`. There is no prompt and no
browser setup. The check fails closed: no verdict, no page.

- **Refused:** other Windows accounts; containers and WSL (their traffic
  arrives owned by a system process); services; the lab stacks.
- **Not refused:** code already running as the operator. Nothing at this layer
  can tell it from the browser.

**HTTP Negotiate (NTLM/Kerberos) was tried first and reverted.** The operator
signs in with a Microsoft account (CloudAP). An SSPI loopback handshake failed
with `SEC_E_NO_CREDENTIALS` on the client's second leg, so a browser would have
*prompted* for the Microsoft account password, the opposite of what was asked.

## Left for the operator

- **mkcert steps 1–4**, then restart the site task. Until then the site is
  plain HTTP on 8787.
- **"Ghost model server"** is registered but not started. The server you
  started by hand is still running. At your next logon the task takes over.

## Open

- **No automatic certificate renewal.** mkcert certificates last about 2 years;
  the tasks page shows the days left. A harness warning at 30 days would be
  cheap.
- **`ghost probe harness`** does not exist, because the sensor needs the
  store. Use the tasks tab.
