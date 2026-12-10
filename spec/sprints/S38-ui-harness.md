# S38 — the Harness module

UI side quest ([index](UI-SIDE-QUEST.md)). **For Astra.** Needs S36.

## Why

The harness is the ghost's own machinery: the scheduled tasks that wake it,
the model server it thinks with, its logs and database, the admin site
itself. Today that is split between the `tasks` page and the shell strip in
the header.

## What to build

Pages under `/harness`, sub-nav labels verbatim: `model` · `tasks` ·
`storage`. `/harness` redirects to `/harness/model`.

### 1. `/harness/model` (new)

API `GET /api/v1/harness/model` returning:

```go
type HarnessModel struct {
    Shell    Shell        `json:"shell"`    // the existing shell struct
    GPU      *GPUState    `json:"gpu"`      // latest model_gpu reading, nil if none
    Slot     *SlotState   `json:"slot"`     // live from /slots, nil if unreachable
    Cache    []CacheRow   `json:"cache"`    // the existing wakings cache table
    Warm     *WarmState   `json:"warm"`     // the warm-start slot file, nil if none
}
type GPUState struct { TakenAt string; UsedMB, TotalMB int; Processes int }
type SlotState struct { Tokens int; Busy bool }
type WarmState struct { File string; SizeMB float64; SavedAt string }
```

- GPU from the newest `model_gpu` reading in the store (read the payload
  type in `src/internal/sensor/`; use its field names).
- Slot: `model.SlotTokens` and `model.SlotBusy` against the configured
  base URL, 3 s timeout, cached 10 s like the shell.
- Warm: the file named by `ghost.warmName` in `$GHOST_STATE/run/slots`
  (stat only: size and mtime; never read it). Print the base name only.

Page sections, headings verbatim:
- `In the shell` — loaded model, context size, configured model, voice,
  temperature ladder, max tokens, reflection on/off (the strip's fields,
  one per line).
- `Video memory` — `{UsedMB} of {TotalMB} MB in use, {Processes} process(es)`
  and a horizontal bar (inline SVG, the `g-spark` colours). Empty:
  `No GPU reading yet.`
- `The slot` — `{Tokens} tokens held` and `busy` / `idle`. Unreachable:
  `The model server did not answer.`
- `Warm start` — `{File}, {SizeMB} MB, saved {SavedAt local}`. None:
  `No warm-start file yet: one is saved after the first successful reflection.`
- `What the cache saved` — the cache table moved from the wakings page
  (keep it there too until S41 decides).

### 2. `/harness/tasks`

The existing TasksPage, unchanged except its route (S36). Add one
sentence under its heading, verbatim:
`The three Windows scheduled tasks that keep the ghost alive: the wake-up, this site, and the model server.`

### 3. `/harness/storage` (new)

API `GET /api/v1/harness/storage`:

```go
type HarnessStorage struct {
    StateDir  string      `json:"stateDir"`  // shown as "%USERPROFILE%\.ghost" style, see below
    Files     []FileSize  `json:"files"`     // the existing FileSize type
    DBMB, WALMB float64
    DBCheck   string
}
```

- Files: `ghost.db`, `ghost.db-wal`, `days.md`, `buddha_nature.md`,
  `digest.md`, `digests.md`, the `mail` folder's file count and total size
  (one level, `new` and `cur` only), `run/slots` (one level), and the log
  files the tasks page lists. Stat only.
- `StateDir` replaces the user profile prefix with `%USERPROFILE%`.

Page: heading `storage`, the sentence verbatim
`Where the ghost keeps itself. Sizes only; nothing here is read.`, then a
table `file` · `size` · `changed`.

## Tests

Go: each endpoint against a temp state dir and store; the slot endpoint
with a fake model server (busy, idle, unreachable). UI spec: each page's
sections and empty states verbatim.

## Done when

`make check` passes; checked by hand. This file gains "What was built";
PROGRAM.md marks S38 built.

## What was built

Built by Claude, 2026-12-10. Differences from the spec:

- `gpu`, `slot` and `warm` are values with `read` / `up` / `file` flags,
  not pointers, for the same no-nulls reason as S37.
- The warm file's name is computed by `model.WarmName(model, stateDir)`.
  This was moved out of `ghost.warmName`, so the site and the ghost cannot
  disagree. It is looked for in production's `run/slots`, the model server's
  `--slot-save-path`, whichever realm the site shows.
- Storage rows are `StoredFile{name, exists, mb, files, changed}`: one type
  covers both files and one-level folders (mail `new`+`cur`, model slots).
  `stateDir` masks the profile whichever slash config uses.
- The tasks sentence says **four** tasks, because the canary's site is the
  fourth (S36's addendum).
