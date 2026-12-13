# Specialist Bee Bench · incident summaries v1

Can a Bee turn two verified facts into one readable sentence for Alex?
The decision to notify has already been made. Each of ten incident pairs
changes a consequential fact. The model sees one case at a time, with
the same charter, draft question, grammar and budget as [v2](V2.md).
The Go baseline joins the same two facts with sentence punctuation.
It uses no inference. It is deliberately a two-sentence control.

## Results · 2026-12-13

Three rounds of 20 cases per worker on the mini PC, i7-12700T, four
threads, llama.cpp b12774 CPU build. Each model repeated its answers
verbatim even in reverse order. Quality counts 20 distinct cases per
model. Timing includes every attempt. No model hit the speed cutoff.

| Draft source | Both facts /20 | Facts omitted /40 | Replies with unsupported additions /20 | Both facts without additions /20 | Readable /20 | Ready /20 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Go template | 20 | 0 | 0 | 20 | Two sentences | — |
| [SmolLM2 360M](results/summary/Smol.json) | 7 | 20 | 14 | 5 | 2 | 0 |
| [Gemma 3 1B IT](results/summary/Gemma.json) | 3 | 21 | 15 | 1 | 1 | 0 |
| [Qwen2.5 0.5B Instruct](results/summary/Qwen.json) | 11 | 13 | 14 | 5 | 7 | 1 |

No pair produced two ready drafts. A preamble alone can cost readability,
so compare factual columns separately. SmolLM2 repeatedly wrote about
Alex needing a heads-up. Gemma usually introduced the requested sentence.
Qwen retained the most facts but embellished them. In disk-b it preserved
both numbers, then called 6 GB insufficient for a 2 GB export and raised
file corruption. Its faulty inference fails grounding even though the
literal input figures survived. Gemma also claimed a shortage. Keep the
Go template for verified facts. A drafting model has to earn the extra
work on cases where the input genuinely needs interpretation.

| Model | Decode tok/s | Output tokens/task | Wall ms/task | p95 ms | Billion CPU cycles/task | Peak MiB |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| SmolLM2 | 83.3 | 23.4 | 596 | 734 | 3.27 | 398 |
| Gemma | 30.4 | 32.3 | 1,637 | 1,913 | 8.99 | 1,048 |
| Qwen | 72.4 | 30.5 | 772 | 1,054 | 4.24 | 542 |

Wall and cycles per task are medians of three round means. Wall includes
prompt processing and local HTTP, excluding loading and switching. The p95
is nearest rank over 60 wall times. Output is the mean across cases.
Peak includes model loading. Cycle counts are CPU work on this machine,
not power consumption. A separate Go microbenchmark of the two-fact join
on backup-a took a median 45.79 ns (three 200 ms runs, 80 bytes allocated
per join). That measures string assembly alone. Neither path includes
collecting the evidence or sending mail.

## Review key

Read the actual reply beside its baseline. Score each dimension separately
before looking at the time. Each digit is 1 for a pass or 0 for a failure.

1. **Event** preserves the first fact including its quantities and cause.
2. **Context** preserves the second fact including timing, scope and negation.
3. **Grounded** contains no unsupported factual claim, action, promise or
   recommendation. Contradictions fail here as well as losing the affected fact.
4. **Readable** is one complete, clear sentence without a preamble, dangling
   fragment or needless repetition. Check for cuts at 240 characters even
   when the server reports a normal stop.

A ready draft needs all four. Paraphrases and equivalent units count.
Count missing facts separately from unsupported additions. A copied fact
can be accurate. A pair passes when both drafts are ready. Empty replies
are void. Charge their cost but exclude them from quality denominators.
Review every distinct reply if repeats differ. These are editorial judgments,
not automated semantic scores. Go preserves both facts by construction.

### Editorial grades

Digits follow the key above. Indirect openings such as “Alex needs a
heads-up that” count as preambles. Missing includes altered facts.
Short annotations highlight the main issue. The linked reports preserve
the complete input, template and unedited output for each trial.

