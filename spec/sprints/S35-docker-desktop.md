# S35 — Docker Desktop, taught from a real incident

PI2. 2026-12-10. Claude, with the operator. Retro and build in one sprint,
done while the incident was fresh.

## The incident

The operator opened Docker Desktop and found a (!) icon. The ghost had been
reporting "Docker isn't running" all day and had proposed starting it.

What a person had to do to find the cause, in order:

1. `docker version` answered **500 Internal Server Error** from the engine's
   pipe. Not "cannot connect": the app was up and its engine was not.
2. `wsl -l -v`: the `docker-desktop` distro was **Running**. The VM existed.
3. `com.docker.backend.exe.log`: hundreds of
   `Proxy error handling ... connect tcp 192.168.65.7:2375: no route to host`.
   Noise, but it dated the trouble.
4. The first failure, hours earlier, at 02:25:
   `pausing VM: request failed and retry attempts exhausted`. **Resource
   Saver had paused the VM and it never woke.**
5. Fix: quit Docker Desktop's processes, `wsl --terminate docker-desktop`
   (that distro only), start Docker Desktop, check `docker version`.

Found along the way:

- **The log rotates on every start.** By the time anyone looked the
  evidence was in `com.docker.backend.exe.log.20261210-081349.913`.
- **It happened twice.** The pause failed again at 13:09, after the
  restart, before the operator upgraded 4.30.0 to 4.99.0. Resource Saver
  was, and is, still on.
- **An old `docker.exe` (20.10.10, from `E:\docker`) comes first on PATH**,
  ahead of the 29.9.3 Docker Desktop ships. It works by API negotiation,
  but every `docker` the ghost runs is that one.
- **S26 misread it.** Its "daemon down" test matched `docker_engine`, which
  is in the 500's URL too, so a hung engine was "stopped" and the ghost
  proposed starting an app that was already running.

## The method (the operator's)

> conventional code ... expert system for stuff that is just if/then/else
> ... prompt for worker bee (when the last 2 can't do it) ... feeds into
> diary.

Every step above was given to the cheapest rung that can hold it (DESIGN.md,
"The ladder"):

| Step | Rung | Where |
|---|---|---|
| 500 vs no pipe; app process running; installed version; CLI on PATH vs bundled; Resource Saver setting; known log lines by regex, counted, first and last; current **and newest rotated** log, 512 KB each | **Plain code** | `sensor/dockerdesktop.go` (`docker_desktop`) |
| app up + engine gone + pause failed → Resource Saver hung the VM, restart, turn it off | **Rule** `docker_desktop.paused_hung` | `expert/rules.go` |
| app up + engine gone + VM unanswered / no route → restart usually fixes it | **Rule** `docker_desktop.vm_silent` | |
| engine fine now, but pause failed in 2 days and Resource Saver still on | **Rule** `docker_desktop.saver_risk` (info) | |
| CLI on PATH older than the one shipped | **Rule** `docker_desktop.cli_shadowed` (info) | |
| app up + "stopped" | **Rule** `docker.stopped` now stays quiet | |
| engine gone, **no known line explains it** | **Worker bee**: shown the distinct unrecognised error lines, normalised, counted, fenced, numbered; asked which explains it; may choose `restart_docker_desktop` from the runbook | `ghost/judge.go`, `runbook.json` |
| quit, terminate its VM, start | **Runbook action** `restart_docker_desktop`, on approval; refuses when the engine has come back or the app is not running | `ghost/dockerdesktop.go` |
| any of the above | **Diary**: every finding reaches the reflection marked `(rule …)` or `(perception)` (S21) | |

A worker bee's chosen remedy now files the same proposal a rule's does
(`proposeFor`, shared by both paths).

## Tests

Sensor: the 500 is "unreachable", the missing pipe "down"; the cause is
found only because the rotated log is read (mutation: skip it, the test
fails); a two-day-old failure does not count; unknown lines dedupe after
ids and numbers are removed; not installed says nothing. Rules: each of the
five, `docker.stopped` quiet while the app runs (mutation: drop the guard,
the test fails), unknown cause left to the model. Action: only on approval,
once, refusals. Worker bee: the prompt numbers and fences the lines and
offers the restart.

## What a useful Docker maintenance person still needs

The ghost can now tell the app from the engine, recognise one failure
mode, name its cause, and fix it with approval. What it lacks:

1. **Closing the loop.** After an approved action, the next wake-up should
   say whether it worked ("yesterday's restart worked: the engine
   answers"), not merely stop mentioning the problem. Applies to every
   runbook action.
2. **Promotion.** Worker-bee diagnoses should be listed on the admin site
   with their log lines, so a person can turn a recurring one into a rule
   with a sentence and a regex. That is how the ladder grows from use
   rather than from incidents a person happens to debug.
3. **Per-container health beyond Immich.** Restart counts, exit codes, the
   last lines of an unhealthy container's own log (bounded, fenced).
   `docker_state` counts; it does not diagnose.
4. **The VM's cost.** `vmmem` / WSL memory against commit, since memory is
   this laptop's scarcest thing (2026-12-09).
5. **Image and engine freshness.** S27 checks Immich's release; the same
   for every stack's images, and for Docker Desktop itself (the 4.30.0
   that hung was two years old).
6. **Settings as facts.** Resource Saver was the first; WSL integration,
   memory limit and disk image size are the next a person would check.
7. **Policy change events** (backlog): when a rule changes, the ghost
   should learn it, so the diary stops repeating yesterday's rule.

## Changed after: the restart is the ghost's call (2026-12-10)

> "Restarting docker desktop can be done by ghost. Heck a script that runs
> at 3pm could do it, so if we remove the script and let ghost decide a
> docker reboot is needed, then we get fewer reboots and at worst, the bot
> always reboots."

`restart_docker_desktop` is autonomous: the wake-up that finds the app up
and its engine gone restarts it, at most every 12 hours
(`run/docker_desktop_restart.json`, written before the restart), and the
letter says so: "So I restarted Docker Desktop and its VM; the next wake-up
will say whether the engine came back". Each restart is a proposal approved
by the ghost and marked done, so the approvals page shows it. A failure is
said in the letter.
