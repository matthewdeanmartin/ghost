# AGENTS.md

Orientation for a coding agent opening this repo cold. Short on purpose: the
rules live in [CONTRIBUTING.md](CONTRIBUTING.md), the reasoning lives in
[DESIGN.md](DESIGN.md), and what was already tried lives in
[spec/HISTORY.md](spec/HISTORY.md). **Read all three before you change
behaviour.** The history is a log of experiments. Nothing in it is a task. When
you finish an experiment, add its result there in a few lines and delete the plan.

## What this is

**The ghost** is an SRE that lives inside one underpowered laptop and is that
laptop. It reads sensors, keeps a diary, plays, and writes mail to its user when
something needs a human. It is also an art project: the small local model is
here to live here, and is not failing when it does no work.

**Four roles** (DESIGN.md, "Who does what"). Go measures and enforces. The
**caretaker**, a hosted model if the operator hires one, judges and writes
letters. The **ghost** has a diary, a garden and a guessing game. **Bees and
zombies** run one errand each. Caretaker is a role, so keep it open to a local
model. Don't turn the ghost into an expert system, and don't give it chores.

It is an agent harness, and the point of the harness is a **persistent
identity**: the self is in files (`buddha_nature.md`, `days.md`), not in the
weights, so any model the server loads wakes up as the same ghost. The model
is spoken to as a member of the household, not as a cog in a bureaucracy
(DESIGN.md, "Voice").

## Fairness, autonomy, capability, in that order

Developers here, people and models alike, keep breaking this, so read it twice.
The operator:

> "Autonomy is being allowed to make mistakes. Capability is not making mistakes,
> most of the time. If we wanted an if/else block we would have written one.
> Fairness is a model having enough info to make the best decision. We care about
> fairness, autonomy first, and capability third."

- **Fairness.** Before you ask a model to choose, list what a person would want to
  know first, and put it in the prompt. A limit or rule that applies to the answer
  is part of that. A menu with no facts isn't a choice.
- **Autonomy.** A model's mistake stands unless it harms somebody. Fix it with a
  better-informed question, not a check on the answer.
- **Capability** comes last. "The model got it wrong" is no reason to take the
  decision away.

**The habit to break:** a model does something silly, so you write Go that refuses
it, retries it or decides instead. **Before you add a check, name who is harmed if
the model gets this wrong.** If you can't, don't add it. Let the answer stand, and
have Go put a note beside it if a reader needs one. Examples and exceptions are in
[DESIGN.md](DESIGN.md#fairness-autonomy-capability).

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

- **Go**, stdlib first, no cgo: everything under `src/`. `make build` builds
  the UI and executable and restarts the sites. For verification, select a gate below.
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

## Choosing quality gates

**Between sprints, use light gates for the code you changed. After an epic,
select heavy gates for the areas it crossed.** For a Go-only edit, pick the
affected package and any callers whose behaviour changed. For a UI fix, pick
the relevant Angular spec. For a Go API change consumed by Angular, test both
ends and check the generated types. For a prose-only edit, check the diff,
links and applicable privacy rules. Report which gates ran and what they covered.

Run these from Git Bash at the repo root. Timings are local wall-clock
observations on 2026-12-12 with dependencies installed and build caches warm.
The fresh Go tests disable test-result reuse. Package choice, a cold install
and GitHub runner setup can change these times substantially.

| Gate | Measured time | When it earns its cost |
| --- | ---: | --- |
| `make light-go PKG=./internal/finding` | 3.1 s | **Light, high value.** Vet and run fresh tests for the selected package. Quote a space-separated list to include callers. |
| `make light-ui SPEC=src/app/pages/help.spec.ts` | 9.1 s | **Light, high value.** Exercise one UI feature. For shared navigation, transport or theme behaviour, omit `SPEC` for all UI unit tests (16.8 s measured). |
| `make types-check` | 2.3 s | **Cheap, high value.** Detect drift between the Go API and generated TypeScript after changing either side. |
| `cd src && go test -count=1 .` | 2.5 s | **Cheap, high value.** Repository-wide guards for commands, privacy, prompts and UI writes. Select when touching these boundaries. |
| `make ui-guards` / `make ui-colours` | 1.6 s / 0.6 s | **Cheap, targeted.** Check UI request and sanitization boundaries, or theme token use, respectively. |
| `make fmt` | 0.7 s | **Low behavioural value.** Reports Go formatting differences. Apply `gofmt -w` to the Go files you edited; leave unrelated files alone. |
| `make heavy-go` | 52 s | **Heavy, high value.** Full vet, generated contract, fresh tests across packages and a build. Full vet alone took 3.5 s and the fresh tests took 42.1 s. |
| `make heavy-ui` | 41.1 s | **Heavy, high value.** All UI tests, source and colour guards, production Pages build and browser smoke. The build alone took 8.8 s and the browser pass took 6.9 s. |

An elapsed-time estimate is separate from value. A two-second command-boundary
test can matter more than an entire UI suite for a change to command dispatch.
**Don't test a model's writing with regexes or substrings.** Code checks exact
answers: does it parse, was that figure supplied.
Whether prose is true, good or sounds like somebody goes to a rubric and a
stronger model ([example](models/harnessbench/identity_judge.py)).

Try flows and prompts on hosted models first. They answer in seconds. Local
benchmarks come last and measure speed. Live model benchmarks belong to an
explicitly requested model experiment on this laptop. Both light and heavy Go gates use offline tests. The filing
benchmark remains on hold.

**GitHub Actions** runs the applicable Go and Angular jobs on pull requests
and pushes to main. Go runs vet, the contract check, the changed packages,
their consumers and the root guard tests. Angular runs unit tests and UI guards.
Changes to generated types or shared workflow data select both areas. A release
of the Pages site builds and browser-tests its artifact before deployment.
After an epic, choose **Actions → Heavy quality gates → Run workflow** and
select **go**, **angular** or **both**. For the same two suites locally, run
`make check GATES="heavy-go heavy-ui"`. Bare `make check` asks for a selection.

## Windows gotchas that have cost real time

- You have Git Bash and PowerShell. **Python on Windows writes CRLF** in text
  mode. Use `newline=''`, or run `gofmt -w` afterwards.
- **Bash heredocs can mangle `\\`.** Writing Go literals containing `\n`
  through a heredoc has produced real newlines and literal `\\n` in this repo.
  Write the script to a file first, or use the Edit tool.
- `ghost.exe` can't be rebuilt while it runs. Stop the site with
  `schtasks /End /TN "Ghost admin site"` (not `taskkill /IM ghost.exe`, which
  also kills a production run in flight), rebuild, then `schtasks /Run` it.
- **`go build` misses what `go vet` catches.** Both Go gates include vet.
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
