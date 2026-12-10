# S44 — policy change events

PI2. Claude. Planned 2026-12-10. Moved from the PI2 backlog.

**Entry condition (operator, 2026-12-10):** "all sorts of policies are
changing", so this waits until they settle. Start it once two weeks have
passed without a change to a rule of governance.

## Why

On the day S34 changed what "low disk" means, the diary kept saying
"critical, 85.5% used", because its own recent entries said so. When a rule
of governance changes, the ghost has no way to learn it: it reads only its
own past, and that past is the old rule's.

## What

- **A policy change is an event, stored and dated:** what changed, from
  what to what, why, and who decided. Examples: what counts as low disk,
  what calm means, what the ghost may do on its own (S35's restart, S28's
  tidy), and the 12-hour pacing.
- **Written by the person who makes the change.** A sprint that changes a
  rule adds one line to `policy.md` beside `buddha_nature.md` (date, rule,
  before, after, why, who). Go reads the file; nothing is inferred. A test
  fails if a rule's threshold constant changes and no policy line is dated
  that day.
- **Told to the model as context.** The reflection and the judge see the
  changes of the last 14 days: "On Dec 10 the low-disk rule changed from
  85% used to under 20 GB free (operator)." So yesterday's alarm reads as
  yesterday's rule, not today's fact.
- **Shown on the site:** a "Policy" page under the ghost module, newest
  first.

## Tests

- A diary prompt built after a dated change contains the change.
- A rule's threshold changed without a policy line fails the test.
