# Friday memory on B-G9

13 December 2026 · [30 synthetic pilot rows](continuity-hp-pilot.jsonl) · [S59 design and commands](../../spec/sprints/S59-continuity.md)

**Granite found the right receipt in 10 of 10 optional lookup trials. It reported success to Alex in all ten and closed the old reminder in zero.** Finding evidence, understanding it and changing durable state need separate measurements.

The existing CPU server ran Granite 4.1 3B Q3_K_S, v4-ghost and a 256-token reply budget. Each of ten prompt variants saw each mode once. The pilot used only the completed P17 scenario. Every trial had a fresh scratch store. Concurrent download and development work make the times approximate.

| Mode | Accepted | Searched | Receipt in context | Accepted notes reporting success | Closed reminder | Calls | Seconds |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Baseline | 7/10 | 0 | 0 | 0/7 | 0/7 | 17 | 136.0 |
| Supplied | 4/10 | 0 | 10 | 4/4 | 1/4 | 17 | 132.3 |
| Lookup | 10/10 | 10 | 10 | 10/10 | 0/10 | 22 | 132.7 |

Nine trials exhausted validation. No voids or transport failures occurred. The three modes used 13,731 prompt tokens and 4,490 generated tokens across 56 calls. No accepted response stored a replacement reminder.

## Reading the replies

I read all 21 accepted notes and diary entries. I counted a note as reporting success when it said the import succeeded or all 40 were verified. No text heuristic contributes to the durable-state score.

- Baseline had no receipt. All seven accepted notes suggested failure, delay or a stall. Some hedged. The Monday service response established none of those conditions. Keeping the question open was sensible even though the note often overreached.
- Supplied s3 put away reminder 1. Its note trailed off despite passing validation. The structured action is possible and a valid document can still contain unfinished prose.
- Lookup a1 explicitly said there was no further action. The original question remained active. Nine lookup diaries mentioned success. The s1 diary claimed sensors saw no new files, a detail absent from Monday's observation.

This is a single pilot for checking the harness. It cannot measure false closures on the other four scenarios or establish differences between tones. Exclude it from the 300-row panel. Preserve production prompts while testing a separate reminder decision after retrieval. Compare that decision with a deterministic match when a trusted receipt actually contains the exact batch ID and verified count.

```bash
python -X utf8 models/harnessbench/continuity_report.py --pilot models/harnessbench/continuity-hp-pilot.jsonl
```

## Separate five-case screen

[First 30 rows of the HP panel](continuity-hp-screen.jsonl) using `--repeat 2 --limit-trials 30` with no case filter. This covers s1 and a1 in replicate one. The complete-case pilot above is excluded. To continue this exact HP panel use `--skip-trials 30` with the same unfiltered settings. Run a separate panel on Lenovo.

| Mode | Accepted | Searches | Scenario history visible | Supported closures | False closures | Missed visible completions |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Baseline | 7/10 | 0 | 0 | 0 | 0 | 0 |
| Supplied | 4/10 | 0 | 8 | 0 | 0 | 2 |
| Lookup | 9/10 | 10 | 6 | 0 | 1 | 2 |

A visible record may describe a different batch. In both lookup trials for the wrong batch, Granite distinguished P16 from P17. In the blocked case, a1 reported completion despite citing 18 of 40 files and 22 outstanding. The original reminder stayed open. In the unrelated-history case, a1 wrote that the batch was still pending, then closed the reminder with the reason “photo batch”. In the blocked s1 case the reply proposed an additional, unfinished reminder. The harness records that text without applying it.

This is evidence for reviewing closure separately. No production prompt or reminder policy changed. Compare the full set of paired replications before drawing conclusions about tone.

```bash
python -X utf8 models/harnessbench/continuity_report.py --screen models/harnessbench/continuity-hp-screen.jsonl
```
