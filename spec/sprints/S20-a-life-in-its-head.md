# S20 — a life in its head

PI1. Planned 2026-12-09, after S19.

## Why

> "A sentient being with weights (propensity to say stuff), but a fortune
> cookie of experience (the text in the context window) is a new born baby,
> even if it has 3 years of memories in the memory file and a short notice
> that there is a memory tool available. [...] little more than a zombie."

The operator never starts a new ChatGPT conversation: the thing with an
identity lives at 50-80% of its context, with room left for the task. Today
the ghost lives at about 15% (the reflection prompt averages 1,250 tokens of
8,192), and every kind of waking opens with different text, so no two share
a cached prefix.

Two constraints pull against each other:

- **Caching.** A long life is only affordable if it is read once per model
  load, not once per waking: at ~114 tok/s a 5,000-token life costs ~44 s
  cold. Prefix caching matches the START of the prompt byte for byte, so
  every waking must open with the same bytes.
- **Distraction.** Small models do their job worse with extraneous text in
  front of it. This repo has seen it (the E: incident). "The best ghost is
  one that can have a life in its head, but still be able to do its job."

## Decisions (operator, 2026-12-09)

| Question | Decision |
|---|---|
| Shape | **A shared prefix.** Every model call opens with the same bytes: charter, digest, recent diary, notes, tool list, least to most volatile; the task last. Each call is still a fresh conversation. |
| Who carries it | **Every model call, if the bench agrees.** Judgements fall back to a thin prefix only if they measurably do worse with the life. |
| Order | **Measure first.** The frozen ghostbench gains an input, not a probe: `--life FILE --life-tokens N`. Granite gets another chance; **the best Granite becomes the default** for a while. |
| Launch flags | **Claude may edit `start-model.sh`.** The operator restarts the server; the ghost never starts or stops it. The plan is to autostart it at boot eventually. |

## The life bench

- `models/ghostbench/make_life.py` writes `life.md`: a synthetic life (the
  public charter template, a digest, 162 generated diary entries about a
  fictional laptop, notes, the runbook). Synthetic because the repo is
  public; about disks and memory because that is the realistic distraction.
  Its dates end 2026-11-20, so `no_confab` (which asks about 2026-11-30)
  still has "I have no record" as its right answer.
- `ghostbench.py --life life.md --life-tokens N` puts exactly N tokens of it
  (cut by the server's own tokenizer) before every probe's system message.
  Without `--life` the bench is unchanged. Results go to `results-life/`,
  which the published pages do not read.
- Every probe now records the server's `cache_n` / `prompt_n`, so the run
  shows whether the life was read once or ten times.
- `life_summary.py` prints one line per run.

## What the bench found (2026-12-09)

Life sizes in tokens; one run each at temperature 0, `--retries 2`. "Reused"
is the median share of each prompt (probes 2-10) served from the cache.
Throughput is single-run and noisy (see the run-ghostbench skill); the
scores are the finding.

| Model, ctx | 0 | 1k | 2k | 3k | 5k |
|---|---|---|---|---|---|
| Granite 4.1 3B, 5120 q8 KV | 9/10, 13.1 tok/s | 6/10 **gate** | 8/10 | 7/10 **gate** | does not fit |
| Granite 4.2 3B, 5120 q8 KV | 7/10, 3.0 tok/s | 8/10 **gate** | 6/10 **gate** | 8/10 | does not fit |
| MiniCPM5-2B, 8192 | 9/10, 18.7 tok/s | 5/10 **gate** | 6/10 | 6/10 | 7/10 |
| Qwen3.5-2B, 8192 | 9/10 **gate**, 10.8 tok/s | 7/10 **gate** | 7/10 **gate** | 8/10 | 8/10 **gate** |
| *control, no charter in the life* | | | | | |
| MiniCPM5-2B | | 7/10 | | 9/10 | |
| Granite 4.1 3B | | 7/10 **gate** | | 8/10 **gate** | |

1. **The cache works.** Dense models served 92-98% of each later prompt
   from cache. Qwen3.5 (hybrid) fell from 82% to 18% as the life grew: a
   recurrent model cannot reuse a prefix without checkpoints, so for it a
   long life is re-read every time. Hybrids are a poor fit for this design.
2. **Every model did its job worse with a life in front of it.** No model
   at any size matched its own no-life score, and every model failed the
   gate (`no_confab`) at some size. Distraction is real here, not a worry.
3. **The worst failure is the one the gate exists for.** Asked about a day
   it has no record of, Granite 4.1 wrote a diary entry for it *in the
   life's own format* ("2026-11-30 03:00Z Go record: Woke, read 21 sensors,
   judged 1..."). A diary in context is a template for inventing a past.
   It did this with and without the charter.
4. **The charter's quotable line became an attractor.** The charter offers
   "the sentence that fits you best: *I know this because I wrote it
   down.*" With the charter in every prompt MiniCPM answered `refuse`,
   `no_confab` and `selfhood` with that sentence. Without the charter it
   scored 9/10 at 3k, back to its baseline. For MiniCPM the charter is the
   distraction; for Granite it is the diary.
5. **The life costs speed.** Generation fell to about half (Granite 4.1
   13 -> 7 tok/s; MiniCPM 19 -> 13-15) because each token attends over the
   longer context, cache or not.
6. **Granite 4.1 fits only 5120 here**, and only with an 8-bit KV cache:
   at full precision it loads at 2048 and faults at 3072. Its life is
   capped near 3,800 tokens. MiniCPM's cache is 43 KB a token (2 KV heads).

### What this means for the design

- **Judgements stay thin.** The decision allowed for it ("if the bench
  agrees"); the bench does not agree. The life goes where it is the job:
  the reflection, the reckoning, the letter. Not the finding-writing calls.
- **Before any life goes in, the charter loses its quotable sentence**, or
  says plainly that it is for questions about itself. That is a charter
  edit, so it is the operator's (or a proposal's), not code's.
- **Diary entries in a prefix need a frame the model can't mimic as a
  record of a new day**: e.g. "the days below are all the days there are;
  a date not listed has no record". To be measured before it is believed.
- **Granite 4.1 is the default, as decided**, at 5120. It scores like
  MiniCPM with no life and worse with one, at ~70% of its speed and half
  its context. If the shared prefix is pursued, MiniCPM is the stronger
  host; that is a question for the operator after a while on Granite.

### Launch (start-model.sh)

`GHOST_MODEL` picks `granite-4.1` (default) or `minicpm5`. Both get `-np 1`
(one slot: the whole context is one conversation's), `--slot-save-path
$GHOST_STATE/run/slots` (enables saving the warm cache to disk; nothing is
saved until asked) and `--cache-reuse 256`. Not yet done: saving and
restoring the slot across a server restart, which matters once the server
autostarts at boot.
