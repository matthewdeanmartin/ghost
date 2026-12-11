# S29 — voice variety

PI2. Planned 2026-12-10. **Claude's** (open-ended: writing for a model).
A brief, not yet a spec.

## Why

> "It needs a variety of prompts in a combinatorial explosion of forms or
> else you get roughly the same thing day after day. I speak from experience
> with another project with mastodon bots. A single prompt gets roughly, one
> response."

Granite proved it on its first day as the default (S25): it rewrote its
previous diary entry, twice, and the echo check refused both, so the day
fell back to Go's one-line record.

What a good entry does, beyond being true (operator): **says what the ghost
makes of the day**, not a list of figures.

## Shape

- The reflection's closing ask (after today, so the cached prefix is
  untouched) is drawn from a set of forms, combined: what to attend to
  (a change since last time, the thing that worries it, what the parts did
  today, what it is not sure of, what it would tell the operator over
  coffee) times how to say it (one observation and one opinion; a question
  it would like answered next time; a comparison with an earlier entry it
  can see) times a length. Drawn by Go, recorded with the waking, so the
  form that produced each entry is known.
- The truthfulness checks stay: the echo check, the copy check, the ledger
  as the record.
- Folds in S10's remainder: measuring voice v1 against v2.

## How we know it worked

> "You're looking for something mechanical that needs to be checked with
> vibes. Good thing regex can't do it, or I wouldn't have a job at the
> office either."

- **Mechanical:** a week of production with echo refusals on the
  reflection near zero (the wakings page counts them).
- **Vibes:** the operator reads the week's diary.

## What was built

- `internal/reflect/form.go`: the closing ask is drawn from three sets:
  9 **lenses** (what to look at: the reading that changed most, what
  worries it, what went well, what it is unsure of, a comparison with an
  earlier day, which of its parts saw what, what it would tell the laptop user,
  a habit of the machine, what the next waking will find); 6 **forms** (one
  observation and one opinion, end on a question for a later waking, plain
  words for a friend, two sentences, now against earlier, what it would
  do); 6 **openings**. 324 asks. Every ask keeps "Say what you make of it,
  not only what was measured", "Do not repeat an earlier entry: if nothing
  has changed, say what you make of that", and the stated limits.
- The draw is FNV of the run ID and the attempt: deterministic (a replay
  matches the recorded prompt), varied across runs.
- **A retry is asked a different question.** The reflection's two attempts
  are now two wakings, each with its own draw, rather than one prompt asked
  twice hotter. Each prompt is on file with its waking; the log says
  `reflection: attempt N asks lens L, form F, opening O`.
- The ask sits after today, so the cached prefix is the same whatever is
  drawn (`TestAskKeepsThePrefix`).
- Tests: every choice is drawn over 200 run IDs and none dominates; a retry
  differs in at least 45 of 50 runs; the fallback test asserts two
  reflection wakings with different prompts. Mutation: dropping the attempt
  from the seed fails `TestDrawPerAttempt` and `TestReflectionAcrossWakings`.

Not yet: the week of production that says whether it worked (echo
refusals near zero on the wakings page, and the operator's reading of the
diary). S10's voice v1 against v2 is still unmeasured; S12 inherits it.
