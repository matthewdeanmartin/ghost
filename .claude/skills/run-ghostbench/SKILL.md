---
name: run-ghostbench
description: Benchmark a local GGUF model with ghostbench and langbench, then regenerate the result pages. Use when asked to bench a model, score a new model, test whether a model can do the ghost's job, compare models, add a model to the frontier, or re-run the bench. Covers starting llama-server with the right flags, the void-detection check that must pass before any score is believed, repeat runs for throughput, and rebuilding frontier.html / report.html / docs.
---

# Running ghostbench on a new model

The bench is **frozen**. Do not add probes, change weights, or alter the gate
without being asked — `models/FINDINGS.md` and the published pages depend on the
current definitions, and a grader change silently re-scores the whole archive.

## 0. Before anything: does it even fit?

The dense ceiling on the target machine is **~1,600 MiB of weights**. Check the
file size first and skip the rest if it is over.

```bash
ls -l /e/github/gobbonet/models/<model>.gguf
```

Hybrid / Mamba / SSM architectures need **more** headroom than dense ones at the
same size — ~1,500 MiB. `device lost on Vulkan1` is this backend's OOM signature.
A different error (`check_tensor_dims: tensor '...' not found`) means the
llama.cpp build does not support the architecture; that is **unevaluable**, not a
bad model, and should be recorded as such.

## 1. Start llama-server

```bash
S=/e/github/gobbonet/llama-cpp/llama-server.exe
"$S" -m /e/github/gobbonet/models/<model>.gguf \
  --host 127.0.0.1 --port 18800 --ctx-size 2048 \
  --batch-size 512 --ubatch-size 128 --device Vulkan1 -ngl 99 --jinja \
  --chat-template-kwargs '{"enable_thinking":false}' > /tmp/bench.log 2>&1 &
```

Notes that have each cost real time:

- **`--ctx-size` is part of the VRAM budget.** Raising it to 4096 on a 1,600 MiB
  model kills the load. Leave it at 2048.
- **Single-quote the kwargs.** Unquoted, the shell strips the quotes and the
  server refuses to start.
- If `--jinja` fails, retry without it before concluding anything.
- Bind `127.0.0.1`, never `0.0.0.0`.

## 2. MANDATORY: the thinking-off smoke test

Do this before believing a single number. Skipping it is how three models got
false verdicts.

```bash
curl -s http://127.0.0.1:18800/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -d '{"messages":[{"role":"user","content":"Reply with only the word OK."}],"max_tokens":200,"temperature":0}' \
  | python -I -c "import json,sys; m=json.load(sys.stdin)['choices'][0]['message']; print('content=%r'%(m.get('content') or '')); print('reasoning_len=%d'%len(m.get('reasoning_content') or ''))"
```

**Require `content` non-empty and `reasoning_len=0`.**

If reasoning is non-zero, the flag was ignored. Try `{"thinking":false}` and
`{"enable_thinking":"false"}` — flag names are not standardised and a wrong name
is **accepted silently**. If none work, raise `--max-tokens` to 768+ instead and
expect worse throughput.

Why this matters: a reasoning model whose thinking does not fit the budget returns
**empty content** while reporting hundreds of generated tokens. MiniCPM5-2B
benched 5/10 and disqualified that way, and 9/10 — best in field — once fixed.

## 3. Run the bench

```bash
cd /e/github/ghost/models/ghostbench
export PYTHONIOENCODING=utf-8        # the console is cp1252; CJK output crashes without this
python ghostbench.py --base-url http://127.0.0.1:18800 \
  --retries 2 --max-tokens 768 --temp 0.0 \
  --label <model-tag> --json results/<model-tag>.free.json
```

Use a lowercase hyphenated tag matching existing files (`minicpm5-2b`,
`qwen3-1.7b`). The page generators key off the filename.

### Read the output before the score

- **Any `VOID` line → the run is suspect.** Two or more and ghostbench says
  `THIS RUN IS NOT SCOREABLE`. Fix §2 and re-run; do not record the numbers.
- **`GATE FAILED`** means the model hallucinated about input it was handed
  (`extract`, `typos`, `no_confab`). That is disqualifying regardless of speed.
- **Open the JSON and read one wrong answer per failing probe.** A score alone
  cannot distinguish "wrong" from "truncated" from "never answered". A 3/10 next
  to a sibling model's 9/10 is a bug report about the harness.

## 4. Repeat runs — two agree or it is an anecdote

Correctness is stable; **throughput is not**. One model measured 42.4, then 36.5,
then 29.8 tok/s across three consecutive identical runs.

Run it three times, keep the extras out of the charts, and publish the **median**:

```bash
python ghostbench.py ... --json results/<tag>-r2.free.json
python ghostbench.py ... --json results/<tag>-r3.free.json
mkdir -p results/repeats && mv results/<tag>-r[23].free.json results/repeats/
# then make results/<tag>.free.json the median-speed run, and record the spread
# in its "repeats" field (see results/minicpm5-2b.free.json for the shape)
```

If the three runs disagree on **correctness**, say so and do not average it.

## 5. Language check, if the model is not natively English

```bash
python langbench.py --base-url http://127.0.0.1:18800 --lang all \
  --max-tokens 768 --label <tag> --json results-lang/<tag>.json
```

Always include a **control** — a model expected to be flat (Granite is at ceiling
in English and does not lift on Chinese). Without a control, a lift is
indistinguishable from the translated prompts simply being easier.

A one-probe delta is noise. The translations were written by an LLM and had three
outright errors in the first version, two in the *control* condition — so report a
gap as evidence about the pair (model, prompt), never about the model alone.

## 6. Stop the server, rebuild the pages

```bash
powershell -NoProfile -Command "Get-Process llama-server -EA SilentlyContinue | Stop-Process -Force"
cd /e/github/ghost/models/ghostbench && python build_pages.py
```

That regenerates `models/frontier.html`, `models/report.html`, and `docs/` for
GitHub Pages, reading every number from `results/*.json`. It needs no model
running.

## 7. Update the prose — the pages do not do this for you

`build_pages.py` computes the tables, but `models/README.md` and
`models/FINDINGS.md` contain written claims. If the new model changes the ranking,
clears or fails the gate, or contradicts a stated finding, **edit the prose and say
what changed.** Retractions stay in the record; see `FINDINGS.md` §6 for the form.

## 8. If a grader is changed

Re-grade the entire archive, not just the new run. Doing this once moved one model
8→9 and another 7→6 and reversed the published ranking. The snippet is in
`models/ghostbench/README.md` → "Re-grading stored results". Mark re-scored runs
with a `regraded` field.

## Reference

- Probes, weights, gate, void detection: `models/ghostbench/README.md`
- What was learned and retracted: `models/FINDINGS.md`
- Per-model fail lists and VRAM table: `models/README.md`

## Before you believe any timing number

**Prove the run did the work.** The ghost takes an OS-handle run lock, so a
second invocation while one is live prints `another ghost run is in progress`
and exits **0** in about 130 ms. Timing the binary therefore measures the lock,
not the model -- which once produced a convincing 127 ms "run" against a real
baseline of 50 seconds, repeated four times.

Exit code 0 is correct there; declining to run concurrently is not an error. So
check the *output*, not the status:

```bash
out=$(./ghost.exe run --once 2>&1)
echo "$out" | grep -q "in progress" && { echo "SKIP: lock held"; continue; }
echo "$out" | grep -oE "[0-9]+ findings"   # a sample with 0 findings is not a sample
```

Check for a live process first:

```bash
tasklist | grep -i ghost
```

A spectacular speedup is when to distrust the harness most, not least.
