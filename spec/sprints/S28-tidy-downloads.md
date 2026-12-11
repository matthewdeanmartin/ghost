# S28 — tidying Downloads

**Retired.** The extension sorter has been removed. The instructions below describe the historical implementation. Existing moves can still be undone from the Files pages.


PI2. Planned 2026-12-10. **Built by Astra** from this spec. Written by Claude.

## For the builder: read this first

- Read `AGENTS.md`, `CONTRIBUTING.md` and `DESIGN.md` before writing code.
  The three rules most often broken are in AGENTS.md: **no co-author or
  attribution trailers on commits, ever**; **this repo is public** (no host
  names, user paths, mail addresses; run the grep in CONTRIBUTING.md before
  each commit); **no model output reaches a shell or a file path**.
- **Every string a person reads is given below, verbatim.** Use them
  exactly. If one does not fit, stop and ask.
- Go standard library only (`syscall` is stdlib). `make check` must pass.
  Every test listed is required, and every guard gets a mutation check:
  break it by hand, confirm a test fails, restore it.
- **Tests never touch a real Downloads folder.** They use `t.TempDir()`.
  A live check is a canary run (`ghost.exe run --once`, no `--prod`) with
  `tidy.dir` pointing at a scratch folder **you created and filled**, never
  at the operator's Downloads.

## Why

> "Let the bot move things around with unit tests to check for overwriting
> or escaping the downloads folder. The bot literally can't f*k it up because
> I can search folders if they don't help me find them by taxonomy. Enforce
> limit of depth of 3."

Since S7 the quiet-time job `inbox_curation` (`internal/quiet/inbox.go`)
*proposes* a topical arrangement of Downloads (`installers/`, `archives/`,
`documents/`, ...) and nothing carries it out. And it only runs on a calm
day, which this laptop has not had. The operator now wants the ghost to do
the moves itself. Desktop comes later, "if I like how it works in a few
weeks": this sprint touches **Downloads only**.

Moves are autonomous, so the safety is in code and tests, not approval:
nothing leaves Downloads, nothing is overwritten, nothing is deleted,
nothing goes deeper than three folders, and every move can be undone.

## What to build

### 1. Config

A new section in `internal/config` (values in `config.local.json`):

```go
// Tidy moves loose files in Downloads into topic folders (S28). Autonomous:
// the guarantees are in internal/tidy and its tests.
Tidy struct {
    Enabled bool   `json:"enabled"`
    // Dir is the Downloads folder. Absolute. Its last element must be
    // "Downloads" (any case): this sprint tidies Downloads and nothing else.
    Dir string `json:"dir"`
    // MinAgeHours: a file modified more recently is left alone (it may be
    // in use, or the operator may be about to open it).
    MinAgeHours int `json:"min_age_hours"`
    // MaxMoves per day.
    MaxMoves int `json:"max_moves"`
} `json:"tidy"`
```

Defaults: `Enabled false`, `Dir ""`, `MinAgeHours 24`, `MaxMoves 200`.
`Validate` refuses: `Enabled` with an empty or relative `Dir`; a `Dir` whose
base name is not `Downloads`; `MinAgeHours < 1`; `MaxMoves < 1`.

### 2. Package `internal/tidy`

The planner is the existing one: `quiet.Inbox{Dirs: []string{Dir}}`'s
`Run` returns `[]quiet.Move` (top-level files of Downloads into one-level
topic folders, collisions already skipped, topics with one file skipped).
Do not change `internal/quiet`. `internal/tidy` checks and applies.

```go
// Outcome is what happened to one planned move.
type Outcome struct {
    From, To string
    Done     bool
    Why      string // when not done: one of the reasons below, verbatim
}

// Apply checks every move against root and performs those that pass,
// at most max, using move (nil means the real no-overwrite move).
func Apply(root string, moves []quiet.Move, now time.Time, minAge time.Duration,
    max int, move func(from, to string) error) []Outcome
```

**Checks, in this order. A move that fails one is not performed, and its
`Why` is the reason given here, verbatim:**

1. `root` is made absolute, cleaned, and symlink-resolved once
   (`filepath.EvalSymlinks`). If that fails, nothing is done:
   every outcome `Why` = `the Downloads folder could not be resolved`.
2. `From`, cleaned, must sit **directly** in root (its parent is root):
   `not a file directly in Downloads`.
3. `From` must be a regular file by `os.Lstat` (not a folder, not a
   symlink, not a junction, not a device): `not a plain file`.
4. Name rules: names starting with `.` or `~$`, ending (any case) with
   `.crdownload`, `.part`, `.partial`, `.download` or `.tmp`, and the names
   `desktop.ini` and `thumbs.db`: `a partial download or a system file`.
5. Modified less than `minAge` before `now`: `changed too recently`.
6. `To`, cleaned and made absolute, must be inside root:
   `filepath.Rel(root, To)` must succeed, must not be `.`, must not start
   with `..`, must not be absolute: `would leave Downloads`.
7. Depth: the number of **folders** between root and the file, that is
   `len(strings.Split(rel, string(filepath.Separator))) - 1`, must be
   1, 2 or 3: `deeper than three folders` (and 0 is
   `would leave the file where it is`).
8. Every folder between root and `To` that already exists must be a real
   folder by `os.Lstat` (not a symlink or junction, which could point
   outside): `a folder on the way is a link`.
9. `To` must not exist (`os.Lstat`): `something is already there`.
   (The move itself also refuses to overwrite: check 9 is for a clear
   reason, the move is for the race.)
10. After `max` moves are done, the rest: `today's limit reached`.

Then: create the missing folders with `os.MkdirAll(dir, 0o755)` (only
after checks 6-8 pass for that exact path), and call `move(From, To)`.
Its error, if any, becomes `Why` = `the move failed: {err}`.

