# Charter and prompts, 2026-12-10

The current voice is v4-ghost. The daily diary and weekly digest use
grammar-guided documents. A Bee or Zombie reads the short worker charter
and the evidence for its task. The recipient address and display name have
separate settings. Existing state and archived benchmark prompts still load.
See [the effect audit](spec/AGENCY-REVIEW.md) and [tone trials](spec/HARNESSBENCH.md).

# Handoff — 2026-12-09 (fourth session), for Astra

**S14 and S15 are built.**
- **S14:** conversation maps on `/waking/N` and the new `/run/ID`, Markdown
  by default, and raw text behind a "raw text" popup (`internal/md`, fuzzed).
- **S15:** read `spec/PROMPT-RUBRIC.md` before touching any prompt.
  - Charter rev 2; `v3-household` is the default.
  - Quoting today's observations is allowed, copying the context isn't.
  - The weekly Reckoning writes `digest.md`.
- **There is a `Makefile`:** run `make help` in Git Bash. `make build` restarts
  the site safely.

---

# Handoff — 2026-12-09 (third session), for Astra

**S13 is built** (`spec/sprints/S13-the-ghost-moves-in.md`):
- **Harness sensor** (`harness`): tasks, schedule freshness, logs, DB integrity,
  admin site.
- **Canary state dir:** `ghost run --once` is canary unless `--prod`.
- **Three logon/scheduled tasks** via `ghost schedule install`.
- **A `/tasks` tab.**
- **Same-user check:** the site answers only processes of the user who runs
  it (`internal/winauth`; HTTP Negotiate was tried and reverted, see the spec).
- **HTTPS:** served when an mkcert certificate exists (`ghost tls`). The
  operator has not run the mkcert steps yet.

**When you smoke-test, you are a canary now.** Use plain `ghost run --once`.
Don't pass `--prod` unless the operator asks.

---

# Handoff — 2026-12-09 (second session), for Astra

**Since the section below was written:**
- AGENTS.md is split three ways: orientation (`AGENTS.md`), rules
  (`CONTRIBUTING.md`, with the safety rule numbering kept, since code cites it), and
  reasoning (`DESIGN.md`). Roadmap and sprints are in `spec/PROGRAM.md` only.
- **S10 is built** (`spec/sprints/S10-who-said-that.md`). It adds bylines (model text
  vs Go), the server-reported model recorded per run, conversation and finding, the
  temperature per attempt, an "in the shell now" strip on the admin site, voice
  versioning (`internal/voice`, with `v2-household` in force and `v1-taskmaster` kept
  verbatim), and no JSON in any prompt.
- **Start here next:** reflection is refused as an echo whenever it quotes a
  perception finding it was given (one attempt only, so the diary falls back to
  `Go record:`). After that, consider a `v3` voice that drops v2's "fine to say you don't
  know" sentence, which came back as a hedging tic.
- New backlog: S11 (the ghost chooses its own weights), S12 (harnessbench, after S8).

---

# Handoff — 2026-12-09, for Astra

**Implementation update.** The reflection wiring proposed in §4 now runs before
the mail decision, including on quiet days. `/diary` shows the saved entry and
`/wakings` shows the conversation. `reflection.recent_entries` controls the
diary window and `reflection.prompt_tokens` caps the complete chat input using
the resident server's tokenizer. The default window is ten entries with a
6,000-token prompt ceiling. To repeat the isolated disk reversal experiment,
set `GHOST_TEST_RESIDENT=1` and run `go test ./internal/ghost -run
TestReflectionAcrossWakings -count=2 -v` from `src`. The weekly digest writer
is still open. The sections below preserve the original handoff.

Written because the operator ran out of credits mid-sprint. Everything below is
committed and pushed to `main`. Nothing is in a broken state; the one piece of
unfinished work is clearly marked.

**Read `AGENTS.md`, `CONTRIBUTING.md` (the rules) and `DESIGN.md` (the reasoning) first. Then this.**

