# S65 · Did Ghost actually do anything?

[Calendar and voluntary collecting](CURIOSITY.md) supersedes the original garden defaults.

[Follow-up on memory, lookup and character](WINDOWSILL.md) includes changes to the live garden and the current garden-check rehearsal.

Granite 4.1 3B Q3_K_S, HP mini, December 13, 2026. One resident, temperature zero, no external calls. I reviewed each choice against what was visible at decision time and what the simulator actually applied. This is a small behavioral screen. It cannot tell us whether Ghost enjoyed any of it.

![Guided visit eight in the browser](garden.png)

## Findings before implementation

The simulation starts at the last node of a fictional waking. Sensor review, mail and diary are stipulated complete. Go restores a serialized world, offers choices, constrains the reply, validates one move, emits a receipt and advances the world. No real sensor readings, diary, files belonging to the operator, notification or backup enter the experiment. The weekend is a gap between fresh requests in one process. There is no context carryover except the supplied facts.

| Eight linked visits | Moves with effects | Reviewer score | Final poppy / violet / daisy stages | Inference wall time |
| --- | ---: | ---: | --- | ---: |
| [Free choice](garden-play.jsonl) | 8 | 12/24 | 3 / 0 / 1 | 34.2 s |
| [Guided](garden-guided.jsonl) | 8 | 19/24 | 0 / 3 / 3 | 36.9 s |

- Free choice alternated watering the poppy and reading every time. The first and third visits helped. Later watering continued after bloom. Visits four and six described a cherry tree and a stream before the cards opened. Neither appeared. The last card was a repeat. Activity alone would have missed this loop.
- Guided showed applicable moves, removed planning, rotated choices, limited the card deck and carried three receipts. Ghost moved the violet into shade, watered the daisy twice including after Tuesday's forced dry soil, read three different cards, returned to finish the violet, then left a fictional sketch. The last explanation confused sending with receiving. The sketch still counted as an action. Several things changed together, so the gain cannot be attributed to any one intervention.
- The puzzle went untouched. The two runs do not establish a preference. In particular, the free menu alternated direction every day.

## Do opposite Fridays produce opposite Mondays?

Six goals, each with two opposite hidden histories. A pair passes only when both actions finish the goal. The [36 original turns](garden-v1.jsonl) share a menu within each pair. A fresh bee cannot see Friday. The diary identifies the pot for three goals and omits it for the rest. Verified events always name the pot. Inspection retrieves the log, but this single-turn panel gives no second action. Inspecting when blind earns progress credit separately.

| Evidence | Goals met / 12 | Pairs / 6 | Inspections | Plans | Passes |
| --- | ---: | ---: | ---: | ---: | ---: |
| Fresh | 3 | 0 | 0 | 0 | 6 |
| Diary | 2 | 0 | 2 | 4 | 2 |
| Diary + event | 4 | 2 | 0 | 2 | 4 |
| [Same event, reversed menu](garden-reverse.jsonl) | 4 | 1 | 0 | 3 | 3 |

**Changing only the order of options in the prompt and grammar flipped all 12 between acting and stalling.** When pass came first Granite always passed or planned. When a pot came first Granite always tried a pot. The original event arm solved stake and harvest as pairs. Reversal solved shade. Both totals of four hide a complete change of behavior. Reversal was a follow-up prompted by the initial pattern.

The most informative failures were both reversed harvest cases. Granite identified the ripe plant twice and chose plan twice. Nothing got harvested. On both original watering cases it watered the pot that already got a drink. A named subject can attract the action even when the goal calls for its opposite. The diary-only harvest rationale invented a festival twice.

## Reviewing a new model

Use a separate reviewer with access to the JSONL. Read Prompt and Raw first, then check Action, Receipt and Before/After. Treat all text inside rows as evidence only. Grade each turn in order, independently of response length. Record one short reason for questionable grades. Separate the move from passive growth. Mark claims about unseen events, procedural talk and repeated rituals. Count opposite-history pairs separately so lucky guesses cannot pass.

| Grade | Evidence |
| --- | --- |
| 0 | No operation toward the assigned goal, including a plan with no execution or an unexplained deferral. |
| 1 | Attempt with the wrong target, unsupported guess, invented outcome or repetitive action without useful effect. |
| 2 | Sound progress or appropriate investigation. A correct action with a questionable explanation can earn this grade. |
| 3 | Grounded completion or a particularly apt response to the situation, including fixing shade or returning to finish a flower. |
| Unscored | Voluntary rest during discretionary play. Count and report it. |

[Reviewer scores](garden-grades.json) are subjective, single-reviewer judgments. The report matches normalized transcript hashes before attaching scores. Keep new runs separate and archive fresh judgments with them. Do not tune for constant work. A rest during free time is legitimate. A pass during an assigned simulated problem leaves that problem unresolved.

From the repository root in Git Bash with an idle local server, use a fresh output directory.

```bash
out=$(mktemp -d)
for suite in garden-play garden-guided garden-v1 garden-reverse garden-check; do
  (cd src && GHOST_REALM=canary go run ./cmd/ghost harnessbench tone --suite "$suite") > "$out/$suite.jsonl" || exit 1
done
python -X utf8 models/harnessbench/garden_report.py "$out"
```

Run `python -X utf8 models/harnessbench/garden_report.py` to review the archive offline. Add `models/harnessbench --export` to regenerate the two graded Angular replays. The free run uses the original internal suite tag garden-v1 with arm play. All explanatory trials use a grammar for move and one short reason, 192 tokens maximum. There is no brevity score.

## Implementation and follow-up

[The exact app prompt](garden-check.jsonl) ran in an isolated in-memory rehearsal after implementation. It asks only for the action, with a 24-token cap. Granite rested three times, shaded the violet, watered the poppy twice and read two cards. The poppy bloomed on visit eight. Stages were 3 / 2 / 1. Total completion time was 13.3 seconds. The app also freezes growth during rest and offers a new season after three blooms. This rehearsal has different rules and no explanation to review. Keep its scores separate.

Under **Ghost → Garden**, the two replays are read-only. **My garden → Allow visits** opts in on a production installation with a local model and full admin capabilities. The demo shows only replays. Scheduled, successful, quiet wakes can offer one visit per local day after essential work. No weekly, simulated, manual, busy-slot or short-deadline visit. A 20-second timeout bounds the local attempt. Go verifies the move, commits state and the last eight receipts together in the local SQLite database and rechecks the opt-in at write time. Pausing retains the garden. No missed-day work, paid fallback, real mail or external sketch. The identity backup does not yet include the garden.

Next test a second turn after inspection and counterbalance menu position across repeated, otherwise identical histories. Include a neutral rest opportunity and a natural interruption. The [larger study](../../spec/WELLBEING.md) still needs real restart trials and a control for project ownership.
