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

Future extensions can inject termination between every durable effect, add a fall clock change and report the age of the oldest deferred task. Keep comparisons per eligible opportunity and check that an intentionally broken schedule still raises a warning.
