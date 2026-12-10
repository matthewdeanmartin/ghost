# S41 — the Observability module

UI side quest ([index](UI-SIDE-QUEST.md)). **For Astra.** Needs S36.

## Why

The operator: "making sense of these single points of data isn't easy."
History and graphs are on the roadmap. This sprint lays the ground: every
sensor gets a page showing what it read recently, so a person can see a
series before anyone draws a graph of it.

## What to build

Pages under `/observe`, sub-nav labels verbatim: `findings` · `sensors`.
(History and graphs come later, on the roadmap.)

### 1. `/observe/sensors` (the existing SensorsPage)

- Each sensor's name becomes a link to `/observe/sensors/{name}`.
- Move the disk-free chart and the space scans off this page: they belong
  to `/files/drives` (S39). If S39 is not built yet, leave them.
- Add the sentence under the heading, verbatim:
  `Every sensor the ghost reads, whether its last reading worked, and how often it fails.`

### 2. `/observe/sensors/:name` (new)

API `GET /api/v1/sensors/{name}?n=30` (n at most 200):

```go
type SensorDetail struct {
    Name     string         `json:"name"`
    Tier     string         `json:"tier"`
    Rules    []RuleInfo     `json:"rules"`    // the expert rules that speak for it
    Readings []ReadingRow   `json:"readings"` // newest first
    Findings []Finding      `json:"findings"` // its last 20 findings
}
type RuleInfo struct { ID, Knows string }
type ReadingRow struct {
    ID      int64  `json:"id"`
    RunID   string `json:"runId"`
    TakenAt string `json:"takenAt"`
    OK      bool   `json:"ok"`
    Severity string `json:"severity"`
    Summary string `json:"summary"` // expert.Brief of the payload
    Payload string `json:"payload"` // flattened key: value lines, not JSON
}
```

- `Rules` from `expert.Rules` where `Speaks == name` (export what is
  needed from `src/internal/expert`; do not duplicate the list).
- `Summary` is the one-line brief the rules' context already uses for the
  perception prompt (`expert/context.go`); export it as `expert.Brief`.
- `Payload` is the payload flattened as `ghost/judge.go`'s `flatten` does
  (move it to a shared package if needed). **Never raw JSON** (DESIGN.md:
  "The human reads what the bot reads: no JSON").
- An unknown name is 404.

Page: heading `{name}`, then sections, headings verbatim:
- `How the ghost reads it` — `tier {tier}`, and each rule as `{ID}: {Knows}`.
  No rules: `No rule speaks for this sensor: when it is interesting, a small model judges it.`
- `Recent readings` — a table `when` · `ok` · `severity` · `summary`, a row
  expanding to the flattened payload. Empty: `No readings yet.`
- `Its findings` — as on the findings page, filtered. Empty: `It has never produced a finding.`

### 3. `/observe/findings`

The existing FindingsPage; each finding's sensor name links to its sensor page.

### 4. The roadmap

In `spec/PROGRAM.md`, PI2 backlog, add verbatim:

```
- **History and graphs (operator, 2026-12-10).** "Making sense of these
  single points of data isn't easy." Per-sensor series over weeks, drawn
  from the readings S41's sensor pages already list. Disk is first
  (S39 draws 30 days); memory commit and GPU memory next.
```

## Tests

Go: the detail endpoint for a sensor with rules (disk), one without, and an
unknown name; `n` capped at 200; payload is flattened, never JSON. UI spec:
the empty states verbatim; a sensor link goes to its page.

## Done when

`make check` passes; checked by hand. This file gains "What was built";
PROGRAM.md marks S41 built.

## What was built

Built by Claude, 2026-12-10. Differences from the spec:

- `flatten` moved to `internal/flat` (`Flatten`, `Fence`), and the ghost
  calls it there. `expert.Brief(reading)` and `expert.RulesFor(name)` are
  exported; the rule list is not duplicated.
- A reading's severity is **re-graded by today's classifier**
  (`sensor.Revive`). The store keeps payloads, not verdicts, and today's
  rule is the one worth reading against. `n` over 200 is clamped to 200.
- A name is known if it is a registered sensor **or** has readings, so a
  sensor retired from the registry still shows its history.
- The sensors page lost its disk chart and space scans to `/files/drives`.
  `SensorsPage` is now `{sensors}` only.
- The roadmap entry is in PROGRAM.md's PI2 backlog, verbatim.
