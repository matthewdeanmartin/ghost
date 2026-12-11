# S27 — managing Immich

PI2. Planned 2026-12-10. **Built by Astra** from this spec. Written by Claude.

## For the builder: read this first

- Read `AGENTS.md`, `CONTRIBUTING.md` and `DESIGN.md` before writing code.
  The three rules most often broken are in AGENTS.md: **no co-author or
  attribution trailers on commits, ever**; **this repo is public** (no host
  names, user paths, mail addresses; run the grep in CONTRIBUTING.md before
  each commit); **no model output reaches a shell** (`exec.Command` takes
  literal arguments, and `src/boundary_test.go` enforces it).
- **Every string a person or the model reads is given below, verbatim.**
  Use them exactly. If one does not fit, stop and ask; do not write new
  wording.
- Go standard library only. `make check` must pass. Each item in "Tests"
  is required; for each guard, break it once by hand and confirm a test
  fails, then restore it (the repo calls this a mutation check).
- Do not start, stop or reconfigure Immich, Docker or the model server while
  building. Tests use fakes. The operator runs Immich.
- Use a **canary** run for any live check: `ghost.exe run --once` without
  `--prod`. Never touch `%USERPROFILE%\.ghost` (production).

## Why

> "I've decided that https://github.com/immich-app/immich will be the 1st
> docker container."