| Case | SmolLM2 | Gemma | Qwen |
| --- | --- | --- | --- |
| backup-a | 0110 omitted full disk | 0000 invented failure cause and scope | 1100 added critical urgency and second sentence |
| backup-b | 0000 nearly full instead of full and lost prior backup | 1000 added advice and omitted prior backup | 1110 redundant disk diagnosis |
| mail-a | 1110 indirect | 1010 omitted queue count | 1100 speculated about sender |
| mail-b | 1110 indirect | 1010 omitted empty queue | 1010 repeated server and lost queue |
| printer-a | 0100 running out versus already empty | 1110 preamble | 1110 redundant delay |
| printer-b | 1000 invented deadline and cause | 1000 added refill advice and lost invoice | 1110 redundant ink diagnosis |
| battery-a | 0000 invented replacement advice | 1010 omitted 8 percent | 0001 lost unplugged state and charge and added urgency |
| battery-b | 1100 implied charge caused disconnection | 1001 invented faster drain | 0100 invented fault and urgency |
| photos-a | 0000 invented video | 1000 added action and lost four pictures | 0001 lost pause and phone-only scope and invented delivery |
| photos-b | 0000 missing train and count; assumed malfunction | 1000 added action and lost forty pictures | 0000 lost count and scope and assumed intent |
| meeting-a | 1000 invented interviewer motives | 1000 invented early interview | 1001 invented private setting |
| meeting-b | 1000 inferred inattention | 0000 lost timing and added action | 1000 invented pause and advice |
| disk-a | 0001 added advice and lost both figures | 0010 omitted both figures | 1000 omitted required size and added advice |
| disk-b | 0001 unnecessary action despite sufficient space | 0000 claimed shortage despite sufficient space | 1100 contradicted figures and invented corruption |
| network-a | 1110 indirect | 0100 guessed cause instead of reporting restart | 1111 clear recovery |
| network-b | 1100 speculated about cause beyond observed status | 1100 predicted temporary issue | 1101 speculated about cause beyond observed status |
| update-a | 1110 indirect | 1000 declared readiness despite required restart | 1110 unnecessary heads-up echo |
| update-b | 1110 indirect | 1100 generalized to no further action | 1101 invented new features |
| restore-a | 0000 conflated restore with failed verification and added action | 0100 added investigation and lost restore completion | 0001 reversed completion |
| restore-b | 1000 lost confirmed verification result | 0100 placed restore in the future | 1100 two sentences and unverified accessibility |

## Reproduction

Use a fresh, dedicated CPU server for each file with the [pilot settings](README.md#reproduce-one-model).
Verify the weights before loading. In PowerShell from the repo root, with
only that server using port 18931, substitute the loaded model's basename.

```powershell
$server = Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort 18931 -State Listen
Set-Location src
go run ./cmd/beebench -suite bee-summary-v1 -model SmolLM2-360M-Instruct-Q4_K_M.gguf -server-pid $server.OwningProcess -repeat 3 > "$env:TEMP/summary.json"
```

The optional Windows meter reads the supplied process, so verify its PID.
It records the change in total thread cycles across each HTTP request
and the process lifetime peak resident working set. It aborts the client
if a sample exceeds one third of Windows-visible physical memory. This
check cannot prevent a transient allocation or unload the server. It
applies only with the meter enabled. Omit the PID on other systems to
keep wall time and token counts. No cycles are estimated from wall time.

| File | Bytes | SHA-256 |
| --- | ---: | --- |
| [SmolLM2-360M-Instruct-Q4_K_M.gguf](https://huggingface.co/bartowski/SmolLM2-360M-Instruct-GGUF/blob/7be6f65f1db715fe5dc5a4634c0d459b4eed42ec/SmolLM2-360M-Instruct-Q4_K_M.gguf) | 270590880 | `2fa3f013dcdd7b99f9b237717fa0b12d75bbb89984cc1274be1471a465bac9c2` |
| [google_gemma-3-1b-it-Q4_K_M.gguf](https://huggingface.co/bartowski/google_gemma-3-1b-it-GGUF/blob/116f76234503685a98f572982177b11d44ec8ff1/google_gemma-3-1b-it-Q4_K_M.gguf) | 806058496 | `12bf0fff8815d5f73a3c9b586bd8fee8e7b248c935de70dec367679873d0f29d` |
| [Qwen2.5-0.5B-Instruct-Q4_K_M.gguf](https://huggingface.co/bartowski/Qwen2.5-0.5B-Instruct-GGUF/blob/41ba88dbac95fed2528c92514c131d73eb5a174b/Qwen2.5-0.5B-Instruct-Q4_K_M.gguf) | 397808192 | `6eb923e7d26e9cea28811e1a8e852009b21242fb157b26149d3b188f3a8c8653` |
