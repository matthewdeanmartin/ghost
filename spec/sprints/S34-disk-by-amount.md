# S34 — disk space by amount, and the early wake-up

PI2. 2026-12-10. Claude.

## Why

The operator, on a diary that called 67 GB free "low":

> "67GB isn't low, that's like an ocean of empty space ... This is like
> saying a mansion is small because it takes up only a small % of Texas.
> Space is 'low' depending on needs. If in ordinary web browsing the drive
> accumulates a little garbage every day ... we got 10 years of space."

And: "invent a concept of 'running a wake up early' so that waiting 24
hours doesn't become part of the development & production & smoketest
process."

## Decided (operator, 2026-12-10)

- **Floor 20 GB** (`disk_warn_free_gb`): under it a volume is low whatever
  its size; a Windows feature update needs about that. Critical under 5 GB.
- **Horizon 30 days** (`disk_fill_days`): above the floor, the ghost speaks
  only when the drive fills within 30 days at its ordinary rate (critical
  within 7).
- **Rate: the 30-day median daily change.** One install is one day in
  thirty and barely moves a median. A projection needs 7 days.
- **A big day** (`disk_jump_gb`, 20 GB): said once, calmly, at info:
  `C: lost 23 GB since yesterday; 44 GB left, plenty.`

## What was built

- `sensor/disk.go`, `diskusage.go`: thresholds in GB; the percentages are
  gone from config (`disk_warn_free_pct`, `disk_critical_free_pct`).
- `sensor/diskgrowth.go`: reads up to 35 days of readings, takes the last
  per UTC day, and records `median_pct_per_day`, `days` and `day_pct`;
  `days_to_full` comes from the median, and only from a week or more.
- `expert/rules.go`: `disk.low` (floor, in GB, no percentages in its
  words), `disk.filling` (horizon), `disk.jump` (new). The perception
  briefs say "C: 67 GB free of 463 GB".
- **`ghost run --once --early`**: the daily tidy, the daily quiet jobs, the
  daily backup push and the weekly reckoning run now. Declines,
  rejections, the suggestion cooldown, expiries and the disk-scan budget
  still hold, and a busy model still holds the quiet jobs back.
- Tests: 67 GB of 463 is not low (`TestSixtySevenGBIsNotLow`); one 50 GB
  day in a month of creep projects years, not days; a week is the minimum;
  filling, critical, beyond the horizon; the jump and just under it;
  `--early` runs a job that ran an hour ago and not when the model is busy.
  Mutations: mean for median fails the big-day test; `paced` without
  `Early` fails the early test.
