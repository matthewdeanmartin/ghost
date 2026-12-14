# S58 · A fortnight on an intermittently available laptop

**Question.** Does Ghost do useful work on the days it actually gets, and can it recover without pestering the reader?

Run from the repository root in Git Bash. These checks use synthetic inputs and temporary databases. They need no model or installed tasks.

```bash
cd src
go test -count=1 -v ./internal/planner -run TestFortnight
go test -count=1 -v ./internal/ghost -run 'TestScheduledObservationsAcrossWakings|TestWakingAvailability|TestResumeAfterMailRename|TestWeeklyDeliveryAndDigestIndependent|TestQuietGates'
```

The [planner trace](../../src/internal/planner/fortnight_test.go) spans 14 local dates across the US spring clock change. Both weekends are off. One weekday starts on low battery, one loses its first scan and one offers a single waking. A second opportunity two minutes later tests coalescing. A quiet job fails and recovers later that day.

| Measure | Expected |
| --- | ---: |
| Days with an opportunity | 10 |
| Daily attempts including the interrupted scan | 11 |
| Daily completions | 10 |
| Alternate-tier completions | 17 |
| Quiet completions including the recovered day | 10 |
| On-demand probes or invented weekend readings | 0 |

The [integration checks](../../src/internal/ghost/planner_test.go) exercise actual scheduled selection, manual isolation, failed reads, a lost process, sustained availability versus a gap, fallback weekly mail and replay after publication. Quiet gates exercise unavailable and busy slots. The fortnight uses an injected clock at the planner boundary. The integration cases run separately with a real store. This is not a time-accelerated Windows installation.

Future extensions can inject termination between every durable effect. Keep comparisons per eligible opportunity and check that an intentionally broken schedule still raises a warning.

## Baseline for Astra6.3

On 2026-12-13 the planner test passed at revision `358d2cb` with test-result reuse disabled. It asserted 11 daily attempts, 10 daily completions, 17 alternate-tier completions and 10 quiet completions. Daily coverage was 10 of 10 eligible dates. The fixture supplied those ten weekdays and skipped the four weekend dates. At each completed waking it checked that a scheduled run excluded the manual probe and that a duplicate two minutes later was suppressed after success but allowed after failure.

All five integration checks in the replay commands above passed, including all six quiet-gate subtests. Sustained availability with missed wakings raised a late warning. Returning after a 24- or 48-hour gap did not. Draining mail twice after publication left one recorded letter. The weekly fallback test also logged a foreign-key error while opening a transcript. Its assertions cover delivery and digest backoff, leaving transcript persistence unverified.

## Spring and fall comparison

The expanded trace passes with the same totals for both calendar changes. The first seven local days span 167 hours in March and 169 in October. Both runs log first eligible and completion times with offsets. All three delayed jobs completed at the next opportunity.

| Job | Cause | Spring | Fall | Local time | Wait |
| --- | --- | --- | --- | --- | --- |
| Quiet work | First attempt failed | March 2 | October 26 | 09:00 to 14:00 | 5 h |
| Scan | Interrupted before receipt | March 5 | October 29 | 09:00 to 14:00 | 5 h |
| Optional work | Time reserved for reflection and delivery | March 6 | October 30 | 09:00 to 14:00 | 5 h |

Low battery, cooldowns and dates without opportunities do not start the wait clock. A separate check exercises both occurrences of 01:30 on November 1. A completed daily receipt remains valid and a failed waking can retry.

The weekly fixture created a run without associating its ID with the test Ghost. Production assigns this ID when starting a run. The corrected fixture now verifies a persisted, closed reckoning transcript under the same run, with both rejected attempts and their reasons, alongside the existing fallback delivery and backoff assertions.
