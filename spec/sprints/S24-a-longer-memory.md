# S24 — a longer memory, and Granite's first diary

PI1. 2026-12-10, after S23.

## Why

The operator chose a bigger life for the reflection, up to about 3,000
tokens (2026-12-09), ordered so it caches. S20 showed the reflection,
reckoning and letter are where a life belongs.

## What was built

- **Recent days oldest first, anchored to the week.** The reflection now
  sees every diary entry since Monday of last week (at most
  `recent_entries`, now 60; at least 3, so a ghost waking after a long quiet
  still has its last words), oldest first. Newest first put each new entry
  directly after the digest and broke the cached prefix there every waking;
  a count window slid by one every waking and broke it at the first entry.
  Now a new entry is appended, and the window only moves when the week turns
  or the budget trims the oldest.
- **The budget is 3,500 prompt tokens** (`reflection.prompt_tokens`, was
  6,000, which Granite's 5,120 context capped at 4,352 anyway): ~3,000 of
  life plus today. The digest still covers the older days.
- The admin site still splits prompts stored under the old heading.
- Tests: `TestRecallWindowIsAnchoredToTheWeek`,
  `TestNextWakingExtendsThePrefix`. Mutations (newest-first trim, no
  anchor) each fail one.

## Found on the way: Granite's reflections were all refused

The first canary runs on Granite 4.1 refused every reflection attempt, and
production's next wake-up would have been Granite's first. Three causes:

1. **Markdown labels.** Granite writes `**note:**`, often with the text on
   the next line. `reflect.Parse` now accepts bold and heading labels, and
   a label alone on its line takes the next non-empty line. Only an empty
   field is continued, so MiniCPM's one-liners read as before. The weekly
   reckoning had the same blind spot and the same fix.
2. **A copied header.** Granite began its diary with an entry's own
   timestamp and byline, copied from the recent days, naming the wrong
   model and the wrong time. The parser strips a leading copied header;
   the diary writer adds the true one.
3. **Length.** Granite wrote 480-character notes against a 400 limit. The
   limits are now stated where the answer is asked for, after today, which
   costs nothing of the cached prefix.

`TestParseReadsMarkdownLabels`, `TestParseReckoningReadsMarkdownLabels`.

## Measured (canary, Granite 4.1, production server)

| run | prompt | from cache | read fresh | result |
|---|---|---|---|---|
| first, before the fixes | 1,890 | 3 | 1,887 | refused twice (format) |
| second, S24 order | 1,952 | 1,268 | 684 | refused twice (format) |
| after the fixes | 2,052 | 1,346 | 706 | **accepted, first attempt** |

Retries come back almost wholly from cache (1,889 of 1,890).

## To watch

- Granite's entry is a report ("Disk C: 85.2% used... prioritize winget
  upgrades") more than a diary. True and its own, but flatter than
  MiniCPM's. Worth reading a week before judging.
- The canary diary still holds older MiniCPM entries saying "I know this
  because I wrote it down"; with the line gone from the charter, they will
  age out of the window by the week's turn.
