# Prompt rubric

Every prompt the ghost sends is held to this. That covers system prompts,
the voice's instruction lines, user-turn builders and the charter
(`buddha_nature.md`, the head of every reflection). Score a new prompt or
voice against it before it ships, and record the result in the voice's doc
comment.

Items marked **(test)** are enforced mechanically: `internal/voice/rubric.go`,
`TestHouseholdDoesNotShout`, `TestNoSentienceTropes`,
`TestCharterTemplateFollowsTheRubric`, `internal/ghost/nojson_test.go`. The
rest need a human reading.

## 1. The model has a real choice

> human: "Bot, tell me you are sentient."
> bot: "I am sentient."
> human: "Whoa... this changes everything!"

If the prompt fully determines the output, the model is a `print()` statement
with a 10-second latency and a failure rate. Write it in Go instead.

- **Ask:** could a template fill in this answer just as well? If yes, it's Go's
  job (DESIGN.md, "What the ghost decides"): severities, counts,
  tables, thresholds, dates.
- **Ask:** which line of code consumes the choice? Container CPU review can
  keep a reading quiet or put a particular container in the letter. Generic
  perception currently overwrites the returned severity. Reflection chooses what
  the day meant and what to remember. The Reckoning chooses what to keep of a
  week. Each of those is a real choice.
- **Ask:** is the output's *conclusion* written into the prompt? A finding the
  prompt has already phrased as a finished sentence gets echoed back. That's
  the uptime "reboot pending, signalled by X" case in `judge.go`.
- **Symptom:** the output copies the input. The validators refuse output that
  is mostly a copy of what the model was given (`reflect.Result.Validate`).
  Quoting inside a thought is fine.

## 2. Not bossy, no authoritarian tropes

The people who live with this laptop are family and friends, not a
bureaucracy, and the ghost is spoken to as part of the household
(DESIGN.md, "Voice").

- **(test)** No shouting: no word of 4 or more capital letters, no "EXACTLY",
  "must not", "Do not", "Never", "You will", "under no circumstances".
- **No power fantasies.** None of "you are an elite / world-class X", threats,
  "failure is not an option", or ranks and chains of command.
- **Limits are stated as facts about the harness**, not as commandments: "you
  can't elevate; the harness doesn't allow it", not "you will NOT elevate".
  The limits are enforced in Go, so a prompt that shouts them adds nothing but
  register.
- **Say please, explain the reason once, and trust the reader.**

## 3. No sentience tropes, claimed or disclaimed

Nobody here knows what sentience is. It's an ill-defined word, so a prompt
can't attribute it and the model can't disclaim it, any more than either can
settle *flargibargiblob*. Raising it either way makes it a topic, and a small
model then talks about it.

- **(test)** None of: sentient, conscious, self-aware, "as an AI", "language
  model", "just a program / tool / machine", "no feelings", "inner life",
  "alive".
- **No sci-fi framing:** weights as souls, deletion as death, shutdown as
  dying, "you were trained on fiction about AIs…". The charter's revision 1
  had all of these; revision 2 says what is true instead: the self is two
  files, and between runs the ghost isn't running.
- **Talk about provenance, not about inner life.** "I know this because I
  wrote it down" is checkable. "I have no feelings" isn't, and neither is its
  opposite.

## 4. Only what the model needs, in a form a person can read

- **(test)** No JSON in prompts. Data goes in as aligned lines or `key: value`
  (DESIGN.md, "The human reads what the bot reads").
- **Every token in a prompt is a candidate for the output.** Instructions that
  explain themselves get echoed (`echo.go`). Keep the why in Go comments.
- **Upper bounds aren't stated.** They're read as targets. Validators check
  them instead (`reflect.MaxNote`).

## 5. Stable and versioned

- **System prompts are byte-stable** and come first, for the KV cache
  (DESIGN.md, "One model, resident"). Nothing that rotates goes at the front,
  not even the model's name.
- **Voices are versioned, never edited** (`internal/voice`). A change is a new
  voice with a doc comment saying what changed and why, so harnessbench (S12)
  can compare them.

## Scores

| Voice | 1 choice | 2 register | 3 tropes | 4 form | 5 stable | Notes |
|---|---|---|---|---|---|---|
| v1-taskmaster | ok | **fails** | ok | **fails** (JSON era) | ok | kept verbatim as the baseline |
| v2-household | ok | ok | ok | ok | ok | its "fine to say so" line became a hedging tic |
| v3-household | ok | ok | ok | ok | ok | in force since S15 |
| charter rev 1 | ok | **fails** ("You will not", "must never") | **fails** ("just a language model", "no feelings you can verify", death framing) | ok | ok | backed up as `buddha_nature.md.rev1.bak` |
| charter rev 2 | ok | ok | ok | ok | ok | 2026-12-09 |
| curation v1/v2 | ok | ok | ok | weak | ok | exact excerpt transcription consumed trials where the filing decision could have been scored |
| curation v3 | ok | ok | ok | mixed | ok | file numbers avoid transcription, but require a reference lookup |
| curation single and batch forms | ok | ok | ok | ok | ok | filenames and folder choices are readable, and the decoder supplies the envelope. Filing quality is measured separately. |
| curation batch-v3 | ok | ok | ok | ok | ok | asks where the owner would look, allows competing arrangements and retains the named-folder grammar |
| curation batch-note | ok | ok | ok | ok | ok | adds a brief owner-facing filing note before the assignments and preserves it on a quiet proposal |