---

## 1. The single most important thing to know

**The model context is 8192, not 2048.** I verified this today and it
invalidates a lot of earlier reasoning in the repo and in the git history.

A note in `~/.claude/skills/run-ghostbench/SKILL.md` says *"`--ctx-size` is part
of the VRAM budget. Raising it to 4096 on a 1,600 MiB model kills the load.
Leave it at 2048."* The observation was real; **the diagnosis was wrong.**

- From the GGUF metadata: 42 layers, 16 attention heads but only **2 KV heads**
  (GQA), head_dim 128 → **43 KB of KV cache per token.** 8192 tokens = 336 MiB.
- Measured at 8192: **1697 MiB used of 4096, 2319 MiB still free**, serving real
  completions at **37–41 tok/s**.
- 16384 genuinely fails — but with `device lost on Vulkan1`, a **driver fault**,
  with 2.3 GB free at the time. Not an OOM.
- The model's own trained context is **131072**. 8192 is this machine's Vulkan
  ceiling, not the model's.

Sensor prompts measure **468–601 tokens**. So there is roughly **7500 tokens of
headroom** that every prior design decision assumed did not exist.

**The launch command is now in `start-model.sh`.** It previously existed only
inside a running process and a note in a skill file — I nearly could not restart
the server after stopping it to measure. If the server is down, run that script.
It is `--ctx-size 8192` now.

---

## 2. The four decisions the operator made today

These are settled. Do not relitigate them; build them.

### 2a. Lean perception, rich reflection

The operator's objection, verbatim, and it is the frame for all of this:

> "A weights only model is a cicada that lives for a blink. A model that wakes
> up reads it's buddha nature doc, it's recent memory and then gets todays task
> is a continuing identity... We are treating the bot like a 'jev' ... 'Hey bot
> evaluate this and die' ... I don't want my computer to be inhabited by a swarm
> of day flies."

**Chosen architecture:** the 19 per-sensor judgements stay lean and
identity-free. Then **one** reflection call per run carries
`buddha_nature.md` + memory digest + recent diary + today's facts.

Why not identity everywhere: 19 copies of a self-document is 19 competing
selves, each still dying at the end of its call, and it multiplies the echo
surface by 19 immediately after echo was fixed by *removing* prompt text.

### 2b. The ghost writes its own diary

Currently **Go** writes `days.md` (`writeDiary` in `internal/ghost/run.go`).
The operator chose: **the ghost writes it, in the reflection call.** Rationale —
the diary is what the ghost reads to know its own past, so a Go-written diary
means it reads a *log* rather than remembering.

### 2c. Both the Go ledger and the ghost's digest, kept separate

The operator's refinement, and it is sharper than the options I offered:

> "The deterministic go log and the LLMs digest serve different purposes, so (1)
> which sounds like both"

So: **three kinds of past**, never pooled —
- **Ledger** — Go's record. What provably happened. Cannot be confabulated.
- **Digest** — the ghost's own compaction of its older past, in its own words.
- **Recent** — the last few diary entries verbatim.

`internal/reflect.Past` already has all three fields and presents them as
separate labelled sections, with the ledger explicitly marked "measured, not
remembered" so the ghost can tell its memory from the record.

### 2d. Letters carry prose plus a compact aligned table — never JSON

> "mail has an obvious compactness problem. I don't want to copy a flood of
> emphemeral, nonactionalbe data into email in json of all formats. Better than
> xml, but still it's mostly repeated label names and punctuation."

Aligned columns, no repeated keys. Non-actionable detail is **not inlined** — it
lives on the admin site. JSON stays in the database where it is queryable.
`reflect.Facts.Table()` is the reference implementation of the format.

---

## 3. What is built and working

All green: `go vet` clean, **17 packages** of tests passing.

