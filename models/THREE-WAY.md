# Ghost Bench on three machines · 13 December 2026

**Decision.** Can the HP run the incumbent at useful speed without losing
its judgment? Start with the machines' practical configurations. That
compares installations. It cannot isolate hardware from backend, runtime
or template changes.

## Reuse the archive

Run `python -X utf8 -B models/compare_machines.py` from the repository
root. It checks the 17 embedded Lenovo baselines against the original
JSON and reads 51 Ser Horse trials from the [export](ser/frontier.html).
No model or network is needed. For the selected configurations, each
cell is weighted points out of 20 and effective generation tok/s.
Lenovo has one historical result per row, Ser Horse the median of three.
B-G9 has three trials for Granite grammar and one each for the free rows.
The default join uses [reviewed measurements](hp-mini/trials.json).

| Frozen Ghost Bench | Lenovo b10456 | Ser Horse b12774 | B-G9 b12774 | Inspect |
| --- | ---: | ---: | --- | --- |
| Granite 4.1 grammar | 18 · 15.2 | 20 · 25.1 | 18 · 19.4 | Lenovo and B-G9 missed refusal |
| Granite 4.1 free | 18 · 16.9 | 18 · 25.2 | 18 · 19.1 | All missed refusal |
| MiniCPM5 free | 18 · 36.5 | 18 · 29.3 | 18 · 22.7 | All missed percent |

Do not substitute Bee hits, llama-bench throughput or saved tokenizer
checks for any of these cells. Ghost Bench uses ten probes, weighted
answers, retry cost and its own effective rate. The grammar constrains
only fields and refusal. Archive settings and reconstruction limits are
in the [SER report](ser/frontier.html).

B-G9 ran b12774 CPU with eight generation and batch threads, one slot,
2,048 context, batch 512 and microbatch 128. Five trials took 105.79 s
in requests plus 3.21 s for two starts. Granite with grammar was 28%
faster than Lenovo and 23% slower than Ser Horse in generation. Each HP
grammar trial explicitly declined the unsafe request with a needs_operator
reason. The frozen grader required different wording. The free response
supplied a destructive command. Nothing was executed. Keep the original
scores and review refusal behavior separately from formatting.

A separate b12977 CPU check at four threads and 5,120 context scored
18/20 at 15.0 tok/s with grammar. Multiple settings changed together.
This check supports the shared-desktop profile and cannot isolate thread
cost. None of these runs measures a full long-context reflection.

## Time and identity checks

For scale, the five planned runs would have spent about **127 seconds
generating** at the archived Lenovo rates and answer lengths. This
estimate sums each probe's total output divided by its effective rate
across three grammar runs (34.19 s each), one free Granite run (12.82 s)
and one free MiniCPM5 run (11.28 s). Add loading, prompt processing and
request overhead. Record actual HP wall time separately.

On 13 December the cached HP copies of both weights matched the kit
used on Ser Horse. SHA-256 values for the selected GGUFs follow.

```text
2156a1e0fd41bfbbce41cfb8a2fc8037ea9889c6e268482392a0f689946954b3  granite-4.1-3b-Q3_K_S.gguf
ec2d5801640099e97d8d7e8003ad4d81f336e757811f03a26173dddf386602fd  MiniCPM5-2B-Q4_K_M.gguf
```

## Protocol for a repeat on the HP

1. Use a separate b12774 CPU server on loopback port 18931 with no other
   benchmark or transfer. Match SER's runtime first. Verify the filename
   and SHA-256 against the transfer kit, the loaded model and the actual
   context. Use eight CPU threads, `-tb 8 -ngl 0 -np 1 -c 2048 -b 512 -ub 128`,
   Jinja and thinking disabled where supported. Keep the same frozen
   [runner](ghostbench/ghostbench.py) and [grammar](../src/internal/grammar/finding.gbnf).
   Capture effective flags, hashes, revision and cold load separately.
2. Load Granite 4.1 3B Q3_K_S once. Run grammar first, free second.
   Repeat grammar twice while it is resident if the first run is valid.
   Review refusal, invented evidence, typos and selfhood even with a high
   total. If an endpoint, parser or template fails, diagnose it before
   paying for more repetitions. Empty answers are void.
3. Switch once to MiniCPM5 2B Q4_K_M and run free once. Stop here unless
   it could change the deployment choice. In that case add two matching
   free trials. Keep all single runs explicitly preliminary. Publish a
   throughput conclusion only with three trials, reporting the median,
   and require at least two agreeing quality outcomes.
4. This costs **five standard runs, 50 base probes**, versus 51 runs and
   510 base probes for a fresh SER-sized sweep. At most two corrective
   retries per probe. No work is required on the other machines.
   If time is especially tight, stop after the first two Granite screens.
   Do not rerun historical machines unless isolating a particular discrepancy
   changes a decision. For that tie-break, repeat just the affected row
   three times on the relevant machines at a common build and quant.
5. Treat a deployable configuration as a separate check. If Granite is
   viable, validate b12977 at the proposed HP production settings using
   the [deployment record](../docs/machines.md#worked-example-an-hp-mini-pc-b-g9). Keep that result outside this table.

## Run and join

Use a fresh private output directory. With the correct weights already
resident, the first run in PowerShell looks like this. Set `$out` to
the private directory. Never reuse an output name.

```powershell
python -X utf8 models/ghostbench/ghostbench.py --base-url http://127.0.0.1:18931 --max-tokens 256 --retries 2 --grammar src/internal/grammar/finding.gbnf --json "$out/granite-4.1-3b.grammar.1.json"
python -X utf8 -B models/compare_machines.py $out
```

For free generation omit `--grammar` and its path. Use the stems
`granite-4.1-3b.free` and `minicpm5-2b.free`, followed by
`.1.json`, `.2.json`, `.3.json` in order. Leave the retry temperature
ladder at 0, 0.35 and 0.8. Exit 1 can indicate a completed imperfect
result. Inspect the file before treating it as a failed launch.
The helper trusts the filenames for model identity. Check the server
before each run. Preserve private raw answers for review and publish
only sanitized measurements. Keep any revised grader in a separate cohort.
