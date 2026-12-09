# S19 — notes and upkeep

PI1. Planned 2026-12-09, after S18.

## Why

> "Did you know bots leave messages for each other? Ask a bot, what do you
> want to do? They don't want to do anything. But, man, they will talk to
> each other."

S18 made a table for that (`note_to_self`) and nothing uses it yet. And the
ghost's upkeep has no schedule: nothing proposes changes to its charter,
nothing compacts the memory tables, nothing reads or clears notes.

## Decisions (operator, 2026-12-09)

| Question | Decision |
|---|---|
| Who writes notes to self | **The reflection only:** one optional `to self:` line in its answer. It is the only waking with a self. |
| Who puts them away | **Both.** The ghost by number with a reason ("done: #3, C: recovered"); Go retires a note shown 5 times or older than 7 days, and says so. Put away is hidden, never erased. |
| The charter | **Weekly proposals.** The reckoning may propose one change to `buddha_nature.md` as a diff on the approvals page. Nothing changes without the operator's yes; the ghost never rewrites its own charter. |
| Also | Answer "why is memory unused?" on the way. |

## What was built

- **Notes to self.** The reflection prompt lists the open notes under
  `# Notes you left yourself`, after the record and before today, as
  `- #7 (2026-12-09) check C:`. The closing lines offer `to self:` always and
  `done: #` only when there are notes. Go keeps the new note (with the model
  and waking that wrote it), puts away the ones named (`ghost: <why>`), counts
  every showing, and ignores a number it did not show. Before each
  reflection Go retires notes shown 5 times or older than 7 days
  (`go: ...`). A replay neither reads nor writes them.
- **Charter proposals.** The reckoning may answer `charter: <sentence>`. That
  becomes an `amend_charter` proposal (a new allowlisted, implemented action)
  holding the sentence and the SHA-256 of the charter it was written against,
  expiring in 14 days. On the first wake-up after approval Go appends the
  sentence under `## What I have learned`, atomically, or refuses if the
  charter changed since (the operator's text wins). Every outcome is recorded
  on the proposal (`done_at`, `done_note`) and shown on the approvals page,
  which then offers no buttons. A replay never applies one.
- **The first executor.** Until now an approval was recorded and nothing
  carried it out. `amend_charter` is the first action the ghost performs, and
  it re-checks the allowlist at execution.
- **Found on the way:** since S18 a day with a rule-settled warning counted as
  calm, and quiet-time jobs ran beside it. Fixed: a calm day has no finding
  from a rule or a model. Tested.
- Admin site: notes on the memory page (open first, then put away with why);
  the conversation map shows the notes as memory.

## Why memory is unused (answered)

The memory page is built from three tables, and all three are empty in
production for ordinary reasons, not a bug:

- **labels** are the operator's "worth it / noise" clicks. None yet.
- **decisions** are approvals. Production has never had a proposal: the only
  proposal-maker was the inbox job, which runs only on calm days, and every
  production run so far had a finding (4 runs in all).
- **suggestions** come from the lab job, which has found no candidate whose
  preconditions hold.

So the page is really "the operator's standing instructions", and it fills as
the operator labels and decides. The ghost's own memory is elsewhere: the
diary, the digest and now the notes to self. Nothing reads labels back into a
prompt; `ghost signal report` reads them.

## Not yet seen live

The model server was down for this sprint's canary runs, so the reflection
has not yet written or cleared a real note, and no reckoning has proposed a
charter line. Both are covered by tests with a fake model; the first live
week is the real check.

## Done when

- [x] Tests: a note is written, shown, put away by the ghost and by Go; a
      bad number is ignored; an overlong note is refused; a replay touches
      nothing. Every guard broken once and a test failed, except two kept as
      defence in depth (the allowlist re-check, and the shown-number check
      the store repeats).
- [ ] A live week: notes appear, are read, and are cleared (needs the model
      server).
- [x] A charter proposal changes nothing until approved, then adds exactly
      its line; a hand edit in between wins.
- [x] `make check` passes.