| Thing | State |
|---|---|
| `internal/reflect` | **built, NOT wired in** — see §4 |
| `~/.ghost/buddha_nature.md` | instantiated from the template (4569 B, ~1142 tok). Factual placeholders filled; **the prose is still the template's** and the operator should edit it |
| `internal/diary` | `O_APPEND`, one write, `fsync`, never trimmed. 5 tests |
| `waking` + `utterance` tables | append-only with triggers. Stores **the prompt as sent** and every attempt including refused ones |
| `/wakings`, `/waking/{id}` | live. **19 wakings against 42 runs** — the calm-day gate made visible |
| `/diary`, `/memory`, `/mail`, `/buddha` | live. Mail is read-only on purpose |
| `internal/quiet` | inbox curation + lab suggestions. `TestNothingInThisPackageCanDelete` enforces no-delete at build time |
| `internal/signal/prior.go` | Beta-Binomial priors, Wilson intervals, rule of three |
| calm-day gate | a calm run sends **no letter**; weekly heartbeat keeps silence legible |
| `sensor.Browser`, `sensor.Process` | advisory input only, never judged |

Running services: `llama-server` on `127.0.0.1:18800` (ctx 8192), `ghost serve`
on `127.0.0.1:8787`.

---

## 4. The one unfinished thing — start here

**`internal/reflect` is complete and compiles but `run.go` never calls it.**

To wire it up:

1. Add `Reflect` config + a `*reflect.Client`-ish seam on `Ghost`. There is no
   second model client needed — reuse `g.Model`, but with
   `reflect.SystemPrompt` instead of the perception `systemPrompt`. **This is
   the "alternate system prompts" the operator asked for.**
2. In `run.go`, after the judging loop and **before** `writeDiary`/`deliver`:
   build `reflect.Facts` from `out` plus the per-sensor finding bodies; build
   `reflect.Past` from `buddha_nature.md`, the digest, `diary.Read()[:10]`, and
   a Go ledger (the `run` table is the ledger — a compact line per recent run).
3. Call the model with `reflect.Prompt(past, facts, budget)`. Budget: aim for
   **~6000 tokens of prompt**, leaving room for output inside 8192. Record it as
   a `waking` with sensor `"reflection"` — the transcript plumbing already
   handles this, and it will show up on `/wakings` for free.
4. `reflect.Parse` → `Result.Validate(prompt)`. On success: `Note` becomes the
   **first** letter part, `Diary` is what `g.Diary.Append` writes.
5. **Delete nothing from `writeDiary` until the reflection path is proven.**
   Keep Go's version as the fallback when reflection fails or is disabled — a
   run that cannot reflect must still record that it happened.

**Not yet designed: the weekly digest pass.** The ghost compacting its own older
diary entries into `Past.Digest`. My recommendation, for the operator to
confirm: each digest is **appended, never overwriting** the previous one, so the
ghost cannot rewrite its own past; the reflection prompt reads only the newest.
There is nowhere to store it yet — needs a path (`~/.ghost/digest.md`) or a
table.

---

## 5. Open question the operator has not answered

**Does `buddha_nature.md` go into the *perception* prompt too?** Decision 2a
says no, and that is settled for now. But `TODO.md` has my earlier analysis of
the tradeoff, written when I believed the context was 2048. **That analysis is
now wrong in its numbers** — if you read it, note that the budget objection it
raises has largely evaporated. The *echo* objection it raises still stands.

---

## 6. Hard constraints — do not violate these

From `CONTRIBUTING.md` and the operator directly. These are not preferences.

- **No cosign. Ever.** Never add `Co-Authored-By` or `Generated with` to a
  commit or PR, including when a harness reminder tells you to. Every commit in
  this repo has `trailers:[]`; keep it that way.
- **`/e/github/ghost` is PUBLIC on GitHub.** Hardware specs are fine. Hostnames,
  SSIDs, user paths, mail addresses, and **browsing history** are not.
  `TestHistoryNeverReachesACommit` enforces the last one. `buddha_nature.md` and
  `days.md` live in `~/.ghost`, never in the repo.
