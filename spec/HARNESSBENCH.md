# Harnessbench

The curation workload asks the resident model where fictional files belong. It runs the same preview, client, decoder grammar and parser as `ghost curate`. The fixed model capability probes live in [ghostbench](../models/ghostbench/README.md).

## Run it now

Build Ghost with `make build`. With the configured model resident, run these commands from the repository root in PowerShell. The workload uses the model lock and checks that the serving slot is idle.

```powershell
.\ghost.exe harnessbench curation --prompt batch-v2 > batch.jsonl
.\ghost.exe harnessbench curation --prompt single-v2 > single.jsonl
.\ghost.exe harnessbench curation --case msi-project --prompt batch-v2 --repeat 3 > repeats.jsonl
Get-Content batch.jsonl | ConvertFrom-Json | Format-Table Case,Order,Verdict,Calls,OutputTokens,ElapsedMS
```

The default is `batch-v2` at temperature zero. Use `--temperature 0.35` for a sampling comparison or `--model NAME` to verify an alternate model already loaded at the configured endpoint. Each row records the model identity the server reported. A nonpassing trial sets a nonzero exit code after the suite has written its results. Save stdout for JSON Lines. The summary goes to stderr.

To see the operator preview for precisely the same evidence, extract one fictional pile.

```powershell
$cases = Get-Content src/internal/harnessbench/testdata/curation.json -Raw | ConvertFrom-Json
$pile = ($cases | Where-Object id -eq 'msi-project').pile
$manifest = Join-Path $env:TEMP 'ghost-fictional-pile.json'
$pile | ConvertTo-Json -Depth 8 | Set-Content -Encoding utf8NoBOM $manifest
.\ghost.exe curate --pile $manifest --prompt batch-v2
```

Both commands run immediately. The preview accepts supplied names, evidence and seed folder descriptions. Its sole output is a proposal. Extracting content from a real folder and acting on an approved move are separate S53 milestones.

## What varies

| Prompt | Question asked of Ghost | Decoder contract |
| --- | --- | --- |
| `batch-v2` | Where would you put each file? | One call per pile. GBNF supplies the literal filename in each row. Ghost chooses a quoted existing folder name, a new quoted label or `leave here`. Multiple groups are possible. |
| `single-v2` | Where would you put this file? | One call for each file, with the full pile visible. Same folder choices. Go attaches the filename. |
| `batch`, `single` | Earlier versions of those questions | Existing destinations use a `folder` prefix. New labels have a free-text field. Retained to reproduce cases where a model wrote an explanation inside the label. |
| `v3` | Which files belong together for one activity? | One proposed group, identified by file numbers. The per-pile grammar enumerates valid IDs and unique, ordered member sets. Go attaches the evidence. |
| `v1`, `v2` | Which group would you make? The second asks about retrieving files together. | One proposed group with a short exact excerpt per member. The early grammar enforces the lines but allows prose inside the excerpt field. |

The two named-folder variants receive the same descriptions. Go identifies an `.msi` as a Windows Installer package. Ghost decides its destination. The grammar contains possible references derived from the input. Only the grader receives the expected destination and membership.

The Go client attaches GBNF to each chat request. llama.cpp constrains decoding one token at a time. This installation has archived grammar runs for Granite 4.1 3B and Qwen3-1.7B. Ghost's local waking records also show accepted grammar-bearing calls with MiniCPM5-2B. Those records establish that the serving path works with each model. The curation grades below are for Granite. [GBNF guide](https://github.com/ggml-org/llama.cpp/blob/master/grammars/README.md) · [Granite run](../models/ghostbench/results/granite-4.1-3b.grammar.json) · [Qwen run](../models/ghostbench/results/qwen3-1.7b.grammar.json)

## What counts as success

The seven [core cases](../src/internal/harnessbench/testdata/curation.json) cover an outing with and without a seed folder, a pile with no meaningful group, a single file that belongs in a seed folder, an owner correction, and two owners' preferences for one identical installer. An [eighth case](../src/internal/harnessbench/testdata/multiple-folders.json) asks for two different project folders and leaves a fifth file loose. Every case runs as listed and with both the files and seed folders reversed. One full pass produces 16 rows.

The automatic grade requires the exact intended members and destinations and leaves distractors loose. A new folder can have any label but the intended files must share it. Read the label and the rationale, when present, to judge whether the proposed group would actually help someone find the files. Alternative reasonable interpretations can fail this deliberately narrow key. These are public development examples. Use fresh fictional cases before making claims about unfamiliar collections.

Each row includes its suite and input digest, case, order, repeat, prompt, reported model, temperature, call count, token totals, elapsed time, raw output, decoded proposal and verdict. A wrong destination is a substantive error. An invalid proposal failed the parser. A void spent tokens without a visible answer. An unmeasured request encountered a serving error. Single-file trials accumulate the calls and tokens needed for the whole pile. There are no automatic formatting retries.

To add a regression, put only evidence the owner could supply in `pile`. Set the separate `members` and `destination` key to an existing folder, `$new`, or `$leave`. Change the suite identifier when changing the case set or grading contract. Preserve the earlier result and prompt ID when tuning. The offline Go tests exercise the real HTTP request with a fake model server. Live model grades remain an explicit benchmark.

## Granite results on this laptop

Granite 4.1 3B Q3_K_S ran at temperature zero on December 10, 2026. Each pile ran once in each order. The eight piles contain 27 distinct file positions, or 54 placement decisions after reversal. The single-file form saw the surrounding pile on every call. The batch form supplied filenames through the decoder grammar. [Raw decisions and scores](../models/harnessbench/curation-named.jsonl)

| Question | Exact piles | Correct file placements | Unwanted moves among 28 files meant to stay loose | Calls | Input / output tokens |
| --- | ---: | ---: | ---: | ---: | ---: |
| Each filename and its destination, in one answer | 5/16 | 37/54 | 3 | 16 | 3,520 / 359 |
| Where would you put this file? | 5/16 | 34/54 | 7 | 54 | 11,714 / 216 |

All 32 proposals parsed on the first attempt. A correct placement means staying loose when intended, choosing the keyed seed folder, or sharing a new folder with exactly the intended members. The batch form correctly placed 12 of 26 files meant to move. The single-file form placed 13 of those 26. Batch is the preview default because it matched exact-pile accuracy with fewer calls and fewer unwanted moves on these cases.

Three examples show what the scores count.

- Both forms left the entirely unrelated pile alone in either order.
- In listed order, batch put the two concert documents in the owner's June show folder, then assigned a home stereo receipt to the listening collection. That third decision failed the pile.
- Single-file questioning put the installer in Software shelf in all four presentations. The owner who wanted to reproduce the field experiment specified a different preference. Both of those presentations failed.

In the five-case pilot, all ten excerpt-copying proposals failed validation. The first batch grammar produced ten parseable proposals and zero exact piles. Several proposed labels contained explanatory prose or file paths. Quoting the destination and presenting existing names as literal options made that failure visible separately from the filing decision. [Pilot transcripts](../models/harnessbench/curation-pilot.jsonl)

We also tried the numbered group proposal on the seeded theatre pile and the field-experiment installer. All four responses parsed. One was exactly right. In one miss the explanation identified the experiment correctly and the selected number pointed to Software shelf. This small comparison also changes the question and evidence framing, so it cannot isolate the effect of numbering. [Numbered proposals](../models/harnessbench/curation-numbered.jsonl)
