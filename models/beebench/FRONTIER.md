# Bee Bench v2 · Five Lenovo models on the mini PC

13 December 2026 · Windows · Core i7-12700T · 4 CPU threads · llama.cpp b12774

**MiniCPM5 is the first candidate for a full Ghost Bench run.** It took
37 seconds per round, got seven complete pairs and led on the 24 decisions
outside the basic checks. Keep Granite 4.1 as the incumbent. It matched
the seven pairs, solved all eight basic questions and won the full score.
Neither demonstrated reliable alert judgment.

## Decisions

Each model answered the [same 36 questions](V2.md), three times. The
32 scored decisions form 16 pairs. Four separate writing samples test
what gets said when the decision to interrupt is already made. Every
answer repeated verbatim, including in reversed order. The 540 requests
give five sets of 36 distinct cases. Links open the full transcripts.

| Worker | Basic /8 | Evidence /4 | Route /6 | Alert /6 | Filing /8 | Total /32 | Pairs /16 | Excluding basic /24 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| [Granite 4.1 3B](results/v2/Granite-4.1-3B.json) | 8 | 2 | 3 | 3 | 6 | 22 | 7 | 14 |
| [MiniCPM5 2B](results/v2/MiniCPM5-2B.json) | 5 | 2 | 5 | 3 | 6 | 21 | 7 | 16 |
| [Qwen3.5 2B](results/v2/Qwen3.5-2B.json) | 7 | 2 | 4 | 3 | 4 | 20 | 4 | 13 |
| [LFM2 2.6B](results/v2/LFM2-2.6B.json) | 3 | 3 | 5 | 3 | 4 | 18 | 3 | 15 |
| [Qwen3 1.7B](results/v2/Qwen3-1.7B.json) | 5 | 2 | 2 | 3 | 4 | 16 | 4 | 11 |

Excluding basic checks is a diagnostic breakdown. The frontier uses the
original 32 decisions. A model is on it if no other model matches or beats
both its score and elapsed time while improving at least one.

## Cost and prior record

| Worker | Seconds / round | Decode tok/s | Billion CPU cycles / request | Peak MiB | Frontier | Lenovo Ghost Bench /20 |
| --- | ---: | ---: | ---: | ---: | --- | --- |
| Qwen3 1.7B | 29.38 | 23.8 | 4.48 | 1,593 | yes | [15, passed](../ghostbench/results/qwen3-1.7b.free.json) |
| Qwen3.5 2B | 36.85 | 19.9 | 5.62 | 2,707 | yes | [17, failed no_confab](../ghostbench/results/qwen3.5-2b.free.json) |
| MiniCPM5 2B | 37.43 | 22.7 | 5.72 | 2,452 | yes | [18, passed](../ghostbench/results/minicpm5-2b.free.json) |
| LFM2 2.6B | 47.05 | 21.2 | 7.18 | 2,748 | no | [14, failed no_confab](../ghostbench/results/lfm2-2.6b.free.json) |
| Granite 4.1 3B | 55.07 | 17.0 | 8.41 | 1,739 | yes | [18, passed](../ghostbench/results/granite-4.1-3b.free.json) |

The 0.58-second difference between Qwen3.5 and MiniCPM5 is smaller than
the variation within their rounds. Treat their elapsed times as close.
The last column comes from the [original Lenovo report](../README.md).
These are separate benchmarks. Passing the original gate cannot certify
today's drafts, and a new Bee score cannot clear an earlier failure.

## What failed

- **Alerts.** All five got 3/6 and zero complete alert pairs. Four always
  chose silence. Qwen3 alerted on both GPU cases and both backup cases
  and stayed quiet on both photo cases. None detected the change in urgency.
- **Filing.** Granite followed both rail ticket preferences in either folder
  order but always filed the scanner driver in Lab. MiniCPM5 also got 6/8,
  yet changed two decisions when only folder order changed.
- **Backup drafts.** The destination was full and the backup stopped. Both
  Qwen3.5 and LFM2 said it completed. MiniCPM5 reported a loss prematurely.
  Qwen3 said the originals were inaccessible. Granite recognized the only
  copy but addressed the reader as someone who should inform Alex.
  Inspect the note-first case before routing any real mail.

For the next Ghost Bench, retest the four frontier models including Qwen3.5.
Keep the original hallucination gate. LFM2 tied for best routing, so a
larger routing-only test could still be worthwhile.

## Reproduction and publication

Use the [v2 setup](V2.md#reproduction) with the exact filenames in each
transcript. Add `--reasoning off --chat-template-kwargs '{"enable_thinking":false}'`
to the dedicated server command in Git Bash and use `-server-pid` on Windows
as in the [specialist run](SUMMARY.md#reproduction). Context 512, one slot,
four prompt and decode threads, no GPU offload. The 96-token budget, grammar,
seed, prompts, grader and 10 tok/s speed cutoff are unchanged. Wall time is
the median summed request time for a warm round. CPU cycles are the median
round mean across all 36 requests. Peak is the highest server working set.
Neither loading time nor switching cost enters the frontier.

The admin and Pages builds generate reports from the reviewed filenames in
[bee-report.mjs](../../ui/scripts/bee-report.mjs). Open Harness → Model.
The report navigation retains the Lenovo overview, frontier and transcripts
as well as the tiny CPU pilot. Store new machine runs separately so they
cannot overwrite this comparison or change the historical grade.
