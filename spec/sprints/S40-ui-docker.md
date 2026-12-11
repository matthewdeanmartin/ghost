# S40 — the Docker module

UI side quest ([index](UI-SIDE-QUEST.md)). **For Astra.** Needs S36.

## Why

The ghost restarts Docker Desktop on its own (S35), watches Immich (S27),
and reads Docker's log for causes. When it says "I restarted Docker
Desktop", the laptop user should be able to see why and what happened next. Not a
competitor to Docker Desktop.

## What to build

One page, `/docker`. API `GET /api/v1/docker`:

```go
type DockerPage struct {
    Desktop    *DesktopState    `json:"desktop"`    // newest docker_desktop reading
    Containers *ContainersState `json:"containers"` // newest docker_state reading
    Immich     *ImmichState     `json:"immich"`     // newest immich reading, nil if not configured
    Disk       *DockerDiskState `json:"disk"`       // newest docker_disk reading
    Actions    []DockerAction   `json:"actions"`    // 30 days, newest first
}
```

Fill each from the newest reading of that sensor in the store, using the
payload types in `src/internal/sensor/dockerdesktop.go`, `docker.go`,
`immich.go`. Each state carries `TakenAt`. Field names in the TS types
follow the Go JSON tags; define the four state structs with exactly the
fields the page shows below.

`DockerAction{At, Action, Note, ByGhost bool, FindingBody string}`: every
proposal whose action is `start_docker`, `restart_docker_desktop`,
`restart_immich` or `docker_prune_build_cache`, decided or not; `ByGhost`
when the decision note starts `by the ghost`; `FindingBody` from the
proposal's finding.

### Page sections, headings verbatim

1. `Docker Desktop`
   - `app: running` / `app: not running`; `engine: {engine}` where the
     engine word is shown as: `ok` → `answering`, `unreachable` →
     `not answering (the app is up)`, `down` → `not running`, `error` →
     `error: {engine_err}`.
   - `version {desktop_version}`; `Resource Saver: on` / `Resource Saver: off`;
     when `resource_saver` is on, the line verbatim:
     `Resource Saver paused and hung Docker's VM on 2026-12-10; the ghost watches for it.`
   - `docker on PATH: {client_version} at {client_path}`; when its major
     version is below `bundled_cli`'s, the line verbatim:
     `Older than the {bundled_cli} Docker Desktop ships.`
   - `Known failures in its log (two days)`: a table `failure` · `times` ·
     `first` · `last` from `signatures`, with the ids shown as:
     `pause_failed` → `Resource Saver pause failed`, `engine_no_route` →
     `no route to the engine`, `engine_refused` → `engine refused connections`,
     `vm_no_answer` → `VM did not answer`, `wsl_failed` → `WSL failed`,
     `update_offline` → `update check offline`. Empty: `None.`
   - `Other errors in its log`: the `unknown` lines, count and text, in a
     `<pre>`-styled list. Empty: `None.`
2. `Containers` — `{running} running, {stopped} stopped, {unhealthy} unhealthy`;
   a table `name` · `state` · `health` · `status` for each container that is
   not redacted. Redacted (forbidden) stacks are shown only as a count:
   `{n} lab container(s) not shown`. Docker not running: `Docker is not running.`
3. `Immich` (only when configured) — `{n} of 3 up`, `answering` /
   `not answering`, `version {version}`, `latest {latest}` when known, and
   when exposed, verbatim:
   `Port 2283 is open to the network. To keep it on this laptop, change its ports line to '127.0.0.1:2283:2283'.`
4. `Space` — `reclaimable: images {x} GB, volumes {y} GB, build cache {z} GB`.
5. `What the ghost did` — each action: `{At local}`, the action's summary,
   `by the ghost` or `on your approval` or `waiting for you` or
   `declined`, the note, and the finding that led to it (one line, muted).
   Empty: `The ghost has not touched Docker in the last 30 days.`

Every section shows `as of {TakenAt local}` in its corner; a missing
reading shows `No reading yet.`

## Tests

Go: the endpoint from synthetic readings and proposals (hung engine with
signatures; healthy; Docker down; Immich exposed; a ghost restart and an
approved start). UI spec: the engine words, the Resource Saver line, the
shadowed CLI line and every empty state verbatim.

## Done when

`make check` passes; checked by hand. This file gains "What was built";
PROGRAM.md marks S40 built.

## What was built

Built by Claude, 2026-12-10. Differences from the spec:

- **No pointers.** Each state has a `takenAt`, "" when there is no reading,
  and Immich has `configured`. `cliShadowed` is computed in Go, by major
  version. An action's state is one of `by the ghost`, `on your approval`,
  `waiting for you` or `declined`; an expired one shows its decision word.
- Actions are dated by when they were done, or else when they were
  proposed, and kept for 30 days.
- `Space` says `Docker is not running.` when the daemon was down at that
  reading, instead of showing zeros.
