# S26 — a runbook for Docker stopped

PI1. 2026-12-10, after S25.

Since S56, the production waking that detects a stopped engine can start Desktop directly. It records Go as the decision maker. A fresh memory reading below 80% commit is required, and a subsequent waking checks the engine. An already-running Desktop with an unreachable engine takes the separate S35 recovery path.

## Why

> "docker not running should have a runbook. Start docker desktop!"

Every run with Docker Desktop stopped reported two sensor failures
(`docker_state`, `docker_disk`) and the run as `[partial]`. Nothing was
broken: the sensors read the machine correctly, and the machine had Docker
stopped.

## What was built

- **Stopped is a fact, not a failure.** When the docker CLI cannot reach
  the engine (on Windows: the `docker_engine` pipe is missing), both
  sensors succeed with `DaemonDown`. "Not on PATH" and timeouts are still
  failures. The context brief says "docker not running".
- **Rules.** `docker.stopped` (docker_state): info, "Docker isn't running,
  so its containers and disk use are unknown", response `start_docker`.
  `docker.disk_unknown` (docker_disk): quiet, said with the first.
- **The allowlist gains `start_docker`** (reversible: quit it from the
  tray; unelevated; implemented).
- **One proposal at a time.** The rule's finding files a proposal unless
  one is open, approved and not yet done, or was rejected in the last week
  (a rejection is taken as "stopped on purpose"). It expires in 48 hours:
  starting Docker is a now-ish act. The letter says a proposal was filed
  only once it is stored.
- **The executor** runs on the next wake-up, after the sensors, with this
  run's readings: not needed if Docker is already up; refused if memory
  could not be read, or if commit is at or over 80%; otherwise starts
  `C:\Program Files\Docker\Docker\Docker Desktop.exe`, no arguments, and
  lets it go. The outcome goes in the proposal's done note. One literal
  path, approved with a justification in `boundary_test.go`.

## Why approval and not automatic

Docker Desktop with WSL takes gigabytes on this laptop, whose commit limit
has been exhausted once (2026-12-09), and Docker is often stopped on
purpose. Starting it uninvited would be the ghost deciding how the
operator's memory is spent. Approval is one click on the admin site.

## Tests

`TestDaemonDownIsRecognised` (the real Windows error text; real failures
are not mistaken for it), `TestDockerStoppedNamesTheRemedy`,
`TestStartDockerOnlyOnApproval` (one proposal at a time, started once,
a week's quiet after a rejection), `TestStartDockerRefusals` (memory
tight, memory unknown, already up, expired). Mutations of the memory guard
and of the one-at-a-time rule each fail a test.

## Seen on the canary

Docker stopped: the run was `[ok]` with no sensor failures, one proposal
was filed, and the letter said so. The reflection (Granite, accepted)
mentioned it in its own words. Not yet seen: an approved start, which needs
the operator.
