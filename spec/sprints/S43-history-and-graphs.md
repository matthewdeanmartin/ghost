# S43 — history and graphs

PI2. Built 2026-12-10.

## Why

The operator, 2026-12-10: "Making sense of these single points of data isn't
easy." Each sensor's page (S41) lists its last readings, one by one. It does
not show a trend: whether C: has been filling for a week, whether memory
commit climbs every afternoon, or whether the GPU's memory is always nearly
full or only when the model runs.

## What

- **One series per number, drawn from what is already stored.** Each reading
  keeps its payload, so the history is already there. A Go function per
  sensor reduces a payload to named numbers (`C: free GB`, `commit %`,
  `GPU MB used`), and an endpoint returns them over a window:
  `/api/v1/sensors/{name}/series?days=30`. Older payloads are read with
  `sensor.Revive`, as S41 does. A missing field contributes no point, and
  a recorded zero remains visible.
- **Bounded.** At most 2,000 readings a series, read with the existing
  indexed query. No new table until reading every payload proves too slow,
  which is measured, not assumed.
- **Order of work:** disk first (S39 draws 30 days for C: already; this
  makes it every drive), then memory commit, then GPU memory, then battery.
- **The graphs** are drawn in the browser from tokens only (`make
  ui-colours`): one line per series, with the warning threshold as a dashed
  line where a rule has one. Hovering a point gives its value and time,
  and a table view lists the same numbers. Follow the dataviz rules the
  spark component already uses.
- **Where:** on each sensor's page under "History", and on the Drives page
  for every drive.

## Not in this sprint

- Forecasting beyond the disk rate S34 computes.
- Graphs in letters. A letter stays text.

## Tests

- Each reducer gets a stored payload and returns the numbers named.
- The series endpoint caps its rows and its days, and returns `[]`, never
  `null`.
- The UI spec checks that the threshold line is drawn and that the table
  view lists every point.
