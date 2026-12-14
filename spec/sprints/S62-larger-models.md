# S62 · Do larger models earn their keep on a shared PC?

In progress. Independent of S61. [LFM2.5 screening](../../models/beebench/SCALING.md)
is complete. [Gemma 4 and Qwen3.5 4B](../../models/hp-mini/README.md) passed
offline loading and one short text request. Their [resident and isolated screens](../../models/beebench/SCALING.md) are recorded. The [MiniCPM5 15B trial](../../models/hp-mini/minicpm5-15b/README.md) includes three eight-thread Bee rounds and a separate four-thread screen. The full five-model comparison is pending.

Keep the [26-model baseline](../../models/beebench/FLEET.md)
and its original runtime intact. GPT-OSS 20B is an existing comparison at
19/32, 151 seconds and 20.38 GiB peak. No repeat download is needed.

## Download plan

Use the [manifest](../../models/beebench/candidates.json) in order.
It pins a Hugging Face revision, one text GGUF, bytes and LFS SHA-256 per
candidate. See [architecture notes and sources](../../models/beebench/CANDIDATES.md).

| Order | Model | GB | Question |
| --- | --- | ---: | --- |
| 1 | LFM2.5 8B A1B Q4_K_M | 5.16 | Can sparse routing beat GLM-Edge on changed evidence? |
| 2 | Gemma 4 E2B IT Q4_K_M | 3.11 | Does it write more faithful drafts than Gemma 3 1B? |
| 3 | Nemotron 3 Nano 4B Q8_0 | 4.23 | Does the hybrid design lower prompt cost? |
| 4 | Qwen3.5 4B Q4_K_M | 2.74 | Do gains over 2B justify extra time and output tokens? |
| 5 | MiniCPM5 15B A2.5B Q4_K_M | 9.12 | Does the larger MoE improve on MiniCPM5 2B? |

Total 24,352,805,952 bytes (22.68 GiB), excluding runtime and temporary
storage. Check free space on the destination and cache volumes, allowing
for a second copy if needed. Check for existing matching hashes first.

- Stage [llama.cpp v1.1.1](https://github.com/ggml-org/llama.cpp/releases/tag/v1.1.1)
  alongside b12774. Verify the release asset digest, Windows CPU build
  identity and MiniCPM5 MoE support before fetching the largest file.
- Fetch one file at a time with the [Hugging Face CLI](https://huggingface.co/docs/huggingface_hub/en/guides/cli)
  and Xet in an isolated tools environment. Use
  `hf download REPO FILE --revision REVISION --local-dir STAGING`.
  Keep concurrency modest. For a plain HTTPS fallback, use curl with
  redirects, failure handling, retries and resume to a partial file.
  Reuse partial data only for the same revision. Stop on access restrictions.
- Check length and SHA-256 before an atomic same-volume rename. Preserve
  mismatches for diagnosis. Skip verified files on restart. No bulk repository
  clones, vision projectors or extra quants. Never transfer during timed runs.

## Measurement and decision

1. Run GLM-Edge and Granite 4.1 controls on both builds. Keep the new build
   in a separate cohort. Record build, template, model hash, machine profile
   and parser settings. Check constrained output and a free draft before scoring.
2. Run one model at a time on four CPU threads, zero GPU layers, one slot,
   512 context and the frozen Bee v2 suite. Apply the existing first-round
   speed stop below 10 decode tok/s after at least eight decoded tokens.
   Aim for 15–35 tok/s. Stop at one third of visible RAM or if desktop work
   suffers. Record early stops and incompatible formats separately from scores.
3. Complete three rounds per survivor. Report hits, complete pairs, work
   excluding basics, draft errors, warm seconds, cold load, tokens, CPU cycles
   per task, resident peak and available RAM. Include a repeatable foreground
   desktop task with idle and loaded timings. Report back after this batch.
4. Publish a separate selectable cohort in admin and demo. Preserve historical
   hallucination flags. Send frontier candidates, including prior gate failures,
   and the incumbent to Ghost Bench only after a real-context memory check.
   Keep prompt and grader versions separate. Test CPU versus Vulkan later
   on the same file and revision so backend effects can be isolated.

Done when all five have a verified result or documented stop, and the report
recommends a worker, a Ghost candidate or neither with evidence of cost and
failure modes. No automatic model switch.
