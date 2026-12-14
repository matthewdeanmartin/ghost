# Bee Bench v2 · CPU scaling and integrated graphics

13 December 2026 · Windows x64 · i7-12700T · Intel UHD 770 · 64 GiB RAM

**Use eight CPU threads for short interactive work on GLM-Edge.**
Four remains a reasonable background limit. Raising the cap to eight
saved 5.29 seconds per 36 tasks, about 147 ms per request, at the expense
of 62% more server CPU cycles. Twelve added cost without improving time.
Twenty was slower in the single screen. These settings count llama.cpp
threads, including batch threads. Windows selected the cores.

## Eight-thread follow-up

One complete round per row, b12977 CPU, reasoning off, 512 context.
The two initial screens left the production Granite server resident and
idle between scheduled runs. For the repeats both sites, the wake task
and the production server were paused. The benchmark server loaded one
model at a time. Docker Desktop started between batches. Small timing
differences cannot be attributed to residency from this sample.

| Worker | B-G9 | Hits /32 | Pairs /16 | Seconds | Decode tok/s |
| --- | --- | ---: | ---: | ---: | ---: |
| [Gemma 4 E2B](results/v2/scale-gemma4-8-0-1-base.json) | resident | 16 | 2 | 17.82 | 16.74 |
| [Qwen3.5 4B](results/v2/scale-qwen35-8-0-1-base.json) | resident | 19 | 4 | 71.14 | 11.13 |
| [Granite 4.1 3B](results/v2/scale-gran-8-0-1-isolated.json) | paused | 22 | 7 | 49.88 | 18.51 |
| [Gemma 4 E2B](results/v2/scale-gemma4-8-0-1-isolated.json) | paused | 16 | 2 | 19.83 | 15.82 |
| [Qwen3.5 4B](results/v2/scale-qwen35-8-0-1-isolated.json) | paused | 19 | 4 | 72.86 | 11.08 |

Gemma is the speed endpoint of the eight-thread frontier. GLM-Edge
earned eight more decisions in another 2.82 seconds in the earlier
screen. Qwen took more time than Granite and missed three more decisions.
Keep the four-thread b12774 archive separate. No Ghost judgment benchmark
or vision task was run for these two weights.

## MiniCPM5 15B A2.5B follow-up

With Granite paused, the [15B sparse model](../hp-mini/minicpm5-15b/README.md) extended the eight-thread quality frontier by one hit over GLM-Edge and solved two more complete pairs. Its median round took 2.58 times as long. Compared with the earlier isolated Granite screen it won three more decisions and three more pairs at a cost of 8.60 extra seconds. The four-thread check reduced CPU cycles by 39% while adding 12.84 seconds. These are separate server launches on the shared PC.

## Warm rounds

Each name links to the measured requests and final answers. Results are
medians where repeated. Scores count the 32 decisions. A pair requires
both sides of a changed case. Four separate drafts contribute to time.
Gcycles is total server CPU cycles per round in billions. GPU work is
outside that count. Peak is the highest process working set, in GiB,
not all shared graphics memory. No estimate of watts or battery life.

| Worker | Backend | Threads | Rounds | Hits /32 | Pairs /16 | Seconds | Decode tok/s | Gcycles | Peak GiB |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| [MiniCPM5 15B](results/v2/scale-cpm15-4-0-1-isolated.json) | CPU | 4 | 1 | 25 | 10 | 71.32 | 17.3 | 392.0 | 14.92 |
| [MiniCPM5 15B](results/v2/scale-cpm15-8-0-3-isolated.json) | CPU | 8 | 3 | 25 | 10 | 58.48 | 18.1 | 642.6 | 14.93 |
| [GLM-Edge](results/v2/scale-glm-4-0-3-base.json) | CPU | 4 | 3 | 24 | 8 | 27.94 | 28.2 | 153.7 | 1.30 |
| [GLM-Edge](results/v2/scale-glm-8-0-3-base.json) | CPU | 8 | 3 | 24 | 8 | 22.65 | 29.2 | 249.5 | 1.31 |
| [GLM-Edge](results/v2/scale-glm-12-0-3-base.json) | CPU | 12 | 3 | 24 | 8 | 22.90 | 29.0 | 378.0 | 1.31 |
| [GLM-Edge](results/v2/scale-glm-20-0-1-test.json) | CPU | 20 | 1 | 24 | 8 | 26.25 | 22.7 | 649.7 | 1.29 |
| [GLM-Edge](results/v2/scale-glm-8-99-3-vk.json) | Vulkan | 8 | 3 | 24 | 8 | 31.22 | 14.5 | 10.5 | 1.53 |
| [Granite 4.1](results/v2/scale-gran-4-0-1-base.json) | CPU | 4 | 1 | 22 | 7 | 54.16 | 17.3 | 297.5 | 1.67 |
| [Granite 4.1](results/v2/scale-gran-8-0-1-base.json) | CPU | 8 | 1 | 22 | 7 | 44.03 | 19.9 | 484.7 | 1.67 |
| [Granite 4.1](results/v2/scale-gran-8-99-1-vk.json) | Vulkan | 8 | stopped | — | — | — | 5.6 | — | 1.92 |
| [LFM2.5 stock](results/v2/scale-lfm-4-0-1-stock.json) | CPU | 4 | 1 | 13 | 0 | 37.99 | 27.8 | 208.3 | 8.62 |
| [LFM2.5 direct](results/v2/scale-lfm-4-0-1-brief.json) | CPU | 4 | 1 | 16 | 2 | 40.56 | 29.0 | 222.7 | 8.62 |
| [LFM2.5 direct](results/v2/scale-lfm-8-0-1-brief.json) | CPU | 8 | 1 | 16 | 2 | 35.68 | 28.7 | 392.5 | 8.63 |
| [LFM2.5 direct](results/v2/scale-lfm-12-0-1-brief.json) | CPU | 12 | 1 | 16 | 2 | 35.74 | 28.6 | 589.5 | 8.63 |
| [LFM2.5 direct](results/v2/scale-lfm-8-99-1-brief.json) | Vulkan | 8 | 1 | 16 | 2 | 79.80 | 14.7 | 28.9 | 5.32 |

