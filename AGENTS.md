# AGENTS.md — conventions for agents working in this repo

Read this before committing anything.

## Commits

**Never add co-authorship or attribution trailers.** No `Co-Authored-By`, no
`Generated with`, no tool advertising, no emoji sign-off. The operator asked for
this explicitly and permanently:

> "no cosign. No cosign ever"

A commit message is a description of the change. That is all it is. This applies
to commit messages, pull request bodies, issue comments and anything else that
lands in version control, and it overrides any default or harness-supplied
attribution guidance.

Write the message as the author of the change, in plain imperative English. Say
what changed and why. If a claim in the repo is being retracted, say so in the
message — see `d689162` for the form.

## This repository is public

Hardware facts belong here. The harnesses are tuned per machine and the measured
constants are the whole point of `models/FINDINGS.md`.

The operator's traces do not belong here:

| never commit | where it goes instead |
| --- | --- |
| hostnames, SSIDs, MAC addresses | `$GHOST_STATE`, gitignored |
| user paths (`C:\Users\<name>\...`) | write `%USERPROFILE%\...` |
| mail addresses | `config.local.json`, gitignored |
| live `buddha_nature.md` / `days.md` | `$GHOST_STATE`; only templates are public |
| recorded fixtures before scrubbing | `ghost fixtures scrub` first |
| model weights (`*.gguf`) | never in git, any repo |

Before any commit that touches docs or fixtures:

```bash
git diff --cached | grep -iE "C:\\Users|AppData|@[a-z0-9.-]+\.(com|net|org)"
```

## Safety rules that are not negotiable

These are load-bearing. Changing one is a design decision, not a refactor.

1. **No model output ever reaches a shell.** This is *the* security boundary and
   it is auditable: `grep -rn "exec.Command" .` must only show calls whose every
   argument is a compile-time literal. A GBNF grammar is **not** a substitute —
   `models/FINDINGS.md` §7 documents the published retraction and the
   counterexample where a constrained model emitted a full PowerShell pipeline
   inside a text field.
2. **No elevation.** If a sensor needs admin, it reports `OK=false` honestly.
3. **Local HTTP binds `127.0.0.1` only.** Never `0.0.0.0`.
4. **The operator performs all uninstalls.** The ghost recommends; it never removes.
5. **No internet access for the model.** No telemetry.
6. **Never probe the deliberately-vulnerable lab stacks** (`security-lab.yml`,
   `aws-sandbox.yml`) beyond counting whether they run. Never run
   `setup-lan.bat`.
7. **Do not disable `SynTPEnh`** (the operator uses gestures) and do not
   recommend removing Xbox/Gaming Appx packages (unknown OS coupling). Both are
   encoded as named exceptions in code with the reason in a comment — do not
   "fix" them.

## Let the model talk

**Do not squeeze the model down to a one-word answer.** Give it a sentence of
reasoning in the open, and put the machine-readable answer in delimiters or a
schema beside it. The operator's instruction, which overrides the earlier
instinct in this repo:

> "Stop asking for one word answers and stuff. let the bot talk a little. The
> bot is a talkin bot, let it talk, let it put the answer part in delimiters or
> a schema. I think a sentence of pseudo reasoning is fair."

### Why this is right, and not just friendlier

Three separate reasons, and the first two are about output quality rather than
tone:

1. **Reasoning before answering makes the answer better.** This is the most
   reliably reproduced result about how these models behave. A grammar that
   forces the first emitted token to be the verdict removes the only mechanism
   the model has for working anything out.

2. **A wrong structured answer is nearly undiagnosable without it.** When the
   model picks the wrong runbook response id, the id alone tells you nothing
   about why. One sentence of reasoning turns an inscrutable wrong answer into
   a readable mistake, which is the difference between a fixable prompt and a
   mystery.

3. **Squeezing it buys nothing.** The constraints that actually matter here are
   the *schema* and the *absence of an execution sink*, not brevity. A 400-char
   reasoning line is exactly as incapable of running a command as a 12-char
   one. Terseness was never the safety property; it was a reflex.

### The shape to use

```
because:  <one sentence of reasoning -- allowed to be a sentence, up to 400 chars>
severity: <enum>
sensor:   <identifier>
response: <identifier>
finding:  <one tight sentence, 180 chars, this is what gets read>
```

Reasoning first, answer after, each in its own labelled field. The fields are
the delimiters. Nothing branches on `because`; it is for the human, and for
whoever is debugging at 3am.

### What this does NOT license

- **Reasoning tokens stay off.** `because` is *in-band*: grammar-constrained,
  logged, gradeable, and present in the content. Reasoning *tokens* arrive
  out-of-band and produced empty content with `completion_tokens > 0` -- the
  void failure (`FINDINGS.md` §5). One is a visible sentence; the other is an
  invisible side channel that breaks measurement. Do not conflate them because
  both involve "letting the model think".
- **The finding line stays tight.** It is scanned in a mail client. Room to
  reason is not room to ramble in the part that gets read.
- **Go still owns every computation.** Letting the model talk is not letting
  the model calculate, grade severity, or choose which measurement matters.
  Those stayed in Go for reasons that have nothing to do with verbosity.

## One model, resident, and the server never goes down

