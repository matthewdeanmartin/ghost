# S39 — the File system module

UI side quest ([index](UI-SIDE-QUEST.md)). **For Astra.** Needs S36.

## Why

The ghost now speaks about drive space in GB with a 30-day median rate
(S34), and moves files in Downloads on its own (S28). When it says "I
tidied Downloads" or "C: has 18 GB free", the laptop user should be able to see
what it means. Not a file manager.

## What to build

Pages under `/files`, sub-nav labels verbatim: `drives` · `downloads`.
`/files` redirects to `/files/drives`.

### 1. `/files/drives`

API `GET /api/v1/files/drives`:

```go
type DrivesPage struct {
    Drives []Drive `json:"drives"`
    WarnGB, CritGB, FillDays, JumpGB float64 // from config thresholds
}
type Drive struct {
    Mount          string  `json:"mount"`
    TotalGB, FreeGB float64
    Status         string  `json:"status"`   // "ok" | "low" | "critical"
    MedianGBPerDay *float64 `json:"medianGbPerDay"` // nil until 7 days of history
    Days           int     `json:"days"`
    DaysToFull     *float64 `json:"daysToFull"`
    DayGB          float64 `json:"dayGb"`    // change since yesterday, + is used
    Series         []SeriesPoint `json:"series"` // free GB, one point per day, 30 days
    Skipped        string  `json:"skipped,omitempty"` // why the ghost ignores it
}
```

- From the newest `disk` and `disk_growth` readings in the store (payload
  types in `src/internal/sensor/disk.go`, `diskgrowth.go`). Convert the
  growth's percentage-points to GB with the volume's total. Status uses
  the same thresholds as the rule `disk.low`.
- Series: free GB, the last reading of each UTC day, 30 days (the store
  already has a disk free series for the sensors page; add a GB one).
- Skipped volumes come from the disk payload's `skipped` map.

Page: heading `drives`, then the sentence verbatim:
`What the ghost measures about each drive. Low means under {WarnGB} GB free; above that it only speaks when a drive's ordinary day fills it within {FillDays} days, or once when a day takes {JumpGB} GB.`

One card per drive:
- title `{Mount}`, a status word `ok` / `low` / `critical`;
- `{FreeGB} GB free of {TotalGB} GB` and a bar;
- the rate line, one of, verbatim:
  - `Its median day over the last {Days} days adds {MedianGBPerDay} GB: full in about {DaysToFull} days.`
  - `Its median day over the last {Days} days adds nothing: it is not filling.`
  - `Not enough history for a rate yet ({Days} of 7 days).`
- `Since yesterday: {DayGB signed} GB`;
- the 30-day free-GB spark (reuse `g-spark`);
- a skipped drive shows only `{Mount}: not measured ({Skipped})`.

### 2. `/files/downloads`

API `GET /api/v1/files/downloads`:

```go
type DownloadsPage struct {
    Enabled  bool         `json:"enabled"`
    Dir      string       `json:"dir"`      // "%USERPROFILE%\Downloads" style
    Folders  []FolderCount `json:"folders"` // top level only
    Loose    int          `json:"loose"`    // files directly in Downloads
    Runs     []TidyRun    `json:"runs"`     // newest first, 30 days
}
type FolderCount struct { Name string; Files int; Capped bool }
type TidyRun struct {
    RunID, At string
    Moved, Undone int
    Folders []string
    Undo  string // "ghost tidy undo --run <id>"; "" when all undone
    Moves []MoveRow // first 200
}
type MoveRow struct { From, To string } // names relative to Downloads
```

- Folders: `os.ReadDir(Dir)` one level; for each subfolder, count its
  **direct** entries with `os.ReadDir`, **capped at 1000** (set `Capped`).
  Never recurse.
- Runs: from `file_move`, grouped by `run_id`; `Undone` counts rows of
  kind `undo` for the same files.
- Paths are shown **relative to Downloads**; the Downloads path itself
  with the profile prefix replaced by `%USERPROFILE%`.

Page: heading `downloads`, then verbatim:
`The ghost files loose downloads into topic folders once a day, inside Downloads only, never overwriting, at most three folders deep. Every run can be undone.`
If not enabled: `Tidying is off. Turn it on with tidy.enabled in config.local.json.`

Sections, headings verbatim:
- `Now` — `{Loose} loose file(s)`, then the folders as `{Name}: {Files}`
  (`{Files}+` when capped).
- `What the ghost moved` — one block per run: `{At local}: moved {Moved} file(s) into {Folders}`,
  the undo command in `<code>` (or `undone` when `Undo` is empty), and a
  collapsible list of the moves `{From} → {To}`. Empty:
  `Nothing moved in the last 30 days.`

## Tests

Go: drives from synthetic disk and growth readings (low, filling, not
filling, short history, skipped); downloads against a temp folder with
nested folders (assert no recursion past one level and the 1000 cap) and
synthetic `file_move` rows including an undo. UI spec: the three rate
sentences and empty states verbatim.

## Done when

`make check` passes; checked by hand against the real Downloads. This file
gains "What was built"; PROGRAM.md marks S39 built.

## What was built

Built by Claude, 2026-12-10. Differences from the spec:

- **No pointers** (the S37 no-nulls rule). `Drive.hasRate` is false until 7
  days of history. `daysToFull` is 0 when the drive is not filling.
  `skipped` is "" for a measured drive.
- `DrivesPage.space` carries the space scans, which moved here from the
  sensors page with the disk chart (S41). `takenAt` is the disk reading's
  time.
- The rate and the day's change are the growth sensor's percentage points
  times the volume's total. The series is free GB at the last reading of
  each UTC day.
- Folder counts read at most 1,100 names, in chunks of 100. A folder over
  1,000 shows `1000+`. A move whose path is outside Downloads shows only its
  base name. The moves listed per run are capped at 200, with
  `and N more` after them.
- New store queries: `PayloadsSince`, `MovesByRun`, `MovesOfRun`,
  `LatestPayloadAt`. `g-spark` moved to `shared/spark.ts` and takes `unit`
  and `label` inputs.