**The real move never overwrites.** In `move_windows.go`, use
`syscall.MoveFile` (Windows' `MoveFileW`, which fails when the destination
exists; note that Go's `os.Rename` on Windows *replaces* an existing file,
so it must not be used). In `move_other.go` (build tag `!windows`), return
an error `tidy runs on Windows only`.

**No deletion, ever.** Copy `internal/quiet/quiet_nodelete_test.go` to
`internal/tidy/tidy_nodelete_test.go`, adapted to this package, so the
build fails on any `os.Remove`, `os.RemoveAll`, `os.Truncate` or
`syscall.DeleteFile` in `internal/tidy`.

### 3. The record and undo

- Table `file_move` (in `store/schema.sql`, append-only by trigger like the
  other record tables): `id, run_id, from_path, to_path, moved_at, kind`
  where `kind` is `move` or `undo`. One row per **performed** move, written
  right after it succeeds.
- If writing the row fails, move the file straight back (same no-overwrite
  move, To to From) and stop the run's tidying. A move that is not recorded
  cannot be undone, so it must not stand.
- CLI: `ghost tidy undo --run RUN_ID`. Reads that run's `move` rows, newest
  first, moves each file back with the same no-overwrite move, records a
  `kind = undo` row per file, and prints one line per file, verbatim:
  - `put back: {from}`
  - `left: {to} ({reason})` where reason is `it is no longer there` or
    `something is already at {from}` or `the move failed: {err}`.
  It runs against **production** state only with `--prod`, like every
  other command (read `cmd/ghost/main.go` for how `--prod` is handled).

### 4. When it runs

- In `ghost.Run`, after the letter's findings are assembled and before the
  reflection, **not** behind the calm-day gate: at most once per 24 hours
  (the last run's time is the newest `file_move` row, or a marker in
  `$GHOST_STATE/run/tidy.json`), never in simulated (replay) runs, only
  when `tidy.enabled`.
- The allowlist gains, in `internal/runbook/actions.go`:

```go
"tidy_downloads": {
    Summary:     "move loose files in Downloads into topic folders, inside Downloads only",
    Reversible:  true,
    Elevated:    false,
    Implemented: true,
    Note: "Autonomous by the operator's decision (2026-12-10): 'the bot literally " +
        "can't f*k it up because I can search folders'. Never leaves Downloads, " +
        "never overwrites, never deletes, at most three folders deep, every move " +
        "recorded and undoable with 'ghost tidy undo --run'.",
},
```

  and the run checks `runbook.MayBeAutonomous("tidy_downloads")` before
  doing anything.

### 5. What the letter says

Only when at least one file moved, one part, verbatim:

```
I tidied Downloads: moved {N} file(s) into {folders, comma-separated, sorted}.
To put them back: ghost tidy undo --run {run_id}
```

If any outcome was refused by checks 2, 3, 6, 7 or 8 (those mean the plan
was wrong, which should not happen), add, verbatim:

```
{K} planned move(s) were refused by the safety checks; the run's log lists them.
```

and log each one. Checks 4, 5, 9 and 10 are ordinary and are not mentioned.

## Tests (all required)

In `internal/tidy`, against `t.TempDir()` folders named `Downloads`:

- A plain move into a topic folder works, and the folder is created.
- **Escape:** `To` of `../x`, an absolute path elsewhere, a path through
  a folder named `..`, and a `To` whose topic folder is a **junction or
  symlink pointing outside** root (create one with `os.Symlink`; skip that
  case with `t.Skip` if the OS refuses to create it): all refused, the
  outside location untouched.
- **Overwrite:** `To` exists: refused by check 9 and the existing file is
  byte-for-byte unchanged. And the real `move` itself, called directly with
  an existing destination, returns an error and changes neither file
  (this is the test that proves `os.Rename` was not used).
- **Depth:** 1, 2 and 3 folders allowed; 4 refused; 0 refused.
- `From` not directly in root, `From` a folder, `From` a symlink: refused.
- Partial downloads and system names: refused; a file modified an hour ago
  with `minAge` 24 h: refused.
- The limit: with `max` 2 and 3 valid moves, two done, one
  `today's limit reached`.
- Undo: moves, then undo, restores every file to its original path; undo
  where the original path is now occupied leaves the file and says so.
- Record failure: a `move` that succeeds and a record write that fails puts
  the file back.
- The no-delete test.
- `config`: `Dir` not ending in `Downloads`, relative `Dir`, `Enabled` with
  empty `Dir`: each refused.
- Mutation checks, at least: check 6 (escape), check 7 (depth), check 8
  (links on the way), check 9 (exists), and replacing the real move with
  `os.Rename`.

## Done when

- `make check` passes; every test exists and was seen to fail under its
  mutation.
- A canary run with `tidy.dir` at a scratch `...\Downloads` folder you made
  (old files: set their times with `os.Chtimes` in a small script, or wait)
  moves them, writes the letter part, and `ghost tidy undo --run` puts them
  all back.
- This spec gains a "What was built" section; `spec/PROGRAM.md` marks S28
  built. The operator turns it on for the real Downloads.

## Not in this sprint

Desktop. Recursing into subfolders the operator made. Deleting anything,
including old installers. A finer taxonomy (the depth limit leaves room
for one later).

## What was built

The opt-in daily job uses the existing Downloads planner and journals successful moves. Windows holds the destination folders open through the no-overwrite move and record write. Undo takes the shared run lock and journals each reversal. A scratch canary moved two PDFs, reported both in its letter and restored both original paths and contents through the CLI. Its database contained zero Immich readings with Immich unset. The directory junction test ran on this laptop. Creating a symbolic link required a privilege the test process did not have.