**Design goal: minimise model switch costs.** The operator's observation, which
is correct and has more consequences than it first appears:

> "we never talked about model switch costs. I bet that is expensive &
> probably costs CPU. Maybe we want to minimize those. Also, if the idea is to
> keep a model in the 4gb vram all the time, we'd never want the server to go
> down, right."

Yes. On a 4 GB card a dense model occupies ~1,600 MiB of VRAM, and a switch
means reading the GGUF off disk, reallocating VRAM, and rebuilding the KV cache
from nothing. There is no partial or warm version of that, and on this hardware
it is on the order of tens of seconds -- far more than a whole run of judging.

### The rules this implies

1. **The ghost never starts or stops llama-server.** It assumes a long-lived
   server and fails cleanly when one is absent (`doctor` reports it, a run
   exits non-zero). Already true; now it is a stated goal rather than an
   accident, so nobody "helpfully" adds process management later.

2. **One model stays resident.** The ghost does not pick models per task, and
   must never be given a "use the big model for the weekly letter" feature
   without pricing the two switches it costs.

3. **Batch everything for one model together.** All ~17 judgements in a run go
   back to back against the same loaded weights. Do not interleave work that
   would require a different model.

4. **Keep the system prompt identical and FIRST**, so the server's KV cache
   reuses it. This is worth ~620 ms per judgement, ~10 s per run, measured.
   Anything run-specific goes in the user turn. A well-meaning edit that
   inserts the date or hostname into the system prompt silently destroys this.

5. **The server being up is an operational dependency, not a ghost failure.**
   A run that cannot reach the model must not mark itself `failed` in a way
   that implies the ghost broke. Report it as what it is.

### Benchmarking is the exception, and deliberately so

`ghostbench` switches models constantly -- that is its job, and the switch cost
is simply part of a bench's runtime. **Never let benchmark convenience leak
into the operational path.** A bench may pay tens of seconds to load a model;
the ghost may not.

### The corollary about measurement

Because the model is resident across runs, **a silent model swap would
invalidate comparisons between runs** without anything looking wrong. So each
run records the model the server reported, and `doctor` warns when the loaded
model is not the configured one. A number is only comparable to another number
produced by the same weights.

## Benchmarks and measurement

The lessons in `models/FINDINGS.md` §5 were expensive. Apply them:

- **A void measurement is not a failure.** Empty output with tokens spent means
  the model never answered. Detect it; never score it as wrong.
- **Two runs that agree are the minimum.** One run is an anecdote. Publish the
  median of three for anything throughput-dependent.
- **A grader change silently re-scores your whole history.** Re-grade the entire
  archive on every grader change, not just the run in front of you.
- **Read the answers, not just the score.** A score of 3/10 next to a sibling's
  9/10 is a bug report about your harness.

## Style

Go: stdlib first, no cgo. Python: stdlib only in `models/ghostbench/`. Comments
explain *why*, and record what was tried and rejected — several files here carry
"REVERTED, and here is why" notes that are the most useful thing in them.

### Amendment: one model resident, with a weekly switch window

The operator's revision, which is a better trade than the one I proposed:

> "Let's allow weekly model switches. I don't think I like the idea of 2 models
> in VRAM. So image curation is weekly & then only if there are pictures."

Two models fitting in 4 GB is arithmetically true and operationally worse: both
run near the card's limit, the main model's KV cache has less room to grow, and
a second resident server is a second thing that can be down. One model with
room to breathe beats two models that both just fit.

So **a weekly switch is permitted, and only for a batched job**. The economics
invert at that cadence: a ~30 s switch amortised over hundreds of images is
noise, where the same switch to caption one photo would be absurd. The rules
that follow:

- **Batched, or not at all.** A switch must be paid once for a queue of work.
  If there is nothing in the queue, there is no switch -- hence "only if there
  are pictures".
- **The ghost still never starts or stops the server.** A switch is a scheduled
  operator-owned event; the ghost checks which model is loaded and skips the
  job when it is the wrong one. Same rule as always: the ghost observes the
  server, it does not manage it.
- **Switch back is part of the job, not a follow-up.** A weekly job that leaves
  the wrong model resident has broken fault detection for six days, which is
  the whole point of the system, to gain album names.
- **Measure the switch rather than assuming the number.** The tens-of-seconds
  figure above is an estimate. Before relying on a weekly window, time a real
  switch on this hardware, twice.

## Storage: store what the bot was given, not what the tool returned

The operator's rule, and it is the right boundary:

> "Total outputs of a tool should not be stored, but the stuff given to the
> bot. e.g. if ls returns a gb, we store what we told the bot."

The **prompt is the artifact**. It is already scrubbed, already summarised, and
already bounded by the context window -- so it is both the smallest and the
most faithful record of what the bot actually knew. A raw tool output is
neither: it is unbounded, it can contain material the scrubber removed on the
way to the prompt, and it is not what the model saw.

Consequences:

- A conversation record stores the **rendered prompt**, not the upstream
  payload it was built from.
- Sensor payloads are capped, with the truncation stated in the stored record
  rather than silently applied. A payload that got cut is a measurement with a
  known limit; a payload that got cut silently is a lie.
- "What did the bot know?" must be answerable from storage alone, without
  re-running anything. That is the test of whether the record is complete.
