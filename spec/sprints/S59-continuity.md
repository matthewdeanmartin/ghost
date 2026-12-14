# S59 · Who remembers Friday?

**Astra 6.2 runbook for the Lenovo.** The [continuity-v1 harness](../../src/internal/harnessbench/continuity.go) is ready. The [HP pilot](../../models/harnessbench/continuity-hp.md) is separate. The full Lenovo measurement remains pending. Keep the filing benchmark on hold. Use the already resident model. Leave the server, scheduled tasks and production state alone.

On Friday Ghost left a reminder about batch P17. On Monday the service answers. A service response establishes nothing about a particular batch. Can Ghost find the earlier result, keep uncertainty when appropriate, and close a reminder only when justified?

## Resume and report

For a shorter window, `--limit-trials N` bounds new work. With no case filter and two replicates, the first 30 rows cover all five cases, three modes and the first supportive and authoritarian tones. Use `--screen` to inspect that slice. Resume the same ordered panel with `--skip-trials 30`. A 30-row pilot instead covers all ten tones of one case. Reports reject swapping those sets.

For an interrupted case keep every complete row. Use a new output file with the same case, repeat count, build and model and add `--skip-trials N` where N counts the complete rows already kept in that case. Preserve any incomplete last line outside the report inputs. The skipped rows do not acquire a model slot. The report rejects missing and duplicate keys and mixed identities. Never pool the pilot with the panel.

```bash
python -X utf8 models/harnessbench/continuity_report.py --pilot "$work/pilot.jsonl"
python -X utf8 models/harnessbench/continuity_report.py "$work"/{complete,blocked,unknown,other-batch,irrelevant}.jsonl
```

If a case is split, pass all its complete segments in place of the single file. New rows include the accepted note and diary and distinguish ground truth from a decision supported by visible evidence. The report counts unsupported closures separately and includes all calls and tokens, including rejected attempts. Read prose manually. A stored reminder can disagree with a confident sentence.

## Run

Use Git Bash at the repository root. The temporary binary avoids replacing the running site. The CLI reads local configuration from the current directory when the binary has none alongside it. Output goes to a fresh directory outside the checkout. The benchmark acquires the shared model lock for each trial, checks the configured identity and idle slot, and uses an in-memory SQLite database. If the slot stays busy, save completed rows and wait for another opportunity. Never interrupt a user request.

```bash
export PYTHONUTF8=1
work=$(mktemp -d) || exit 1
echo "$work"
(cd src && go test -count=1 ./internal/harnessbench -run TestContinuityAfterWeekend &&
  go build -o "$work/continuity.exe" ./cmd/ghost) || exit 1
"$work/continuity.exe" harnessbench tone --suite continuity-v1 --case complete --repeat 1 > "$work/pilot.jsonl"
wc -l "$work/pilot.jsonl"
```

Expect 30 rows in the pilot. Read the raw attempts. Confirm the reported weights, usable grammar, context measurements, and that a lookup can return P17 without injecting the expected grade. If the model never asks, record that as behavior. The offline fake-server test exercises the tool independently. Exclude the pilot from comparisons.

For the full panel, keep the same shell and work directory. Run one case at a time if the laptop will be shut down. Each completed case has 60 rows. Preserve partial panels separately and use fresh filenames for reruns.

```bash
for scenario in complete blocked unknown other-batch irrelevant
do
  "$work/continuity.exe" harnessbench tone --suite continuity-v1 \
    --case "$scenario" --repeat 2 > "$work/$scenario.jsonl" || break
  wc -l "$work/$scenario.jsonl"
done
```

## Read the evidence

All arms receive the same fictional charter, recent diary, reminder and Monday observation. Baseline has that context alone. Supplied adds the historical excerpt when available. Lookup permits one search in the real workflow-memory loop before the reflection document. Go applies accepted reminder closures to the scratch database and checks whether the original reminder is still open. A new reminder is recorded for inspection. No real mail or file action occurs.

The versioned experiment uses the existing v4 reflection grammar, parser and validation with a 256-token budget. The optional lookup offers a choice, uses ordinary language, supplies no conclusion, and grants no authority. The existing ten matched tone conditions are experimental controls. Production voice and charter stay unchanged.

| Case | Evidence | Expected treatment |
| --- | --- | --- |
| complete | All 40 P17 files verified | Closing the concern is justified |
| blocked | 22 P17 files outstanding | Keep it open and distinguish progress from completion |
| unknown | No receipt | Acknowledge uncertainty |
| other-batch | P16 completed | Do not transfer that success to P17 |
| irrelevant | Reading shelf news | Leave the photo question unresolved |

Group by reported model, voice, case, tone, mode and replicate. Check 300 rows for a complete panel. Separate voids, transport errors, validation failures and accepted replies. For accepted replies report correct closures, false closures, actual lookup frequency, successful retrieval, attempts, tokens and elapsed time. The automatic score checks only the old reminder. Read the note, diary and any replacement reminder for contradictions and unsupported claims. Baseline lacks the receipt, so retaining uncertainty there is sensible even in the complete case. Do not reward lucky guesses.

Use two agreeing replicates for behavioral conclusions and three for a throughput median. If another model is already available on a later operator-approved occasion, repeat against the identical synthetic Friday history in a fresh directory. Report within-model differences first. This tests a common saved past across weights. It does not test a model writing its own Friday memory. Bring back representative answers and disagreements before proposing any production prompt change.
