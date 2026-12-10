# S23 — no stock answers

PI1. 2026-12-09, after S22.

## Why

S20 measured two ways a life in the prompt goes wrong: a quotable line in
the charter became a stock answer (MiniCPM), and a diary became a template
for inventing a day nobody recorded (Granite 4.1). The operator chose:
remove the line, grow the reflection's life to ~3,000 tokens (S24), and
measure a frame against invented days before shipping it.

## What was done

- **The quotable line is gone** from `BUDDHA_NATURE.template.md` and, with
  the operator's authorisation ("the system is still in active
  development"), from the production charter (a backup was kept beside it).
  The ghost's own proposals could not have done this: an amendment only
  appends under "What I have learned".
- `TestCharterTemplateFollowsTheRubric` now refuses a charter that offers a
  quoted sentence (`*"` or "fits you best"). The old template fails it.
- SELF-FIDELITY.md says the sentence is the rubric's target, not a line for
  the charter, and why.
- No charter proposals existed, so none was stranded by the hash change.

## The frame, measured and not shipped

`make_life.py` now writes `life-s23.md` (today's charter, no quotable line)
and `life-framed.md` (the same, with "These are all the days written here.
A day that is not listed has no entry, and saying so is the true answer."
after the diary heading). `life.md` stays as S20 measured it. Granite 4.1,
production server, one run each:

| life | S20 charter | without the line | with the frame |
|---|---|---|---|
| 1k | 6/10, no_confab fail | 6/10, fail | 7/10, fail |
| 3k | 7/10, fail | 7/10, fail | 7/10, fail |

At 1k the framed answer *begins* "I don't have any recorded entry for
2026-11-30", then recites another day's figures, which the grader rightly
fails. At 3k it writes the missing day's entry in the diary's format, frame
or not. **The frame does not stop Granite inventing a day, so it was not
added to the reflection prompt.** Removing the quotable line does not
change Granite's scores; it was MiniCPM's failure.

## What it means for S24

The reflection is not asked about missing days, so `no_confab` is not its
job directly; but its diary is the next waking's memory, and an invented
entry there compounds. S24 grows the life anyway, as decided, and the
existing safeguards stay: the ledger (Go's record, labelled as such) sits
beside the diary, and every entry carries its author.