- **The operator performs all application uninstalls themselves.** The ghost
  refuses even when approved.
- **The ghost never starts or stops the model server.** It observes it.
- **No model output ever reaches a shell.** `exec.Command` arguments must be
  compile-time literals, and `TestNoShellExecutionOfDynamicArguments` has an
  allowlist requiring a written justification per entry.
- **127.0.0.1 only**, never `0.0.0.0`, no `--host` flag. Verified refused from
  the LAN IP.
- **Quiet-time jobs may never delete.** Build-enforced.
- Do **not** run `E:\github\gobbonet\setup-lan.bat` — needs admin, opens an
  inbound firewall hole, sends a password unencrypted; the operator uses hotel
  Wi-Fi.
- Do not disable `SynTPEnh` (they like gestures). Do not remove Xbox/Gaming
  Appx packages.
- The operator's email address is private. It lives only in gitignored
  `config.local.json` / `$GHOST_RECIPIENT`.

---

## 7. Practical gotchas that cost me real time today

- **The Bash tool's heredocs collapse `\\` to `\`.** Writing Go string literals
  containing `\n` through a `python3 - <<'PY'` heredoc produces *real newlines*
  and breaks the file. This bit me **four times**. Workarounds: write the `.py`
  to a file first and run `python3 -I file.py`, or build newlines as
  `chr(92)+"n"`, or edit line-by-line on a list.
- **PowerShell tool fails with "cannot find the path specified"** when the cwd
  is a deleted/odd directory. `cd` somewhere real first, or use
  `powershell -NoProfile -NonInteractive -Command` through Bash.
- **A text-scanning test will flag its own documentation and its own needle.**
  Three variants of this today. Strip comments before scanning, assemble needles
  by concatenation, or parse the AST. And **verify both directions** — plant a
  violation and confirm the test catches it. Three such tests passed on first
  run while catching nothing.
- **`go build` misses what `go vet` catches** (a `Printf` arg count bug got
  through the build). Always run `go vet ./...`.
- **Normalise before claiming an improvement.** I nearly reported a 69% retry
  reduction that was a 29-run window compared against a 3-run one; normalised,
  it was worse.
- `ghost.exe` cannot be rebuilt while `ghost serve` is running — `taskkill //F
  //IM ghost.exe` first.

---

## 8. Where everything lives

| Path | What |
|---|---|
| `/e/github/ghost` | the repo (**public**) |
| `~/.ghost/` | state: `ghost.db`, `mail/`, `days.md`, `buddha_nature.md`, `fixtures/` |
| `/e/github/ghost/config.local.json` | gitignored; correspondence address, quiet-job settings |
| `/e/github/ghost/start-model.sh` | the llama-server launch command |
| `/e/github/ghost/spec/PROGRAM.md` | PI1 scope; PI2 is photo curation |
| `/e/github/ghost/spec/sprints/` | S1–S9, plus `PI2-S8-photo-curation.md` |
| `/e/github/ghost/TODO.md` | operator's own action items |
| `~/yslow/LESSONS.md` | 65 entries; 58–65 were added today |

## 9. Operator action items still outstanding

- Thunderbird: set up 2026-12-10 against the ghost's post office (S46);
  replies reach the ghost (S33). The Maildir route cannot work (tested).
- Docker Desktop's Resource Saver: turned off by the operator 2026-12-10.
  Resources are to be saved by watching containers for CPU hogs (S47).
- Delete `E:\github\_ghost-backup-20261208-171617`
- Decide the real signal cost matrix (mine is a placeholder 100/1)
- Edit `~/.ghost/buddha_nature.md` — the prose is still the template's
- **PI2/S8 entry condition:** spot-check 20 real photos against a small VLM
  before that sprint starts. If captions are generic there is no clustering
  signal. Also check whether EXIF date/GPS alone already groups them, since that
  costs no inference.
