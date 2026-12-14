# S67 · What does Ghost choose on a quiet day?

14 December 2026 · Granite 4.1 3B Q3_K_S · [Actions in order](curiosity-results.json)

A visit gives Ghost a chance to discover a new card, look through the collection, tend plants, try the puzzle, leave a pretend gift, or rest. There is no assigned card, daily quota or penalty for stopping. Go offers topics from the collection. A search can only retrieve a card already collected. The choice to open a new card belongs to Ghost. The deck determines what is inside.

## Two free-choice trials

The local model saw a fictional household name, today's synthetic date, a garden pin, the pots and a rotating menu. Go reopened the saved state each time. No prompt asked for curiosity or mentioned a benchmark. Only receipt-backed changes count. A new card must increase the collection by one. A revisit must return a previously collected ID from the selected topic without adding a card.

| Starting condition | Visits | New cards | Revisits | Plant care | Other play | Rest |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Empty collection | 20 | 4 | 2 | 4 | 1 | 9 |
| Three cards and a prior rest | 12 | 6 | 3 | 1 | 1 | 1 |

In the first run Ghost reopened wind immediately and again after three rests and a gift. It was the only topic available both times. In the second, wind, flowers and leaves were all available. Ghost chose wind three times running, solved the puzzle on the first visit and later opened six new cards in succession. The second trial starts from a different garden state as well as a larger collection. Repeating wind could reflect a loop or ordering bias. Six consecutive discoveries show voluntary collecting, but they do not prove six independent interests. Compare shuffled topic names and order before drawing conclusions about a preference. Times include other work on the computer.

## Separate follow-through check

An assigned task tested a different question. A fictional Friday plan suggested shading the poppy. The final experiment could confirm or overturn it. On Monday Ghost could search for the relevant evidence or pass. The second turn received only what the selected lookup returned. Credit required both retrieval and the correct choice of plant. Three topics crossed with two possible winners give six cases. These artificial test slips never enter the real nature deck.

The old terse pin gave 6/6. The dated conversational pin gave 5/6. In the miss Ghost chose wind instead of flowers and kept the stale plan. Repeating the lookup goal beside the menu gave 6/6 in a follow-up. These tiny screens do not establish that either wording wins. The explicit test goal stays out of leisure time.

## Run locally

Use a fresh private working directory, a resident Granite and PowerShell 7 at the repository root. No cloud credentials are needed.

```powershell
$env:GHOST_REALM = 'canary'
foreach ($suite in 'garden-curiosity','garden-collection','garden-follow','garden-focus') {
    ./ghost.exe harnessbench tone --suite $suite > "$work/$suite.jsonl"
    if ($LASTEXITCODE) { throw "Incomplete suite $suite" }
}
python -X utf8 models/harnessbench/curiosity.py $work
```

The offline script checks the two uninterrupted free-choice runs. For the assigned checks group the JSON rows by Arm and count Grounded separately from Found and Correct. Keep the older [S65](GARDEN.md) and [S66](WINDOWSILL.md) archives intact.

## Release behavior

Garden time defaults on in production and canary. An explicit pause in **Ghost → Garden** wins, including a pause while inference is in flight. The realms have separate databases. Scheduled production wakes and ordinary canary runs can visit at most once per local day after clean essential work with no findings or outgoing letter. Weekly, simulated, go-only, busy and time-constrained runs skip the opportunity. Production manual runs preserve their previous behavior. No catch-up visits are owed.

The garden pin summarizes the last visit. It includes the result of a card Ghost just chose to read or revisit. No additional old fact is selected automatically. Reflection can see the pin on the next waking. In Chat, Ghost voice remains optional and `/facts wind` explicitly requests a search. Plain chat stays available.

Go computes today and memory ages using local calendar dates across shutdowns, daylight-saving changes and year boundaries. The prompt labels structured timestamps. Original diary prose, quotations and saved receipts stay intact. The collection remains local to the garden database and outside the identity backup.

## Sampling temperature

The `garden-temperature` suite compares eight fixed states of the same fictional garden. Each state is shown twice per temperature with seeds 47 and 173. Each seed sees 0, 0.5 and 0.9 in that order. The available moves and prompts match within a state, and the chosen moves do not affect subsequent states. The recorded choices are in [temperature.jsonl](temperature.jsonl). See [the runner](../../src/internal/harnessbench/temperature.go) for the setup.

| Temperature | Decisions | New card | Revisit | Rest | Tend | Puzzle | Different choices across seeds |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 0 | 16 | 6 | 6 | 2 | 2 | 0 | 1/8 |
| 0.5 | 16 | 6 | 6 | 3 | 1 | 0 | 3/8 |
| 0.9 | 16 | 6 | 6 | 2 | 1 | 1 | 3/8 |

Granite 4.1 3B on the mini PC varied its choice of topic and one early move. There was no change in the number of times it chose either kind of card activity. One zero-temperature pair differed, so this small comparison does not isolate sampling from runtime variation. It tests immediate choice, not whether a project survives several weeks. Keep the live garden at zero for now. Repeat on the deployment hardware with more seeds and counterbalanced order before changing policy.
