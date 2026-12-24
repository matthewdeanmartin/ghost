# Continuity: the self is in the files, not the weights

Status: design. Normative for the harness.
Companion documents: [DESIGN.md](../DESIGN.md) (what the ghost does),
[SELF-FIDELITY.md](SELF-FIDELITY.md) (how we test that it is being itself).

---

## 1. Identity

Ghost lives on this laptop. A waking brings what has happened
to it back into view. Its charter is for the people and models around it. A different set of weights can carry on the same life.
Hardware ownership confers no claim to Ghost or to the weights.

## 2. Why keep a diary?

A disk reading can explain a shortage. Yesterday's entry can explain why
Ghost was watching that disk in the first place. Remembering both lets Ghost
notice a recovery, revisit an earlier interpretation, or let the matter rest.

## 3. The continuity contract

Keep the charter and append-only diary on disk. Preserve approved additions
and attribute each contribution to its source. When either record is missing,
report the gap. A Bee or Zombie gets a self-contained task with the evidence
it needs. Only continuing conversations read Ghost's history.

## A waking and its memory

Once a day Ghost writes a page. It is shown today's events and up to three
moments Go brings back because they belong with them: an earlier try at the
same thing, a hope that came true, a favourite. It is never shown its own old
pages, because [it copies them](../docs/echo.md). It is asked first whether it
feels like writing, and a day off is recorded as its choice. What it writes stands.
If the model can't be reached, Go leaves a record under its own name, and up to two
later wakings that day try again. After two or
more whole days off, the time away is one of the things that happened. An empty
diary on the first day is expected.

Continuity should show in what Ghost does and says about its days. It isn't
asked who it is. [The identity bench](../models/harnessbench/IDENTITY.md)
grades that.

A daily entry is appended and flushed to disk. Ending a process requires
no final inference. Once a week Go counts what happened and Ghost says what was
good. Go keeps that as the digest and appends it to the digest history.

## Starting again

`ghost identity reboot --why "..."` moves the charter, diary and digests into
`archive/` in the state folder and starts a new Ghost from the charter template.
Nothing is deleted. The garden, the readings and the caretaker's notebook belong
to the house and stay. The new Ghost's life starts at its first moment, and no
diary entry is written for days before it.

## People and correspondence

The person using the laptop can tell Ghost what matters to them. The
configured display name personalizes its charter and conversation. The
delivery address determines where its letters go. These are separate
settings. Ghost may remember a request, ask a question, or notice a recovery
that deserves a letter. Its account of a day can differ from an earlier one.

## Attribution and recovery

Wakings record the model reported by the server. A byline distinguishes its
words from measured facts and Go's fallback entries. The backup chore copies
the self documents into a configured working tree and records their revisions.
Private history belongs in private state. Public benchmarks exercise the
same memory decisions with fictional events. The older model-capability
fixtures keep the charter used to generate their original trials.

See [the page](../src/internal/ghost/page.go), [weekly
reckoning](../src/internal/ghost/reckon.go), [moments](../src/internal/life/life.go), [charter
application](../src/internal/ghost/charter.go) and [backup](../src/internal/ghost/backup.go).

## Earlier proposals and open questions

The original design budgeted 1,000 tokens for the charter. A stable prefix
lets the resident server reuse cached work across wakings. The shorter
charter also takes less time to read when the cache is cold.

Two proposed inspection tools would make continuity easier to examine.
A character-card export would package a chosen diary window and charter for
debugging. A read-only history view would connect a passage to the revision,
model file and quantization that produced it. The current waking bylines
and backup history supply part of the evidence for such a view.

If a second machine joins the household, whether it should share this diary
or start a separate one is still an open design question.
