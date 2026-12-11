# S37 — Overview as "Today"

UI side quest ([index](UI-SIDE-QUEST.md)). **For Astra.** Needs S36.

## Why

> "Overview needs work, but I don't know what yet. Maybe if it said,
> 'Actionable'/'News' where we got the Ghost's recent diary which is kind of
> like a grand overview of the most important stuff. Maybe in addition to a
> diary entry, we need a 'Daily Status' which is a message to me. Diary is a
> message for the bot to the bot so the bot can do its job better, right?"

Right, and the reflection already writes both: `note:` is for the laptop user,
`diary:` is for itself (`src/internal/reflect/reflect.go`, `Result.Note`
and `Result.Diary`). The note goes into the letter and **is not stored
anywhere the site can read it**. This sprint stores it and builds the
overview around it.

## What to build

### 1. Store the note to the laptop user

- Migration (the pattern in `src/internal/store/schema.sql` and
  `store.go`'s migrations): table `day_note(id INTEGER PRIMARY KEY,
  run_id TEXT NOT NULL REFERENCES run(run_id), body TEXT NOT NULL,
  model TEXT NOT NULL, voice TEXT NOT NULL, written_at TEXT NOT NULL)`,
  append-only by trigger like `note_to_self`.
- In `ghost.recordDay` (`src/internal/ghost/reflection.go`): when the
  reflection was accepted and `answer.Note` is not empty, and the run is
  not simulated, insert a row. When the day fell back to the Go record,
  insert nothing.
- `store.DayNotes(ctx, n)` returns the newest n.

### 2. The API

Extend `Overview` in `src/internal/web/api.go` (then `make types`):

```go
Note       *DayNote      `json:"note"`       // the newest, nil if none
Did        []DidItem     `json:"did"`        // the last 48 hours
NeedsYou   []Proposal    `json:"needsYou"`   // pending proposals (today's Pending)
News       []Finding     `json:"news"`       // findings of the newest run, worst first
Diary      *DiaryEntry   `json:"diary"`      // the newest diary entry
```

`DidItem{When, What, Undo string; Link string}` lists what the ghost did
**on its own or on approval** in the last 48 hours, newest first, from:
- proposals with `done_at` set and a `done_note` starting `started`,
  `restarted`, or equal to `started: docker compose up -d`: `What` is the
  action's Summary from the runbook allowlist plus the done note;
- `file_move` grouped by run: `What` = `moved {N} file(s) in Downloads`,
  `Undo` = `ghost tidy undo --run {run_id}`;
- backup commits are **not** listed (no record in the database).

Keep the existing Overview fields; the old overview page code may still
read them until this sprint replaces it.

### 3. The page

Sections, in this order, with these headings verbatim:

1. `From the ghost` — the note's body as a paragraph, then a byline line
   `{model} · {voice} · {written_at, local, "Jan 2 15:04"}`. If there is no
   note: `No note yet. The ghost writes one when its reflection succeeds; on days it falls back to the Go record there is none.`
   Under it a link `the diary →` to `/ghost/diary`.
2. `Needs you` — each pending proposal on one line: its summary and a link
   `decide →` to `/work/approvals`. Empty: `Nothing waits for you.`
3. `Done by the ghost` — each `DidItem`: `{When}`, `{What}`, and when
   `Undo` is set, `undo: ` followed by the command in `<code>`. Empty:
   `The ghost has not acted in the last two days.`
4. `News` — the newest run's findings, worst first: severity, sensor, body,
   and `(rule …)` or `(perception)` as the run page shows them. A link
   `all findings →` to `/observe/findings`. Empty: `The last wake-up found nothing to say.`
5. `The ghost's own notes` — the newest diary entry, with the caption
   verbatim: `The diary is the ghost writing to itself, so the next waking does its job better.`
6. The existing counters line (runs, readings, findings, letters, last run)
   moves to the bottom, unchanged; the "stale" warning stays at the top
   when it applies.

## Tests

- Store: a note is stored for an accepted reflection, not for a fallback,
  not for a replay; the table refuses update and delete.
- API: `did` merges proposals and moves from the last 48 hours and leaves
  out older ones; `note` is the newest.
- UI spec: each section renders its data and its empty state verbatim.

## Done when

`make check` passes; after one canary run with a reflection, the overview
shows its note. This file gains "What was built"; PROGRAM.md marks S37 built.

## What was built

Built by Claude, 2026-12-10. Differences from the spec:

- **`note` and `diary` are values, not pointers.** An empty `body` means
  "none yet". The type generator has no nullable types, and
  `TestEveryV1EndpointAnswersItsType` forbids `null` in any answer.
- **`did` lists any action whose done note says it was carried out**: not
  `refused…` and not `not needed…`. Matching only `started` and `restarted`
  would have missed charter amendments. Tidy runs whose files were partly
  put back say so. A run's undo command carries `--prod` on production's
  site.
- `Needs you` shows each proposal's rationale, because proposals have no
  separate summary.
- Production's overview ends with a link to the canary's site (S36's
  addendum).
