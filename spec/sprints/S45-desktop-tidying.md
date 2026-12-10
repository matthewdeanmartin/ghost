# S45 — desktop tidying

PI2. Planned 2026-12-10.

**Entry condition (operator):** "if I like how it works in a few weeks." It
starts once S28 (tidying Downloads) has run for a few weeks and the operator
says so. Until then this file only holds the plan.

## What

S28's method, applied to the Desktop:

- Moves only. Inside the Desktop only, at most 3 folders deep. It never
  overwrites and never deletes. Every move goes in the undo log, and
  `ghost tidy undo --run` puts it back.
- **Different from Downloads:** what sits on a Desktop is often there on
  purpose. Leave shortcuts (`.lnk`, `.url`) and anything changed in the
  last 14 days. Leave anything the operator has moved back after a tidy:
  an undo is a "no" that lasts.
- Before it acts on its own, the first runs only propose, so the operator
  sees what would move.
- The site's Files module gains a Desktop page, built like Downloads.

## Open, for the operator

- Is OneDrive's Desktop backup on? Then the Desktop is a synced folder, and
  moving files in it moves them in the cloud too.
