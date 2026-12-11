# S31 — what "calm" means, and two kinds of suggestion

PI2. Planned 2026-12-10. **Built by Astra** from this spec. Written by Claude.
Replaces S7 §6-7 where they disagree.

## For the builder: read this first

- Read `AGENTS.md`, `CONTRIBUTING.md` and `DESIGN.md` first. **No co-author
  or attribution trailers, ever.** The repo is public. **No model output
  reaches a shell, a file path, or the catalogue.**
- **Every string a person or the model reads is given below, verbatim.**
- `make check` must pass. Every test listed is required; every guard gets a
  mutation check. Live checks are canary runs only.

## Why

Since S7, quiet-time jobs (`internal/quiet`: the Downloads proposal, the
lab suggestion) run only on a run with **no findings at all**
(`internal/ghost/run.go`, the `len(readings) == 0 && len(ruled) == 0`
gate). This laptop never has one: C: is low on every run. The operator:

> "I think the analysis and design for 'calm' is wrong. It isn't like the
> bot is an SRE that spends 16 hours on an emergency if the docker service
> stopped. Calm means the GPU is available and a day has passed."

And on suggestions:

> "Two kinds of recommendations, freetext and constrained. Constrained is
> 30 days. Freetext, we won't try to enforce 30 day uniqueness."

## What to build

### 1. Calm, redefined

Remove the findings condition. A quiet-time job runs when **all** hold:

1. **The GPU is available:** a model is loaded (`g.loaded != ""`, as set
   after `loadedModel` in `run.go`) and `model.SlotTokens` (S25,
   `internal/model/slots.go`) answers without error. Add to `model` a
   `SlotBusy(ctx) (bool, error)` reading `is_processing` from `GET /slots`;
   busy means not available.
2. **A day has passed** for **that job**: its last run was 24 hours or more
   ago. Record each job's last run in `$GHOST_STATE/run/quiet.json` as
   `{"<job name>": "<RFC3339>"}`, written after the job runs (success or
   not: a job that fails daily must not retry every wake-up).
3. The job's own `Fresh` still says it has new data (unchanged).
4. Not a simulated (replay) run.

Log lines, verbatim, one per job not run:
- `quiet: {job}: not run, the model is not loaded`
- `quiet: {job}: not run, the model is busy`
- `quiet: {job}: not run, last ran {duration} ago`

Replace the comment block above the gate with one that states the new rule
and quotes the operator. The letter text for quiet results is unchanged.

### 2. Constrained suggestions (the catalogue)

Unchanged in substance: `spec/catalogue.json`, preconditions in Go,
`lab_suggestion` job. Changes:
- At most **one** suggestion per letter (was two).
- Cooldown stays **30 days** (`quiet.suggest.cooldown_days`, already 30).
- **Declined is forever:** a candidate with a decline row (below) is never
  eligible again.

### 3. Freetext suggestions (new)

A new quiet job, `lab_idea`, after `lab_suggestion`, that asks the model
for one idea of its own. **No uniqueness is enforced** (operator's
decision); declines are still honoured by text match (below).

- `Wakes()`: `a day has passed`. `Fresh`: always true when enabled
  (config `quiet.idea.enabled`, default false).
- Input to the model: the process names seen this week (the same `Seen`
  map `lab_suggestion` uses, top 15 by count), the newly visited hosts
  (same `NewHosts`, at most 15), and the folder names in `lab_dir` (top
  level only, at most 20). Nothing else.
- Prompt, verbatim (`{...}` filled by Go, one item per line):

```
You live on this laptop and look after it. Its user runs a small home lab
of Docker containers here, and likes ideas for it.

Programs running here this week:
{processes}

Websites the laptop user has started visiting lately:
{hosts}

What is in the home-lab folder:
{lab}

Suggest one thing the laptop user might add to the home lab, or one thing they
could do with what is already there. Say why it fits this machine, in
terms of the lists above, and what it would cost (disk, memory, time).

Answer on three lines:
IDEA: (the thing, in under 80 characters)
WHY: (one or two sentences)
COST: (one sentence)
```

- Parse the three labels (case-insensitive, Markdown around labels
  allowed, as `reflection.go`'s `labelLine` does). Refuse, and log
  `quiet: lab_idea: refused ({reason})`, when: a label is missing; IDEA is
  over 80 characters or WHY+COST over 400; the IDEA text contains a host
  name or process name copied whole from the inputs **and nothing else**
  (a list echoed back is not an idea); the IDEA matches (case-insensitive,
  whitespace-collapsed) a declined idea.
- Result note, the letter's line, verbatim:
  `An idea of my own: {IDEA}. {WHY} Cost: {COST}`
- Record it in a new append-only table `idea(id, run_id, idea, why, cost,
  model, suggested_at)`.
- The byline is the model's, like any model-written line (S10).

### 4. Declining, on the admin site

- New append-only table `suggestion_decline(id, kind, ref, declined_at)`:
  `kind` `catalogue` with `ref` the candidate id, or `idea` with `ref` the
  idea text.
- API: `GET /api/v1/suggestions` lists the last 30 days of both kinds,
  newest first, with whether each was declined; `POST
  /api/v1/suggestions/decline {"kind","ref"}`. Same auth as every other
  write (read `internal/web/api.go`). Regenerate the TS types (`make types`).
- UI: a "Suggestions" page (Angular, `ui/`), linked in the nav. Each row:
  the text, the date, and a button labelled `Not interested`; after a
  decline the row shows `Declined, won't be suggested again`. Page heading
  `Suggestions`, empty state
  `No suggestions yet. They come at most once a day, when the model is free.`

## Tests (all required)

- Calm: a run **with findings** runs a due job (the old gate is gone); no
  model loaded, busy slot, last run 23 h ago, replay: each skips, with its
  log line; the marker is written after a failing job too.
- Constrained: one per letter; 30-day cooldown; a declined candidate never
  returns, even after 30 days.
- Freetext against a fake model: a good answer becomes the letter line;
  each refusal reason; a declined idea is refused; no cooldown (the same
  idea twice in two days is allowed).
- API and UI: decline round-trip; `ui` spec test for the button state.
- Mutation checks: the busy check, the 24 h check, decline-forever for both
  kinds, the echoed-list refusal.

## Done when

`make check` passes; a canary run with a warning finding still runs a due
quiet job; this spec gains "What was built"; PROGRAM.md marks S31 built.

## What was built

Quiet jobs check slot activity and keep separate daily timestamps, including after a failed attempt. Catalogue offers persist their candidate IDs and descriptions. Free-text ideas have a recorded waking and model byline. Both kinds appear on the Suggestions page, where a permanent decline is enforced again when a new offer is recorded. A resident-model canary with two warning-or-worse findings ran both due jobs, recorded an original idea and a Downloads proposal, and delivered one letter.
