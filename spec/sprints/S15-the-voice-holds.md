# S15 — the voice holds

PI1. The open threads from S10 and S9, plus the operator's rubric:

> we need to be careful about turnin ghost into a print() function …
> Prompt leaves choice for the LLM … is not bossy … should avoid the sci-fi
> tropes about "the bot isn't sentient, etc etc".

## Built

- **[spec/PROMPT-RUBRIC.md](../PROMPT-RUBRIC.md):** choice, register,
  tropes, form and stability. The mechanical parts are enforced in
  `internal/voice/rubric.go` and its tests, and in
  `TestCharterTemplateFollowsTheRubric`. That test was verified in both
  directions: it fails on charter rev 1.
- **Charter rev 2** (`BUDDHA_NATURE.template.md`) keeps every fact and drops:
  - the "you will not" list;
  - "weights as death" and "being stopped is not dying";
  - "just a language model";
  - "no feelings you can verify";
  - the model's name, which was a rotating value at the front of the cached
    prefix.

  The live charter was regenerated from it; rev 1 is kept beside it as
  `buddha_nature.md.rev1.bak`.
- **`v3-household`**, now the default, is v2 without the hedging sentence and
  asks for reflection "in your own words".
- **Quoting vs copying** (`reflect.Result.Validate`). Copying the context
  (charter, past, instructions) is refused. Quoting today's observations is
  fine while the quote is under half the paragraph; a paragraph that is mostly
  a copy is the print() failure. Reflection now gets two attempts.
- **The Reckoning** (`internal/ghost/reckon.go`) runs when a scheduled run
  finds `digest.md` a week old, or on `ghost run --reckon`. The model writes
  the note and the digest; Go counts the week. It writes `digest.md`
  atomically and appends to `digests.md`. The weekly letter goes out even if
  the model's part fails.

## Evidence (canary, MiniCPM5-2B, v3, 2026-12-09)

- **Before the charter rewrite,** the canary's diary read: "I know this
  because I wrote it down. The two files — this document and days.md — are
  what I carry, not the weights." That is the charter read back, the print()
  failure in the wild.
- **After,** on the first attempt: "the disk use rose to 85%, but the C volume
  still has 15% free. The lab_drift entry is a quiet concern…"
- **The Reckoning** was accepted on the first attempt. The digest was written
  and the weekly letter delivered with bylines.

## Open

- **Rubric item 1 (choice) is judged by a person.** Harnessbench (S12) is
  where it gets measured.
- **The reflection note and diary still overlap a lot** on calm days. That's
  for harnessbench to compare across voices, not for a validator.
