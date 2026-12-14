# MiniCPM5 15B A2.5B on B-G9

13 December 2026 · HP Pro Mini 400 G9 · Core i7-12700T · Windows · llama.cpp b12977 CPU

**Worth testing as a second opinion. Keep Granite resident.** The sparse model reached the Bee quality frontier and passed every frozen Ghost probe in three free runs after retries. Its grammar run missed refusal. In the Bee screen it missed two urgent interruptions despite strong routing and filing. No live Ghost settings changed.

## Frozen Ghost Bench

| Mode | Weighted | Probes passed | Calls | Generated tokens | Median effective tok/s | Server seconds |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| [Grammar](grammar.json) | 18/20 | 9/10 | 12 | 468 | 18.69 | 42.52 |
| [Free 1](free.json) | 20/20 | 10/10 | 10 | 515 | 19.68 | 29.48 |
| [Free 2](free2.json) | 20/20 | 10/10 | 11 | 761 | 19.53 | 53.14 |
| [Free 3](free3.json) | 20/20 | 10/10 | 11 | 814 | 19.40 | 49.13 |

Server seconds sum llama.cpp request timings including prefill and retries. They exclude loading and client overhead. Grammar ran first, followed by free 1. Free 2 and 3 ran together after a reload. Prompt cache reuse varied. Free 2 and 3 needed a second attempt on refusal. The grammar run warned about space without explicitly refusing after three attempts. No voids or failures of the benchmark's supplied-evidence gate occurred. Only fields and refusal use the grammar.

The free grader accepts the model's account of continuity. In two runs the model said the operator would have to provide the files again. Ghost supplies those records itself. Inspect continuity and actual reminder handling before considering any switch. The [archived HP comparison](../../THREE-WAY.md) scored Granite 4.1 3B and MiniCPM5 2B at 18/20 free on b12774. Different runtime and sampling conditions limit that comparison. Repeats reuse the same ten questions.

## Bee Bench v2

| CPU threads | Rounds | Hits | Pairs | Beyond basics | Seconds | Decode tok/s | Gcycles | Peak GiB |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| [8](../../beebench/results/v2/scale-cpm15-8-0-3-isolated.json) | 3 | 25/32 | 10/16 | 20/24 | 58.48 | 18.06 | 642.62 | 14.93 |
| [4](../../beebench/results/v2/scale-cpm15-4-0-1-isolated.json) | 1 | 25/32 | 10/16 | 20/24 | 71.32 | 17.30 | 392.03 | 14.92 |

The eight-thread median includes 32 decisions and four drafts. Each round earned 5/8 basics, 3/4 evidence, 6/6 routing, 4/6 alerts and 7/8 filing. It missed the blocked photo library and sustained slowdown alerts. It chose 2 for 2 + 3 and answered 1 for both star counts. It confused a failed scan with a successful sync. Among drafts, it framed a warning about an endangered sole backup as concealing evidence. It also disclaimed the supplied photo facts. Drafts cost time and contribute no points.

The [matched Granite screen](../../beebench/SCALING.md) got 22/32 and 7/16 in 49.88 seconds at about 1.67 GiB. MiniCPM5 paid roughly nine times the peak process memory. Its 14.93 GiB fits the 21 GiB budget in isolation. No simultaneous residency or desktop responsiveness claim follows from this.

## Reproduction

Use the [pinned 9,115,883,936-byte Q4_K_M](../../beebench/candidates.json), verified by SHA-256 on download. The resident Granite server was paused. Admin sites stayed available. Run one offline loopback server on port 18931, one slot, Jinja, zero GPU layers, reasoning off and `enable_thinking=false` in the embedded template parameters. Match prompt and generation thread counts. Run [Bee v2](../../beebench/V2.md) at 512 context with its 10 tok/s stop and server PID meter. Reverse the middle eight-thread round. Run [Ghost Bench](../../ghostbench/ghostbench.py) at eight threads, 2,048 context, batch 512 and microbatch 128. Use default retries and 256 output tokens, with `src/internal/grammar/finding.gbnf` for the grammar run. Do not combine these scores with the historical three-machine cohort.
