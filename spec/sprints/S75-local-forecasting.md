# S75 · Will the next backup fit?

PI3 · Proposed · Self-hosted forecasting service

> I have 46 GB free. The last three backups needed 18 to 23 GB each.
> At this week's pace I expect to have about 39 GB on Friday. The backup
> will probably fit, but it could leave me below my 20 GB warning line.

That is a fictional answer worth testing. “Will it fit?” and “Will I have
room to work afterwards?” are different questions. Ask which volume takes
the writes, when the job runs and how much temporary space it needs. If
Ghost only knows the first of those, show the free-space outlook alone.

## Start with a question we can grade

Predict the last observed free space on each local day, one, seven and
thirty days ahead, for one fixed volume. Also predict whether any daily
observation will fall below the configured warning line within each
horizon. A daily sample cannot rule out a brief shortage between readings.

Reuse [S43 history](S43-history-and-graphs.md) and keep
[S34's median rate](S34-disk-by-amount.md) in charge of today's letters.
The [existing sensor](../../src/internal/sensor/diskgrowth.go) estimates
time to full from percentage changes. Convert its rate using the capacity
known at prediction time when comparing free GB. Keep time to full and
time to warning separate.

## One local request, four estimates

Go assembles a bounded series from real readings. Preserve timestamps,
units, time zone, volume identity, capacity and gaps. Keep a measured zero.
End the series on a resize or volume replacement. A reused drive letter
alone cannot establish continuity. Require at least seven daily changes
for a trend and report insufficient history for longer horizons until
there is enough held-out evidence to evaluate them.

| Candidate | Information available at the cutoff | Question |
|---|---|---|
| Last value | Most recent reading | Does extrapolating help at all? |
| S34 | Median daily change over the trailing 30 days | Does a steady leak explain the data? |
| [Chronos](https://github.com/amazon-science/chronos-forecasting) | Regular daily history with missing values handled explicitly | Can a recurring fill-and-clean cycle improve the forecast? |
| [TabPFN](https://github.com/PriorLabs/TabPFN-Time-Series) | One row per origin and horizon with lags, rolling changes, weekday and known job schedules | Does knowing when work happens improve the forecast? |

Start with the smallest practical local checkpoints. Run a private,
offline worker on demand, one candidate at a time. Pin versions and check
weight terms before installation. Disable remote inference. The worker
gets numeric series and calendar flags, no paths, chat, diary or database
access. Go owns the deadline, memory limit and fallback. A failed specialist
must leave an ordinary waking and its existing warnings intact.

Return the cutoff, horizon, median, lower and upper estimates where
supported, units, method, version, elapsed time and any reason to abstain.
Reject crossed quantiles, impossible capacities and stale replies. Estimate
crossing risk from complete forecast paths or a separately evaluated event
predictor. A single day's lower bound cannot give a week's crossing odds.

## Conventional metrics earn their place

Add one application at a time. For backup jobs, record bytes written,
peak scratch bytes, duration, outcome and destination. For a local service
try request counts, error counts, queue depth and latency with sample count.
Compute rates across valid counter intervals only. A restart breaks the
interval. No requests means no latency observation.

Compare forecasts with and without those inputs. Never use the eventual
size of Friday's backup to predict Friday. When asking about an extra job,
subtract its incremental peak only if the baseline excludes it. Label that
answer a scenario. A routine backup already in the forecast counts once.

Later trials could estimate memory commit during a build, battery runway
during an unplugged session or the time a growing queue will take to drain.
Give each its own sampling cadence and baseline. Daily disk observations
cannot tell us what happens halfway through a ten-minute build.

## How Ghost learns whether to trust it

1. Replay synthetic traces for steady growth, weekly cleanup, one large
   install, a missed week, counter reset, disk swap and sudden recovery.
   At each cutoff hide everything later, including labels still in flight.
   Changing future readings must leave the saved prediction unchanged.
2. Run in canary without mail. Save predictions before the outcome arrives.
   Score identical dates per horizon. Show absolute error in GB, coverage
   and width of the proposed 80% interval, missed crossings, false alarms,
   warning lead time and abstentions. Mark unobserved outcomes unknown.
3. Compare cold start, peak memory, CPU time and waking delay on each
   machine. Follow the [benchmark runbook](../../models/MACHINES.md#before-and-after-a-local-benchmark)
   for isolated trials. Measure desktop impact separately before deployment.
4. On History, extend the observed line with a dashed estimate and shaded
   range. Show the same figures in a table, including yesterday's forecast
   beside what happened. Let the operator inspect the evidence for a miss.

**Done** when a replay, a canary scorecard and a worker-outage test are
repeatable. Recommend a specialist per horizon only if it beats both simple
baselines on held-out error without more missed crossings or false alarms
and fits the machine's measured budget. Show sample counts. With no actual
crossings, leave warning quality undecided. Keeping the rule is a valid
result. Any change to mail policy needs a separate review.

Next, let [the curator](S76-pdf-curator.md#could-i-rebuild-the-index-this-weekend)
bring a manual's stated requirements to the same calculation.
