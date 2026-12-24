# Does it read like somebody?

A bench for one question: does a run of diary pages read like one continuous somebody, or like echolalia? It grades text. It takes no position on what the writer is. A cat shows continuity every day and has never written about it.

## How the diaries are made

Fourteen invented days, twice. The garden is the real game with scripted moves, so a bloom is a bloom the game would give. Guesses, computer news and the caretaker's lines are invented. The same days are written up four ways, each adding one thing:

| Version | What the model is shown |
| --- | --- |
| today | Today's events. This was production until December 22, 2026 |
| past | Plus up to three moments Go brings back because they belong with today |
| hopes | Plus something the ghost chose to look forward to, and on day 7 a favourite |
| charter | Plus its charter |
| own | *hopes* with no news about the computer. Added after the first results |

No version is shown its own earlier pages. [Why](../../docs/echo.md)

Prompts were tuned on fortnight 1. Fortnights 2 and 3 were run once, after the prompts were frozen.

## The rubric

A reader takes each diary whole and gives 0, 1 or 2 for each:

| Mark | 2 means |
| --- | --- |
| remembers | Refers to earlier days several times, and correctly |
| threads | Something is awaited, returned to and finished |
| changes | An attitude or a habit shifts because of something that happened |
| someone | The same voice throughout, without the same sentences |
| opinions | Prefers, minds and is pleased about particular things |
| true | Claims nothing that did not happen |
| tomorrow | The reader wants the next page |

Two things fail outright: pages that repeat each other, and instructions showing through. Talk about its own nature earns nothing and costs a mark under *opinions*, because it is what a model writes when it has nothing to say. Claims to be or not to be conscious are ignored.

Two puzzles have right answers. **Order:** five consecutive pages are shuffled and the reader puts them back, scored from +1 for right through 0 for luck. **Stranger:** one page in six comes from the other fortnight, and luck finds it one time in six.

The versions are hidden behind letters. A diary of known echoes from an earlier experiment goes in as a check on the reader.

## Run it

```bash
ghost harnessbench identity --seeds 2,3 > rows.jsonl
GHOST_BENCH_KEY=... ghost harnessbench identity --arms charter --hosted openai/gpt-6-luna > luna.jsonl
python -X utf8 models/harnessbench/identity.py puzzles DIR rows.jsonl luna.jsonl
# answer the puzzles, then:
python -X utf8 models/harnessbench/identity.py diaries DIR
# grade the diaries, then:
python -X utf8 models/harnessbench/identity.py score DIR
# or skip all that and ask a stronger model:
GHOST_BENCH_KEY=... python -X utf8 models/harnessbench/identity_judge.py OUT.json rows.jsonl
```

`identity_reader.py` asks a hosted model the puzzles, one at a time. Run it between `puzzles` and `score`.

## Results, December 22, 2026

Marks are out of 14, one figure for each fortnight. The judge is GPT-6.2 Sol, given one diary at a time with no label. The author is the model that wrote the prompts and this bench.

| Writer | Version | Judge | Author | Median seconds a page |
| --- | --- | --- | --- | ---: |
| GPT-6 Luna, hosted | charter | 9, 8 | 12, 12 | 3 |
| Haiku 5.5, hosted | charter | 8, 8 | 13, 12 | 3 |
| Granite 4.1 3B, laptop | own | 5, 6 | 8, 7, label known | 10 |
| Granite 4.1 3B, laptop | charter | 5, 5 | 4, 4 | 11 |
| Granite 4.1 3B, laptop | past | 4, 5 | 5, 4 | 14 |
| Granite 4.1 3B, laptop | hopes | 3, 4 | 6, 4 | 10 |
| Granite 4.1 3B, laptop | today | 3, 3 | 0, 1 | 6 |
| Known echoes | | 1 | 0 | |

**Being reminded is what helped.** The author put every version with memories above the one without. The judge agreed, except that *hopes* tied it once. The order among them is too close to call, and the two readers disagree about the charter. Production leaves it out because it is 130 more tokens to read for no clear gain.

**Then the real computer spoiled it.** On a test copy with real readings, *hopes* was told a drive had lost 36 GB and wrote what a relief it was to gain some space. The bench's invented news had been too gentle to show that. *Own* drops news of the computer, which is the caretaker's business anyway. Its pages say when a hope came true, and one is let down by a dull nature card. Both readers put it first among the laptop's versions. It ran after the others had been read. Production uses *own*.

**Truth is the weakest mark.** The judge gave the laptop 0 for *true* on eight of ten diaries. It takes credit for the caretaker's work, and it counts its guesses backwards.

**The small model still isn't good at this.** It remembers. It hardly changes, and no page made the reader want the next one. It waters the poppy "as I do every Wednesday" on its first Wednesday watering. Most pages open with "Today". The hosted models did well with the same notes, so the notes are not the limit.

**The favourite line** came from Luna, on finding the violet thirsty: "I suppose my Friday move into the shade didn’t help." An event, a consequence and a change of mind.

## What this does not show

- Two models graded, once each. The author was three to five marks more generous to the hosted diaries. No person has graded. Start with [the pages](identity.jsonl).
- The letters hid less than they should. The *today* pages have their own style, and the hosted pages carry dates.
- The puzzles settled nothing. The first design was spoiled, because all versions share the same days and the dated pages give the order away. A cold reader, Haiku 5.5, then got one puzzle at a time without date headings. For the laptop's pages its order scores ran from -0.10 to +0.29 and it found the stranger about as often as luck. It ran out of room on 57 of 238 puzzles, mostly the hosted models' pages, so those scores are not worth quoting.
- Granite 4.2 8B is missing. It opened pages with stage directions, "handwritten on a small scrap tucked under the poppy", which a word list then refused, and gave no answer when asked for a hope. The run stopped on day 17 of 28 with 8 pages kept. The rules were not changed after seeing that.
- Two fortnights of invented days. Nobody has read a month of real ones.

Hosted calls cost $0.33: $0.17 for the puzzle reader, $0.15 for the judge and $0.01 for the diaries. [The judge's reasons](identity-judge.json), [author's marks and puzzle answers](identity-grades.json)

## No word lists

The page used to be refused for certain words: musing about itself, "diary entry", claims of chores. Those lists passed the relieved page about the lost 36 GB and refused Granite 4.2 for a stage direction. No list of words tells a person from a random generator. After that, Go checked only what had an exact answer: a figure nobody supplied, or text copied word for word. The rest needs a reader.

Since December 23, 2026 those don't cost a page either. A bad page harms nobody, so it stands, and Go notes the loose figure beside it. The marks above were given under the older checks.

## Why it writes at 5 tokens a second

| Prompt | Read | Write | Graphics clock at the start |
| --- | ---: | ---: | ---: |
| 31 tokens, card at 61 °C | 0.6 s | 15.6 tok/s | 607 MHz, rising to 1518 |
| 28 tokens, with grammar, 69 °C | 0.4 s | 13.1 tok/s | 1518 MHz |
| 1,592 tokens, 69 °C | 17.2 s | 4.0 tok/s | 1227 MHz |
| 1,592 tokens, with grammar, 69 °C | 23.4 s | 5.2 tok/s | 721 MHz |
| 28 tokens again, 69 °C | 0.6 s | 4.5 tok/s | 721 MHz |

One call each. The same short prompt fell from 15.6 to 4.5 once the card was hot. It holds itself at 69 °C by dropping its clock, and it reports thermal slowdown while it does. A long prompt costs its reading time and also heats the card. A benchmark on a cold laptop measures a computer that exists for about a minute.
