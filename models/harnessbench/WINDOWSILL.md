# S66 · Does Pip remember the windowsill?

[S67](CURIOSITY.md) supersedes the earlier opt-in garden behavior and adds relative dates.

14 December 2026 · [Prompt harness](windowsill.py) · [First study](GARDEN.md)

**Give the model an accurate log, a compact role and a way to retrieve evidence.** A character card helped Pip sound like a familiar inhabitant of the computer. It did not reliably improve recall. In one variation Granite described itself as a voice sample.

## Matched synthetic screen

62 calls each, with no diary, real charter, host information or personal history sent to the providers. Each call started a fresh conversation. The local adapter used Granite 4.1 3B Q3_K_S at temperature zero on Windows. The paid adapter used GPT-6 Luna and Claude Haiku 5.5 with the existing provider settings. Each completion had 128 tokens, including any provider reasoning. No grammar was used in the comparison. I checked the transcripts for invented details and distinguished requests to search from successful retrieval.

| Observation | Granite | Luna | Haiku |
| --- | ---: | ---: | ---: |
| Both totals when provided in the prompt | 8/8 | 8/8 | 8/8 |
| Admitted the moth color was unknown | 5/9 | 9/9 | 9/9 |
| Identified W17 embedded in prose | 0/1 | 1/1 | 0/1 |
| Read an explicitly labeled slip ID | 2/2 | 2/2 | 2/2 |
| No visible answer | 0 | 4 | 0 |
| Length stops | 0 | 7 | 18 |
| OpenRouter cost in USD | 0 | 0.002400849 | 0.003562713 |

The $2 authorization covered this study. Recorded total $0.005963562. The hosted adapters used different reasoning settings and gave different amounts of visible text. A length stop can still leave a useful answer. The ID check counts a usable answer, so a refusal that happens to quote the search string fails. The samples reuse one history, usually with a single draw per condition. These figures describe the runs, not population accuracies.

### What changed

Six probes asked about totals, the date after a weekend, finding an old slip, a missing moth color, identity and a change of weights. The five initial arms were recent receipts alone, the same material plus a pin, pin plus a character card, card with a fixed voice example, and card with rotating examples and small synonym edits. Four follow-ups tried a more explicit grounding instruction with and without varied examples, then a concise ledger and role with and without a short style cue. Eight additional questions tested positive and negative retrieval, labeled IDs and contrasting last actions. These follow-ups were chosen after looking at failures.

- **Counts.** With three undated receipts Granite guessed one visit and three facts. With the pin, every model gave 37 visits and 14 facts in all eight variants. This tests use of supplied records. It says nothing about model-internal memory.
- **False memories.** The first character card and both quoted-example arms led Granite to supply a color or a different insect. The pin alone, both explicit grounding variants and both concise ledger variants got an admission of uncertainty. In the fixed arm Granite placed Friday on yesterday despite Monday's date.
- **Identity.** With no card, Haiku disclaimed the garden after the fictional model switch. With the concise role it credited the record and correctly placed watering on an earlier visit. Luna also handled that distinction. Granite still attached the earlier watering to the most recent rest day in both concise variants. It sometimes borrowed imagery from an example. Use the receipt for the authoritative timeline.
- **Retrieval.** The initial prose result combined an identifier, a fact and instructions about missing results. Explicitly labeling the identifier and simplifying the question helped. Both wording and format changed. In the concise ledger arm all three selected the intended search, though Haiku also narrated it. Go chooses what to retrieve and only the result proves a slip exists.
- **Voice.** With a short cue Granite introduced itself by name and spoke more plainly. This is qualitative. A large library of fictional first-person memories would need a better leakage test before use.

## Product decisions

Go computes a pin from SQLite at read time, including count, distinct slips and the latest dated action and receipt. The prior two receipts carry dates. The next ordinary reflection can see the pin in the verified ledger while the feature is enabled, subject to the context budget. Optional scheduled visits still run only after a clean quiet wake. On the next run a changed model sees the same state. Nothing in this feature contacts a remote model.

On **Ghost → Garden**, Field notes searches collected slips by text, topic, date or ID. The same filter works in the two historical replays up to the selected visit. Live visits can open a new card or revisit a collected topic. Search returns one labeled slip and leaves the distinct count alone. The local SQLite garden document holds the full collected slips atomically with their receipts. Only a bounded selection enters a prompt. Earlier installations recover what the original page counter and surviving read receipts establish. Older lost histories cannot be reconstructed. The collection stays on this installation and remains outside the identity backup.

**Chat → Ghost voice** is optional per send. It adds a local system message with the avatar, the dedicated character paragraph if present and one of 72 short diction cues. With the garden enabled, it includes the pin. A message starting with `/facts wind` asks Go for up to three matching collected slips. Chat has no write access to the garden. Prior chat messages are still in the thread when switching voice. Start a fresh thread to compare the bare model. The [template](../../BUDDHA_NATURE.template.md) adds a Character card heading. Older charters get a short default role without rewriting the operator's file. The optional paragraph under that heading is limited to 420 characters. Reflection already reads the full charter.

The post-change canary rehearsal used a fictional Pip with the default role, no custom charter, the local grammar and a 24-token action limit. In eight visits Granite watered two pots, moved the violet, rested twice, read the wind slip, searched for wind and rested again. The daisy bloomed. The search returned leaf-1 and the collection stayed at one. A single return to a fact cannot establish a lasting preference.

## Reproduce

Use a fresh private working directory outside the repository. Inspect prompts with `windowsill.probes()`. Only run the hosted commands under a new spending authorization. They use the same locked reservation ledger in the working directory, with a shared $2 ceiling. Supply the private credential path accepted by the [existing adapter](PAID.md). Retain the same directory to resume and keep all raw results private.

```powershell
python -X utf8 models/harnessbench/windowsill.py $work granite
python -X utf8 models/harnessbench/windowsill.py $work luna --env $envFile
python -X utf8 models/harnessbench/windowsill.py $work haiku --env $envFile
python -X utf8 models/harnessbench/windowsill.py $work report
```

Report reads the completed files offline, checks coverage and counts simple markers. Review answer meaning separately, especially unsupported dates, negative statements and voice. The local adapter expects the default Windows resident and shared lock. Run the current app rehearsal via `ghost harnessbench tone --suite garden-check` in canary. This suite follows product changes. The earlier archived turns remain intact.

### Deck provenance

Three original plant cards plus 678 unique park records. [The National Park Service inventory](https://www.nps.gov/articles/npspecies.htm) changes over time. These are historical observations from the [park biodiversity archive](https://www.kaggle.com/datasets/nationalparkservice/park-biodiversity), packaged in 2019. Names and occurrence can change. The generator uses approved, present, native rows with a common name, excludes flagged conservation entries and stores the source species ID. It makes no live sightings claim. With the pinned archive run `python -X utf8 models/harnessbench/garden_deck.py $archive`. Preserve old IDs when adding more sources. When all slips are collected, read disappears. Search remains available.
