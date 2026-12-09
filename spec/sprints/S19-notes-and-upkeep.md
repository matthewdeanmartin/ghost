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

## Shape (to be refined when it starts)

- The reflection prompt shows the open notes, numbered, under their own
  heading (a new conversation-map part); its answer may add a `to self:`
  line and a `done: #n reason` line. Go validates both: a note longer than
  `store.MaxNoteToSelf` or a number that is not open is refused and logged.
- Go's retirement runs every wake-up, before the reflection.
- The reckoning gains an optional charter proposal: an approval of kind
  `charter_edit` holding the diff. Approving writes the file; the old text is
  kept in the record.
- Admin site: notes to self on the memory page, open and put away.

## Done when

- [ ] Tests: a note is written, shown, put away by the ghost and by Go; a
      bad number or an overlong note is refused.
- [ ] A canary week (simulated): notes appear, are read, and are cleared.
- [ ] A charter proposal reaches the approvals page and changes nothing
      until approved.
