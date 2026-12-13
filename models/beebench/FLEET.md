# Bee Bench v2 · All cached chat models

13 December 2026 · Mini PC · Windows · Core i7-12700T · llama.cpp b12774

See the [CPU and integrated GPU comparison](SCALING.md) for later measurements on a newer runtime.

**Try GLM-Edge as a router.** It got 6/6 routes and 4/4 evidence
questions right. Index also got 6/6 routes, but took about 13 seconds
longer per round. Retest both on unseen examples with changed wording,
label order and irrelevant evidence before assigning either a job.

GLM-Edge's [earlier Lenovo run](../ghostbench/results/glm-edge-1.5b.free.json)
scored 9/20. The [Bee questions](V2.md) constrain the answer vocabulary
and separate decisions from writing. Three greedy repeats establish
repeatability on these exact inputs. They cannot tell us whether the
model generalizes. GLM still invented an overwrite problem in a backup
draft. Keep the earlier failures visible when selecting candidates for
Ghost Bench. Record any revised echo grading as a separate comparison.

## Results by elapsed time

A star marks the frontier. A faster model must sacrifice correct decisions
to beat a starred time. Each transcript contains three rounds of 32
decisions plus four unscored drafts. A pair requires two correct answers
when the evidence changes. Work excludes eight basic calibration items.
Times and decode rates are medians. Peak server working set is the largest
observed across the run. The [pilot](V2.md) predates process metering.

| Worker | Hits /32 | Pairs /16 | Work /24 | Seconds | Decode tok/s | Peak MiB |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| [★ Nejtron](results/v2/Nejtron.json) | 13 | 0 | 10 | 0.79 | 934.4 | - |
| [★ Vertex](results/v2/Vertex.json) | 14 | 0 | 11 | 0.96 | 525.9 | - |
| [Stentor](results/v2/Stentor.json) | 12 | 0 | 10 | 1.03 | 276.2 | - |
| [Nejtron-50M](results/v2/Nejtron-50M.json) | 13 | 0 | 11 | 1.98 | 397.4 | - |
| [Nejtron-100M](results/v2/Nejtron-100M.json) | 12 | 1 | 11 | 2.54 | 351.9 | - |
| [★ SmolLM2-135M](results/v2/SmolLM2-135M.json) | 15 | 0 | 12 | 5.41 | 190.3 | - |
| [★ Granite-350M](results/v2/Granite-350M.json) | 17 | 1 | 13 | 6.92 | 112.9 | - |
| [Granite-H-350M](results/v2/Granite-H-350M.json) | 17 | 1 | 12 | 8.01 | 103.6 | - |
| [SmolLM2-360M](results/v2/SmolLM2-360M.json) | 12 | 0 | 10 | 13.03 | 95.4 | - |
| [Qwen2.5-0.5B](results/v2/Qwen2.5-0.5B.json) | 17 | 2 | 12 | 17.76 | 68.0 | 533 |
| [Qwen3.5-0.8B](results/v2/Qwen3.5-0.8B.json) | 15 | 1 | 11 | 21.86 | 28.8 | 1969 |
| [★ GLM-Edge-1.5B](results/v2/GLM-Edge-1.5B.json) | 24 | 8 | 18 | 26.89 | 28.3 | 1334 |
| [Qwen3-1.7B](results/v2/Qwen3-1.7B.json) | 16 | 4 | 11 | 29.38 | 23.8 | 1593 |
| [Gemma-3-1B](results/v2/Gemma-3-1B.json) | 16 | 3 | 11 | 29.87 | 27.9 | 1042 |
| [DS-R1-Qwen-1.5B](results/v2/DS-R1-Qwen-1.5B.json) | 11 | 1 | 10 | 34.74 | 21.9 | 1386 |
| [Hunyuan-1.8B](results/v2/Hunyuan-1.8B.json) | 13 | 1 | 10 | 36.20 | 20.9 | 1715 |
| [Qwen3.5-2B](results/v2/Qwen3.5-2B.json) | 20 | 4 | 13 | 36.85 | 19.9 | 2707 |
| [MiniCPM5-2B](results/v2/MiniCPM5-2B.json) | 21 | 7 | 16 | 37.43 | 22.7 | 2452 |
| [Index-1.9B](results/v2/Index-1.9B.json) | 21 | 6 | 15 | 39.56 | 21.1 | 2622 |
| [EXAONE-4.0-1.2B](results/v2/EXAONE-4.0-1.2B.json) | 15 | 2 | 12 | 39.84 | 23.1 | 1549 |
| [LFM2-2.6B](results/v2/LFM2-2.6B.json) | 18 | 3 | 15 | 47.05 | 21.2 | 2748 |
| [Granite-4.0-H-Tiny-Q4](results/v2/Granite-4.0-H-Tiny-Q4.json) | 19 | 4 | 14 | 48.47 | 22.5 | 8508 |
| [Granite-4.0-H-Tiny-Q3](results/v2/Granite-4.0-H-Tiny-Q3.json) | 18 | 3 | 13 | 50.98 | 27.8 | 4440 |
| [Granite-4.1-3B](results/v2/Granite-4.1-3B.json) | 22 | 7 | 14 | 55.07 | 17.0 | 1739 |
| [Granite-4.2-3B](results/v2/Granite-4.2-3B.json) | 18 | 3 | 14 | 61.19 | 16.0 | 1730 |
| [GPT-OSS-20B](results/v2/GPT-OSS-20B.json) | 19 | 5 | 13 | 151.02 | 12.5 | 20872 |

GPT-OSS scored 19/32 with 5 complete pairs and peaked at 20.38 GiB.
GLM-Edge scored five more hits in less than a fifth of the time.
For larger models, try a smaller active expert set first.

## Interpreting resource use

The server used four CPU threads, zero GPU layers, one slot and a 512-token
context. Round time includes prompt processing and generation on a warm
server. Granite H Tiny Q4 needed nearly twice Q3’s resident memory and
decoded slower, yet finished a round sooner. Compare seconds per task
and CPU cycles alongside decode rate. Full Ghost prompts need a separate
memory check at their actual context size.

## Compatibility notes

- DeepSeek R1 Distill Qwen 1.5B forced an opening thinking tag in its chat
  template. The [empty](results/v2/DS-R1-Qwen-1.5B-void.json) and
  [tagged](results/v2/DS-R1-Qwen-1.5B-tagged.json) attempts are diagnostics.
  The ranked run removed the forced opening tag and following newline
  from the generation prefix with reasoning off. Prompts and graders stayed fixed.
- GPT-OSS 20B MXFP4 hit an HTTP 500 with the default structured parser.
  With `--skip-chat-parsing` alone the drafts opened in the analysis
  channel. That diagnostic took 162.07 seconds and yielded no usable
  drafts. It stays local. The final run used the same flag with
  `<|channel|>final<|message|>` appended immediately after the last
  `<|start|>assistant` in the embedded template's generation prefix.
  This tests direct answers with no reasoning budget.
- Nomic Embed Text 1.5 is an embedding model, outside this chat test.

See the [first five Lenovo transfers](FRONTIER.md) and the
[next candidates](CANDIDATES.md). The combined chart and transcripts
are under Harness → Model in the admin site and demo.