For GLM-Edge the four-thread decode portion was 6.56 s versus 6.33 s
at eight. The difference therefore came almost entirely from prompt
processing and per-request overhead. All CPU configurations emitted 221
tokens per round. Vulkan generated 206 and took 11.75 seconds to decode.
GPU inference can change the text even with greedy sampling. Compare
complete task times alongside decode rate.

Granite matched the historical 22/32 at four and eight CPU threads.
Eight saved 10.13 seconds. The first GPU request fell below the speed
floor at 5.6 tok/s, so the partial result has no quality score. For
LFM2.5 with a direct prefix, eight saved 4.88 seconds versus four and
twelve saved nothing further. Treat these single rounds as screening
results. This is a short-context worker benchmark, not a test of full
Ghost workflows.

## LFM2.5

**Keep GLM-Edge for constrained routing.** The stock LFM2.5 response
format gave 13/32, zero complete pairs and no usable drafts. An empty
thinking block still produced stray tags. That failed diagnostic remains
local. The brief prefix below yielded 16/32 and two complete pairs at
eight threads. It got 2/6 routes versus GLM's 6/6. Its backup draft
suggested that deleting originals would erase the only backup. The
evidence said the backup stopped. A fast label does not establish that
the model should be trusted to write a warning.

A [separate diagnostic](lfm-free.json) retested all 36 prompts at eight
CPU threads with the stock template, no grammar, reasoning enabled
and up to 256 output tokens using the DeepSeek reasoning parser. This
changes three things together. Keep it outside the main ranking.
The server generated 8,174 tokens over 300.03 seconds. Ten decisions
ended with exactly an allowed answer after trimming. All ten matched.
Twelve decisions ran out of tokens and ten other completions failed
to return a usable label, even allowing case and a trailing period.
Two of four drafts finished. We kept completion metadata, recognized
choices and finished drafts only. These results measure how often the
worker can deliver an actionable answer within the limit. They do not
establish a general ceiling on intelligence or a clean estimate of how
much reasoning improves the model.

## Foreground work

I would start background work at four threads and keep Vulkan available
when GLM-Edge runs alongside CPU-heavy work. Vulkan had the lowest
median latency under load. Four threads had a better 95th percentile.
Do not use twelve as a desktop default. It doubled the median latency
relative to idle with no meaningful improvement over eight for inference.

| GLM-Edge load | Edge median ms | Edge p95 ms | Concurrent round s |
| --- | ---: | ---: | ---: |
| Idle before | 125 | 140 | — |
| CPU 4 | 162 | 181 | 28.11 |
| Vulkan 8 | 149 | 200 | 32.37 |
| CPU 8 | 207 | 256 | 22.95 |
| CPU 12 | 261 | 341 | 24.84 |
| Idle after | 122 | 136 | — |

These are [separate samples](scaling-browser.json) taken during additional
GLM rounds, in the order shown. Run
`node ui/scripts/measure-browsing.mjs OUTPUT` with the local canary
serving the archived 26-model report. Start just after the first prompt
evaluation. Each run navigates to the report in headless Edge, opens and
scrolls to the first answer and waits for two animation frames. Discard
three warm-ups, take 40 samples 100 ms apart and use the 38th ordered
observation for p95. This tests one local page. It cannot predict all
desktop interactions, video playback or network latency.

## Reproduction

- Run the [frozen Bee v2 questions](V2.md) with the existing
  `beebench` command and the server PID meter. Use the
  [b12977 CPU and Vulkan x64 packages](https://github.com/ggml-org/llama.cpp/releases/tag/b12977),
  GLM-Edge 1.5B Chat Q6_K, Granite 4.1 3B Q3_K_S and [LFM2.5 8B A1B Q4_K_M](candidates.json).
  Only one local benchmark server ran at a time. The user continued to
  have access to the computer. Small differences can reflect other work.
- Use loopback port 18931, `-c 512 -np 1 --no-webui --jinja --reasoning off`
  and `--chat-template-kwargs '{"enable_thinking":false}'`. Set `-t` and
  `-tb` to the same thread count. CPU used `-ngl 0`. Vulkan used
  `-ngl 99 --device Vulkan0` with eight threads. The log
  confirmed 29/29 layers for GLM, 41/41 for Granite and 25/25 for LFM.
  Vulkan model buffers were 1,152 MiB, 1,491 MiB and 4,909 MiB respectively.
- Start the timer after the health probe succeeds. Keep the existing
  10 tok/s early stop. Each call uses a fresh prompt, temperature zero,
  seed 17 and a 96-token cap. The second of three rounds reverses order.
  Full rounds are repeated measurements of the same cases.
- For the direct LFM2.5 run, copy its embedded Jinja template locally.
  Append `<think>\nI can answer directly.\n</think>\n` to the assistant
  generation prefix using literal line breaks. Supply the copy via
  `--chat-template-file`. This is a template experiment, informed by a
  [community example](https://huggingface.co/tuandunghcmut/LFM2.5-8B-A1B).
  Never alter the weights. Leave the earlier [CPU fleet](FLEET.md)
  and its scoring rules intact.