Immich is a self-hosted photo library. On this laptop it runs from a folder
inside the home-lab folder (`lab_dir` in config), with its **machine
learning turned off** (the operator's decision: the 4 GB GPU belongs to the
ghost's model). The ghost should know whether Immich is up and say so in
plain words when it is not, and restart it when the operator approves.

## Facts about Immich this spec relies on

From Immich's own `docker/docker-compose.yml` (release v3):

- Compose project name: `immich` (the file says `name: immich`).
- Containers: `immich_server`, `immich_redis`, `immich_postgres`, and
  `immich_machine_learning`, **which is off here** and must not be expected.
- The server listens on port 2283. `GET /api/server/ping` answers
  `{"res":"pong"}`. `GET /api/server/version` answers
  `{"major":N,"minor":N,"patch":N}`.
- The stock compose file publishes `'2283:2283'`, which binds **every
  network address**. On hotel Wi-Fi that serves the photo library to the
  room. The fix is `'127.0.0.1:2283:2283'`. This sprint warns; it never
  edits the operator's compose file.
- Releases: `GET https://api.github.com/repos/immich-app/immich/releases/latest`
  answers JSON with `"tag_name"` (for example `"v3.1.0"`).

## What to build

### 1. Config

In `internal/config`, a new section. Values go in `config.local.json`
(never committed); defaults below.

```go
Immich struct {
    // Dir is the folder holding Immich's docker-compose.yml and .env.
    // Empty means Immich is not set up, and every Immich sensor is silent.
    Dir string `json:"dir"`
    // URL is where the server answers. Loopback only.
    URL string `json:"url"`
    // CheckReleases allows ONE request a day to api.github.com for the
    // latest release tag. Go makes it; the model never sees the network.
    CheckReleases bool `json:"check_releases"`
} `json:"immich"`
```

Defaults: `Dir ""`, `URL "http://127.0.0.1:2283"`, `CheckReleases true`.
Validation (in the existing `Validate`): if `Dir` is set it must be
absolute; `URL` must start with `http://127.0.0.1:` or `http://localhost:`.

### 2. Sensor `immich` (Tier1)

In `internal/sensor/immich.go`. When `Dir` is empty, the sensor is not
registered at all (like `lab_drift` without `lab_dir`).

Read:

1. `docker ps -a --filter label=com.docker.compose.project=immich --format {{json .}}`
   through the existing `runLiteral` helper in `sensor/docker.go` (every
   argument a literal). If `daemonDown(err)` (S26) is true, return a
   successful reading with `DockerDown: true` and nothing else.
2. For each container: name, state (`running`, `exited`, ...), health
   (`healthy`, `unhealthy`, or empty, parsed from Status as `docker.go`
   does), and whether its `Ports` field contains `0.0.0.0:` or `[::]:`
   (published on every address).
3. `GET {URL}/api/server/ping`, 5 s timeout. Answering means status 200
   and a JSON body with `"res":"pong"`.
4. If answering, `GET {URL}/api/server/version`, 5 s timeout; record
   `"vN.N.N"`. A 401 or anything else: version `""`.

Payload (JSON tags in snake_case like the other sensors):

```go
type ImmichPayload struct {
    DockerDown bool              `json:"docker_down,omitempty"`
    Containers []ImmichContainer `json:"containers"`
    Answering  bool              `json:"answering"`
    Version    string            `json:"version,omitempty"`   // "v3.0.2"
    Latest     string            `json:"latest,omitempty"`    // from immich_release, filled by rules context
}
type ImmichContainer struct {
    Name    string `json:"name"`
    State   string `json:"state"`
    Health  string `json:"health,omitempty"`
    Exposed bool   `json:"exposed,omitempty"`
}
```

Severity and `Interesting` come from the rules (below), so the sensor sets
`info` and `Interesting: false`. Add a `revive.go` case for the payload, as
every sensor has.

### 3. Sensor `immich_release` (Tier1)

In `internal/sensor/immich.go`. Registered only when `Dir` is set **and**
`CheckReleases` is true.

- At most one network request per 24 hours. Keep the last answer in
  `$GHOST_STATE/run/immich_release.json` as `{"checked_at": RFC3339,
  "tag": "v3.1.0"}`; inside 24 hours, read the file instead of the network.
- Request: `GET` the releases URL above, header `User-Agent: ghost`, header
  `Accept: application/vnd.github+json`, 10 s timeout. **No other headers,
  no token, nothing about this machine or its user** in the request.
- Payload: `ImmichReleasePayload{Latest string, CheckedAt string}`.
- A failed request is a **successful reading with `Latest ""`**, not a
  failure: the internet being away is not the ghost's problem to report.

### 4. Rules

The table records the original sprint. The current [Compose design](../../DESIGN.md#managed-compose-inventory)
retires the down and partial count rules. A running service can still fail
its local ping or report an unhealthy container.

In `internal/expert/rules.go`, speaking for sensor `immich`, in this order
(the first that fires wins, as for every sensor). Each says exactly the
text given. `{...}` are filled from the payload. Severity as given.
`Because` lines name the facts, prefixed with the sensor, like the other
rules.

| ID | Fires when | Severity | Says (verbatim) | Response |
|---|---|---|---|---|
| `immich.docker_down` | `DockerDown` | — (Quiet) | (nothing; `docker.stopped` already says it) | |
| `immich.down` | no container is `running` | warning | `Immich isn't running: none of its containers are up` | `restart_immich` |
| `immich.partial` | some of `immich_server`, `immich_redis`, `immich_postgres` are not `running` | warning | `Immich is partly down: {names, comma-separated} not running` | `restart_immich` |
| `immich.unhealthy` | a container's health is `unhealthy` | warning | `Immich's {name} reports itself unhealthy` | `restart_immich` |
| `immich.not_answering` | all three running, `!Answering` | warning | `Immich's containers are up but its server isn't answering at {URL}` | `restart_immich` |
| `immich.exposed` | any container `Exposed` | warning | `Immich can be reached from other machines on this network: port 2283 is published on every address. To keep it on this laptop, change its ports line to '127.0.0.1:2283:2283'` | `describe_only` |
| `immich.outdated` | `Version` and the `immich_release` reading's `Latest` both set, and different | info | `Immich {Latest} is out; this laptop runs {Version}` | `describe_only` |

Nothing fires when Immich is up, healthy, answering, loopback-only and
current: say nothing on a good day. `immich_machine_learning` is ignored
entirely (it is off by decision). Add a `brief()` case in
`expert/context.go`:
`"{n} of 3 up, answering"` / `"{n} of 3 up, not answering"` /
`"docker not running"`.

A rule for `immich_release` itself: Quiet always (it is only read by
`immich.outdated`).

### 5. Restart on approval

Like S26's `start_docker` (read `internal/ghost/docker.go` first, and copy
its shape):

- Allowlist entry in `internal/runbook/actions.go`:

```go
"restart_immich": {
    Summary:     "bring Immich's containers back up (docker compose up -d in its folder)",
    Reversible:  true,
    Elevated:    false,
    Implemented: true,
    Note: "Proposed when Immich is down, partly down, unhealthy or not answering; " +
        "run by Go on the next wake-up after approval. Literal arguments; the " +
        "folder comes from config and is checked to be inside lab_dir and to " +
        "hold docker-compose.yml. Refused when memory commit is at 80% or more.",
},
```

- Proposal: one at a time, 48-hour expiry, a week's quiet after a
  rejection, exactly as `proposeStartDocker`. Rationale, verbatim:
  `Immich is down or unwell. Approved, Go runs "docker compose up -d" in its folder on the next wake-up, unless memory commit is then at 80% or more. Rejected, the ghost does not ask again for a week.`
- When a proposal is filed, the finding's text gains, verbatim:
  `. I've asked to bring Immich back up: once you approve it on the admin site, the next wake-up does it`
- Executor (`internal/ghost/immich.go`), after the sensors, with this run's
  readings. Its done note is one of these, verbatim:
  - `not needed: Immich was already up`
  - `refused: Docker isn't running`
  - `refused: memory could not be read, so there is no knowing whether Immich fits`
  - `refused: memory commit is at {N}%, at or over 80%`
  - `refused: the Immich folder is not inside lab_dir`
  - `refused: no docker-compose.yml in the Immich folder`
  - `refused: expired {ExpiresAt}`
  - `refused: {error}`
  - `started: docker compose up -d`
- The command: `exec.Command("docker", "compose", "up", "-d")` with
  `cmd.Dir` set to the checked folder, a 120 s timeout, output captured
  (first 300 characters of stderr go into a `refused:` note on failure).
  Add the call to the allowlist in `src/boundary_test.go` with this
  justification, verbatim:
  `// JUSTIFICATION (S27): brings Immich's compose stack up, on the operator's approval only. Every argument is a literal; the working folder comes from config and is checked to be inside lab_dir and to hold docker-compose.yml.`
- A field on `Ghost`, `ComposeUp func(dir string) error`, nil meaning the
  real command, so tests never run docker.

## Tests (all required)

- `sensor`: parsing a recorded `docker ps` line set (write fixtures by hand,
  no real data): states, health, `Exposed` for `0.0.0.0:2283->2283/tcp`
  and `[::]:2283->2283/tcp`, not for `127.0.0.1:2283->2283/tcp`.
- `sensor`: ping and version against an `httptest` server: pong, wrong
  body, 500, timeout, 401 on version.
- `sensor`: `immich_release` makes no request within 24 h of the cached
  answer, one after; a failed request is a successful reading with
  `Latest ""`; the request carries only the two headers named.
- `expert`: one test per rule row, including "nothing fires on a good day"
  and "machine learning container absent is fine".
- `ghost`: `TestRestartImmichOnlyOnApproval` and `TestRestartImmichRefusals`,
  mirroring `TestStartDockerOnlyOnApproval` / `TestStartDockerRefusals` in
  `internal/ghost/docker_test.go`, plus: a folder outside `lab_dir` is
  refused, a folder without `docker-compose.yml` is refused, and a
  `..`-path that resolves outside `lab_dir` is refused.
- `config`: an `Immich.URL` that is not loopback fails validation.
- Mutation checks: the memory guard, the `lab_dir` containment check, the
  one-proposal-at-a-time rule, the 24-hour release cache.

## Done when

- `make check` passes; every test above exists and was seen to fail under
  its mutation.
- A canary run with `immich.dir` unset says nothing about Immich.
- The sprint's spec gains a "What was built" section, and `spec/PROGRAM.md`
  marks S27 built.

## Not in this sprint

Library size and growth (needs an API key, or a scan of the library, and
scans on this machine are budgeted: see S17). Backups. Machine learning.
Editing the operator's compose file. Updating Immich.

## What was built

Configuring an Immich folder enables container and loopback HTTP readings. Go checks the release at most daily, explains faults, and brings up the compose project on an approved wake-up after rechecking its location, state and memory. Synthetic containers, HTTP servers and a fake launcher exercise these paths. The unset-config canary is paired with the S28 scratch Downloads run.

The first cold-start canary found that image pulls outlasted the original
120-second limit. On Windows the Compose plugin kept pulling after the
Docker CLI exited, with its output pipe still open. The executor now gives
Compose the remaining wake-up budget, with 30 seconds reserved for recording
the outcome and a maximum of 25 minutes. A pending, unexpired approval
extends the default waking to 30 minutes. An explicit `--timeout` still
wins. The executor bounds the pipe wait as well.
A timeout after launch is recorded as an attempt for S42 to verify.
