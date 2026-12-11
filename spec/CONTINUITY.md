# Continuity: the self is in the files, not the weights

Status: design. Normative for the harness.
Companion documents: [GHOST.md](GHOST.md) (what the ghost does),
[SELF-FIDELITY.md](SELF-FIDELITY.md) (how we test that it is being itself).

---

## 1. Identity

Ghost lives on this laptop. A waking brings its charter, its recent diary,
and the record of what happened back into view. A different set of weights
can read the same history. Hardware ownership confers no claim to Ghost or
to the weights.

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

Daily reflection reads the charter, weekly digest, recent diary entries,
recorded runs, open reminders, incoming letters and today's observations.
Go counts tokens with the serving model. It elides older context to fit the
window and records the prompt actually shown. The charter and current
observations stay in view. A missing charter or failed reflection leaves a
Go-attributed diary record. An empty diary on the first day is expected.

A daily entry is appended and flushed to disk. Ending a process requires
no final inference. The weekly Reckoning chooses a digest and can suggest a
sentence for the charter. Go replaces the current digest and appends it to
the digest history. A charter proposal records the exact addition and the
hash of the source text. Applying an approved proposal checks that hash.
Changing the charter by hand makes an older proposal stale.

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

See [daily reflection](../src/internal/ghost/reflection.go), [weekly
reckoning](../src/internal/ghost/reckon.go), [charter
application](../src/internal/ghost/charter.go) and [backup](../src/internal/ghost/backup.go).

## Earlier proposals and open questions

The original design budgeted 1,000 tokens for the charter. A stable prefix
lets the resident server reuse cached work across wakings. The shorter
charter also leaves more room for diary entries when the cache is cold.

Two proposed inspection tools would make continuity easier to examine.
A character-card export would package a chosen diary window and charter for
debugging. A read-only history view would connect a passage to the revision,
model file and quantization that produced it. The current waking bylines
and backup history supply part of the evidence for such a view.

If a second machine joins the household, whether it should share this diary
or start a separate one is still an open design question.
