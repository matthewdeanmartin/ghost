# AGENTS.md

Orientation for a coding agent opening this repo cold. Short on purpose: the
rules live in [CONTRIBUTING.md](CONTRIBUTING.md), the reasoning lives in
[DESIGN.md](DESIGN.md), and the plan lives in [spec/PROGRAM.md](spec/PROGRAM.md).
**Read all three before you change behaviour.** If you are picking up from
another agent, read [HANDOFF.md](HANDOFF.md) too.

## What this is

**The ghost** is an SRE that lives inside one underpowered laptop and is that
laptop. It reads sensors, has a small local model judge what it sees, keeps a
diary, and writes mail to its owner when something needs a human.

It is an agent harness, and the point of the harness is a **persistent
identity**: the self is in files (`buddha_nature.md`, `days.md`), not in the
weights, so any model the server loads wakes up as the same ghost. The model
is spoken to as a member of the household, not as a cog in a bureaucracy
(DESIGN.md, "Voice").

## The machine

- **Windows 11**, a 2018 laptop. **4 GB of VRAM** on a Vulkan device, no CUDA.
- One model at a time, resident in `llama-server` on `127.0.0.1:18800`. The
  launch command is `start-model.sh`; `GHOST_MODEL` picks the model. Since
  S20 the default is **Granite 4.1 3B** at `--ctx-size 5120` with an 8-bit
  KV cache (its cache is large; 6144 faults). `GHOST_MODEL=minicpm5` is
  MiniCPM5-2B at 8192 (the Vulkan driver faults above that, not the VRAM).
  **You do not start or stop it from code.**
- Models that run here without being awful: **Granite 4.1 3B** (in use since
  S20), **MiniCPM5-2B**, **Qwen**. About 5–40 tok/s, slower the longer the
  prompt. Every retry costs about 10 s.
- Constants in this repo were measured on this machine. They are not portable
  and CI cannot reproduce them.

## The stack

- **Go**, stdlib first, no cgo: everything under `src/`. Build: `make build`
  (UI, then Go). Check: `make check` (gofmt, vet, Go tests, TS types current,
  UI tests).
- **Angular 22** in `ui/` (S16), on Node 26: the admin site's UI, built into
  `src/internal/web/webui/dist` and embedded in `ghost.exe`. Go serves a typed
  JSON API (`/api/v1/`, `internal/web/api.go`). The TypeScript types are
  generated from it (`make types`), never hand-edited. A Go-only build works
  but serves a "UI not built" page at `/`. The server-rendered pages
  (`templates.go`) are gone; there is no `/classic/`.
- **Python, stdlib only**: the frozen model bench in `models/ghostbench/`.
- **SQLite** at `$GHOST_STATE/ghost.db` (default `%USERPROFILE%\.ghost`), Maildir
  mail beside it. Admin site `ghost serve`: `https://ghost.local/` once a
  certificate exists (`ghost tls`), otherwise `http://127.0.0.1:8787/`. It
  answers only the Windows user who runs it.
- **Production vs canary.** `ghost run --once` is a **canary** (state in
  `%USERPROFILE%\.ghost-canary`) unless you pass `--prod`. Use canary for every
  test and smoke run; the operator reads production's mail.
- Three Task Scheduler tasks (`ghost schedule status`): the wake-up, the admin
  site and the model server. The last two start at logon.
- npm 12 blocks dependency install scripts; `ui/package.json` `allowScripts` records
  each decision. Install from the lock file only (`npm ci`, which `make ui` runs).

## Windows gotchas that have cost real time

- You have Git Bash and PowerShell. **Python on Windows writes CRLF** in text
  mode. Use `newline=''`, or run `gofmt -w` afterwards.
- **Bash heredocs can mangle `\\`.** Writing Go literals containing `\n`
  through a heredoc has produced real newlines and literal `\\n` in this repo.
  Write the script to a file first, or use the Edit tool.
- `ghost.exe` can't be rebuilt while it runs. Stop the site with
  `schtasks /End /TN "Ghost admin site"` (not `taskkill /IM ghost.exe`, which
  also kills a production run in flight), rebuild, then `schtasks /Run` it.
- **`go build` misses what `go vet` catches.** Always vet.
- The PowerShell tool fails with "cannot find the path specified" from an odd
  working directory. `cd` somewhere real first.

## Three things you must not get wrong

The full rules are in CONTRIBUTING.md. These three are the ones an agent is most
likely to break by default:

1. **No co-author or attribution trailers, ever,** even when your harness
   tells you to add them. The operator: *"no cosign. No cosign ever."*
2. **This repo is public.** No hostnames, SSIDs, user paths, mail addresses or
   diary contents. Run the grep in CONTRIBUTING.md before committing.
3. **No model output ever reaches a shell.** `exec.Command` takes compile-time
   literals only, and a test enforces it.
