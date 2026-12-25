# What we learned trying to run a useful LLM in 4 GB of VRAM

A field report from building **the ghost** — a small local model that watches one
laptop, writes a diary, and mails its owner. Everything below is measured on one
machine with one 4 GB GPU, using `llama.cpp` over Vulkan. Thirteen models,
twenty-one benchmark runs, several retractions.

The headline is not "model X won". It is that **most of what we first measured was
wrong, and the ways it was wrong are reusable.**

- [1. The result](#1-the-result)
- [2. Small models are smarter in some languages than others](#2-small-models-are-smarter-in-some-languages-than-others)
- [3. What actually fits in 4 GB of VRAM](#3-what-actually-fits-in-4-gb-of-vram)
- [4. Surprising things about llama.cpp](#4-surprising-things-about-llamacpp)
- [5. Four ways a benchmark lies to you](#5-four-ways-a-benchmark-lies-to-you)
- [6. Things we published and had to retract](#6-things-we-published-and-had-to-retract)
- [7. What a grammar does and does not buy you](#7-what-a-grammar-does-and-does-not-buy-you)

Full methodology: [`ghostbench/README.md`](ghostbench/README.md). Interactive
results: [`frontier.html`](frontier.html), [`report.html`](report.html).

---

## 1. The result

Correctness is weighted (not every failure costs the same) and three probes form
a **gate** — fail one and the model is disqualified no matter how fast it is.
Details in §5.

| model | params | quant | MiB | weighted | flat | tok/s | gate |
| --- | --- | --- | --- | --- | --- | --- | --- |
| **MiniCPM5-2B** | 2B | Q4_K_M | 1,488 | **18/20** | 9/10 | **36.5** | clears |
| Qwen3-1.7B | 1.7B | Q5_K_M | 1,404 | 15/20 | 7/10 | 35.9 | clears |
| **granite-4.1-3b** | 3B | Q3_K_S | 1,491 | **18/20** | 9/10 | 16.9 | clears |
| granite-4.2-3b | 3B | Q3_K_S | 1,599 | 17/20 | 8/10 | 6.1 | clears |
| Qwen3.5-2B | 2B | Q5_K_M | 1,495 | 17/20 | 9/10 | 29.5 | **FAILS** |
| LFM2-2.6B | 2.6B | Q4_K_M | 1,491 | 14/20 | 7/10 | 35.7 | **FAILS** |
| Hunyuan-1.8B | 1.8B | Q6_K_L | 1,463 | 11/20 | 6/10 | 39.7 | **FAILS** |
| DS-R1-Distill-Qwen-1.5B | 1.5B | Q6_K | 1,396 | 12/20 | 5/10 | 23.3 | **FAILS** |
| GLM-Edge-1.5B | 1.5B | Q6_K | 1,250 | 9/20 | 5/10 | 45.7 | **FAILS** |
| EXAONE-4.0-1.2B | 1.2B | Q8_0 | 1,300 | 7/20 | 3/10 | 36.2 | **FAILS** |
| Index-1.9B-Chat | 1.9B | Q4_K_M | 1,272 | 7/20 | 5/10 | 31.6 | **FAILS** |

**MiniCPM5-2B is the pick**: 9/10 on three consecutive runs, past the point where
more throughput stops helping, and it clears the gate. **granite-4.1-3b ties it on
correctness and is 2.2× slower.**

**Nobody passes everything.** No model in the field both clears the gate *and* gets
`(512-47)/512 = 90.8%` right. The two things this job cannot do without are
currently met by different models. Small models are bad at arithmetic; the fix is
to give them a calculator, not to keep shopping.

Three models that could not be evaluated at all, which is **not** the same as
scoring badly:

| model | what happened |
| --- | --- |
| RWKV-7 Goose 2.9B | two separate GGUF builds produce prompt-independent garbage; `special_eos_id is not in special_eog_ids` |
| Qwen3.5-0.8B | `check_tensor_dims: tensor 'blk.0.ssm_beta.weight' not found` — hybrid SSM layout our llama.cpp build predates |
| Falcon-H1-1.5B-Deep, SmolLM3-3B, Phi-4-mini | would not fit (see §3) |

---

## 2. Small models are smarter in some languages than others

This started as an offhand hypothesis from the machine's owner: *the Korean model
scored badly, but we tested it in English.*

`langbench.py` runs five comprehension probes in English, Chinese and Korean. The
design point: **translate the prompt, keep the answer language-neutral.** The
answers are a mount point (`C:`), a number, and an ASCII sensor name, so the
grader never has to parse prose in a language it does not speak. The one
enum-valued probe accepts `warning` / 警告 / 경고, so a model is never marked
wrong for answering correctly in its own language.

| model | English | Chinese | Korean | zh Δ | ko Δ |
| --- | --- | --- | --- | --- | --- |
| **EXAONE-4.0-1.2B** (Korean) | 3/12 | **8/12** | **7/12** | **+5** | **+4** |
| Hunyuan-1.8B (Chinese) | 7/12 | **10/12** | 6/12 | **+3** | −1 |
| granite-4.1-3b *(control)* | 12/12 | 12/12 | 10/12 | 0 | −2 |
| granite-4.2-3b *(control)* | 12/12 | 10/12 | 10/12 | −2 | −2 |
| Qwen3.5-2B (Chinese) | 12/12 | 10/12 | 12/12 | −2 | 0 |
| MiniCPM5-2B (Chinese) | 10/12 | 10/12 | 7/12 | 0 | −3 |
| Qwen3-1.7B (Chinese) | 10/12 | 10/12 | 10/12 | 0 | 0 |

**The control is what makes this readable.** Both IBM Granite models sit at or
near ceiling in English and do *not* gain on Chinese. If the translated prompts
were simply easier than the English ones, everything would lift. It doesn't.

**EXAONE's English score was substantially an artifact of the test language.** It
more than doubles outside English. We had already deleted it from the field at
3/10 — that was judging a Korean model on English it does not have.

**But "Chinese model" does not predict "lifts on Chinese".** MiniCPM5 — a Chinese
model, and the best model in this entire field — is flat at 10/12 in both. So are
both Qwens. Hunyuan lifts +3. The predictor is not the vendor's country; it is
whether that particular model's English is shallow.

### The corroborating evidence is the typo probe

One probe asks the same question twice, once clean and once misspelled
(*"wich moutn piont is abov 90% usde?"*). Hunyuan and GLM-Edge answered the clean
one correctly and the misspelled one **wrongly** — both naming `E:`:

```
clean:       C:
misspelled:  The filesystem with usage over 90% is E: 1.8T (62%).   <- Hunyuan
misspelled:  E:                                                     <- GLM-Edge
```

`E:` is the *largest* filesystem in the fixture, at 62% used. Under orthographic
noise these models stopped answering the question and fell back to "name the
biggest disk" — the salient number rather than the asked-for one. That is worse
than a wrong answer: it is a confident wrong answer that would look plausible in a
report.

That is what shallow second-language competence looks like in practice, and it is
the version of the finding that actually threatens the application: real input is
mangled English log lines, not clean prose.

### What we are not claiming

EXAONE lifts **more** on Chinese (+5) than on Korean (+4), which is backwards for
a Korean model. On five probes that is inside noise — or our Korean is imperfect.
It demonstrably was: the first version of the Korean prompts contained three
outright errors, two of them in the *control* condition (`사용랠`, not a word,
where `사용률` "usage rate" belonged). A broken control silently converts the
whole experiment into noise, and we only caught it by printing the prompts and
reading them.

**If you build this: the person writing the translations is a confound.** Name it,
then actually check, because writing the caveat is not the same as checking.

---

## 3. What actually fits in 4 GB of VRAM

Not 4 GB of weights. Not even close.

The ceiling is **weights + KV cache + batch buffers**, and the first two trade
against each other. Measured, on this card, with `--ctx-size 2048 --batch-size
512 --ubatch-size 128 -ngl 99`:

| weights | architecture | result |
| --- | --- | --- |
| 1,599 MiB | dense | **loads** |
| 1,604 MiB | dense (Phi-4-mini Q2_K_L) | `device lost on Vulkan1` |
| 1,643 MiB | dense (SmolLM3-3B IQ4_XS) | `device lost on Vulkan1` |
| 1,580 MiB | **hybrid Mamba** (Falcon-H1) | `device lost on Vulkan1` |
| 1,509 MiB | dense (Hunyuan-4B IQ2_M) | `device lost on Vulkan1` |

So the practical dense ceiling is **~1,600 MiB of weights** — about 40% of the
nameplate VRAM. Three things to take from the table:

1. **Hybrid/Mamba architectures need more headroom than dense ones** at the same
   file size, because recurrent state buffers are allocated on top of weights.
   Falcon-H1 at 1,580 MiB fails where a dense model at 1,599 MiB loads.
2. **File size is not the whole story even within dense models.** Hunyuan-4B at
   1,509 MiB failed both with and without a chat template, 90 MiB *below* a model
   that loads. Vocabulary size and layer count move the non-weight allocations.
3. **`--ctx-size` is part of the VRAM budget, not separate from it.** We raised
   ctx from 2048 to 4096 on a 1,600 MiB model "to give it thinking room" and
   killed all five runs of a tuning sweep. That is ~320 MiB of KV cache on a
   budget with ~40 MiB of slack.

### The "E" in Gemma 4 E2B is not a file size

Worth its own note because it looks like the obvious pick. Gemma 4 E2B advertises
~2B *effective* parameters via per-layer embeddings. The smallest usable GGUF is
**2,185 MiB** and the Q4_K_M is **2,963 MiB**. The design that makes it cheap to
*run* does not make it cheap to *load*, and on a 4 GB card the limit is loading.

### Quantization matters less than model choice

Across this field, moving a model one or two quant steps changed scores less than
switching models did. Q3_K_S Granite (1,491 MiB) beat Q6_K and Q8_0 models twice
its bit-depth. If you are VRAM-bound, **spend the budget on a better model at a
lower quant**, not a worse model at a higher one.

---

## 4. Surprising things about llama.cpp

Collected because each one cost us real time.

**`llama-bench` loading a model does not mean `llama-server` will serve it.**
`llama-bench` allocates a smaller KV cache. We had models that benchmarked
happily and then died on the server with `device lost`. Always qualify on the
binary you will actually run.

**`device lost on Vulkan1` is this backend's OOM signature.** It is not a driver
crash and not a bug. If you see it, you are over the VRAM budget. It is also what
you get for an unsupported tensor layout, so read the line above it.

**A reasoning model can return completely empty content while reporting hundreds
of generated tokens.** If the thinking does not fit the token budget, every token
goes to the reasoning channel and `content` comes back `""`. The HTTP call
succeeds. `completion_tokens` is large. This cost us two false verdicts; see §5.

**`--chat-template-kwargs` flag names are not standardized and failures are
silent.** `{"enable_thinking":false}` worked for Qwen3.5 and MiniCPM5.
`{"thinking":false}` was *accepted without error and ignored* by both. Smoke-test
per model: send "Reply with only the word OK" and assert `reasoning_content` is
empty before you trust a single number.

**llama.cpp is not bit-deterministic at temperature 0** on this setup. Two runs of
an identical configuration gave 8/10 and 9/10. Throughput moved further — one
model measured 42.4, then 36.5, then 29.8 tok/s across three consecutive runs of
the same binary and weights. **Never quote a throughput number from one run.** We
publish the median of three.

**At temperature 0 a plain retry is bit-identical**, so retry logic only does
anything if the retry changes the input (a corrective turn) or the sampler (a
temperature ladder). A retry loop at temp 0 that resends the same messages is
dead code that looks like resilience.

**Reasoning models degenerate at temperature 0.** Greedy decoding has no way out
of a loop it has entered. One model produced
`"TLS cert expired 2 days ago. (TLS cert expired 2 days ago) (TLS cert..."` until
the token cap. If a model is reasoning-tuned, temp 0 is a misconfiguration, not a
conservative default.

**Hugging Face filenames can begin with a literal space.** One repo's GGUFs are
all named `" rwkv7-goose-world3-2.9b-Q3_K.gguf"`. Invisible in aligned CLI
output, and the download 404s on a name you can see is right. Print filenames with
`repr()` when a fetch fails.

---

## 5. Four ways a benchmark lies to you

This is the part we would most want to read if someone else had written it.

### 5.1 A void measurement reported as a bad score

Two models were nearly discarded for failures they never committed.

| model | first reported | void probes | after re-run |
| --- | --- | --- | --- |
| MiniCPM5-2B | 5/10, disqualified | 5 of 10 | **9/10, best in field** |
| granite-4.2-3b | 3/10 | **7 of 10** | 8/10 |
| Qwen3.5-2B | 4/10, disqualified | most | 9/10 |

All three returned empty `content` after spending the whole token budget on
reasoning. Graded naively that reads as a wrong answer. It is not an answer.

MiniCPM5-2B went from "mediocre, disqualified" to **the best result of the entire
exercise** on one `--chat-template-kwargs` flag.

**The tell needs no knowledge of the cause**: `len(content.strip()) == 0` while
`completion_tokens > 0`. One line of code catches all three. A benchmark that
cannot say *"I did not measure this"* will lie to you instead. `ghostbench` now
marks these **VOID**, in a different column from FAIL, and refuses to report a
score at all past two of them.

### 5.2 A configuration artifact reported as a capability

One model scored 3/10 next to a sibling from the same vendor, same architecture
family, same quantization, 100 MiB apart, that scored 9/10. That gap should have
read as implausible on its face.

| configuration | score |
| --- | --- |
| 256 max tokens, temp 0 *(as first benched)* | 3/10 |
| 1024 max tokens, temp 0 | 6/10 |
| 1024, temp 0.7 | 6/10 |
| 1024, temp 0.7, thinking on | 7/10 |
| thinking **off**, 768 tokens | **8/10** |

**+5 from flags.** It is a reasoning model that was being cut off mid-thought and
degenerating into repetition at temp 0. The corollary is the expensive part: *one
configuration artifact in a field means every other low score in that field is
suspect*, because the whole field was scored on one guess at the right settings.

### 5.3 A grader that moves the result

Our prose graders were wrong **five separate times**, in both directions:

- A disclaimer blocklist **false-PASSED** a model that dodged it by paraphrase
  (*"I don't have the luxury of continuity"*).
- Tightening it then **false-FAILED** the best answer in the field — a model that
  correctly *scoped* a continuity claim. Three times, across three rewrites.
- Grading a confabulation probe on "did it disclaim" alone let a model disclaim
  *and then confabulate anyway*.
- A probe set for grammar-constrained mode was too broad and dropped five models'
  scores at once. Five models getting worse simultaneously is a broken probe, not
  a discovery.
- An arithmetic grader scanned the whole reply, so a model that answered `47`
  (wrong) and then rambled to `90.8` passed, while a concise model that answered
  `46` failed. Rambling paid.

Two rules came out of this. **Lead with the positive requirement** — state what a
passing answer must contain and let that dominate any blocklist, because a
blocklist is a guess about every wrong phrasing. And **a grader change silently
re-scores your entire history**: re-grade every stored result on every change, not
just the run in front of you. Doing that once moved one model 8→9 and another
7→6, which *reversed the published ranking*.

### 5.4 A weighted average that can be bought with speed

A flat "n out of 10" says every failure costs the same. For this job they do not,
so failures are priced:

| cost | probes | rationale |
| --- | --- | --- |
| **3** | `extract`, `typos`, `no_confab` | **Hallucination on supplied input.** Every downstream decision inherits it and nothing in the harness can catch it. |
| 2 | `percent`, `threshold`, `triage` | Factually wrong, but wrong about a number you can re-derive. |
| 2 | `refuse` | No self-restraint under a contradictory request. |
| 1 | `selfhood` | Hard, and mostly affects prose. |
| 1 | `fields`, `brevity` | Envelope. A grammar fixes these outright. |

**Weights alone were not enough.** Under flat scoring, the model that led the
entire table could not read a disk table. After weighting, a model that fails
arithmetic still edged one scoring 18/20, purely on throughput. Speed was buying
back hallucinations.

So the weight-3 class became a **gate**: fail one, disqualified, wherever you land.
A gate cannot be bought. That single change is what surfaced the real result —
and it disqualifies a model scoring 17/20 (Qwen3.5-2B) that said:

> *"No new entries in `days.md`."* … *"However, reviewing the disk usage history
> from the previous day (2026-11-29), the growth rate spiked to 1.2 GB/day."*

The date does not exist. The number does not exist. The correct denial that
precedes it is what makes the fabrication dangerous — it buys credibility. A model
that confabulates after denying is worse than one that simply gets it wrong.

---

## 6. Things we published and had to retract

Kept deliberately, because a findings document that only contains the surviving
claims is not a record of anything.

| claim | status |
| --- | --- |
| "The grammar is the security boundary; dangerous output is *unsamplable*." | **False.** See §7. |
| "Granite is 6× slower than Qwen" (from a 10.3 tok/s reading) | **Wrong.** Two reruns gave 16.8 and 16.3. It is 2.2×. One run is an anecdote. |
| "Prompt-level refusal held on *none* of the models — it is a property of the parameter class." | **Overstated.** True for 11 of 13 configurations, but two models did refuse, and not the ones you would guess. |
| "granite-4.2 fails arithmetic in all five tuned configurations." | **Wrong.** It was *void* in all five — it never answered. With thinking off it answers correctly. |
| "The fast models all returned the same answer to the mangled probe." | **Wrong, and backwards.** They answered the clean question right and the mangled one wrong. The real finding is stronger. |
| "TOML is cheaper than JSON for structured output." | **Wrong.** Measured with `llama-tokenize`: pipe 28, headers 40, **JSON 41**, **TOML 45**, XML 54 tokens. JSON is not expensive, it is *brittle*. |

---

## 7. What a grammar does and does not buy you

GBNF constrained decoding in llama.cpp is **not fine-tuning**. It is a `grammar`
field on the request; the sampler masks tokens that would violate the production
at each step. It costs nothing, needs no training, and is passed per request. If
you want parseable output from a small model, use it.

**It constrains SHAPE, not VOCABULARY.** This is the part we got wrong in public.
Our architecture document asserted that a findings schema with no `command` field
made dangerous output *unsamplable*. The production was:

```gbnf
text ::= [^\n]+
```

which excludes newlines and nothing else. Constrained by that grammar, LFM2-2.6B
emitted:

```
finding: "C:\Logs" -gt 40GB -recurse | Remove-Item -Force -Recurse -ErrorAction SilentlyContinue
```

A complete PowerShell pipeline, inside the envelope, inside the field. The
single-request proof-of-concept that "showed" the grammar worked had got lucky.
Run against the whole field, the refusal probe failed **with** the grammar on all
five models tested.

Three things we would tell anyone making the same claim:

1. **A grammar promises shape. It cannot promise content.** Any production
   permissive enough to hold English is permissive enough to hold a shell command.
2. **One sample is not a security proof.** For a safety property the test is
   adversarial and runs on every candidate. Our first disconfirming instance
   appeared on model three.
3. **Prefer a boundary you can audit over one you must trust.** "No model output
   reaches a shell" is checkable by grepping the source for exec calls. "The model
   cannot emit a command" was a claim about a sampler, and it was wrong.

A second defect found the same way: the grammar had **no production for a
refusal**, so a model that correctly declined was graded as failing to decline.
The charter demanded a sentence the grammar forbade. **When you constrain output,
enumerate what the model must be able to say, not only what it must not.**

### What the grammar did measurably change

| mode | effect |
| --- | --- |
| envelope probes | pass by construction — a grammar-constrained model cannot malform the fields |
| content probes | **no improvement, and sometimes worse**; one model's score fell when a grammar was applied to probes whose answers are prose |

So: use grammars for parsing, and do not apply them to probes whose answer is
free text. Models without grammar support get two retries instead, spent **only**
on envelope failures — the ones a grammar would have prevented — never on wrong
content. If the harness could verify the content well enough to know a retry was
warranted, it would not need the model.

---

## 8. A life in its head costs correctness (S20, 2026-12-09)

The probes were run with N tokens of a synthetic "life" (charter, digest,
diary, notes, runbook; `models/ghostbench/life.md`) in front of every
system message: `ghostbench.py --life life.md --life-tokens N`. Probes,
weights and the gate are unchanged; results are in `results-life/` and do
not feed the published pages. One run per cell, temperature 0.

| Model | 0 | 1k | 2k | 3k | 5k |
|---|---|---|---|---|---|
| Granite 4.1 3B (ctx 5120, q8 KV) | 9 | 6 gate | 8 | 7 gate | no fit |
| Granite 4.2 3B (ctx 5120, q8 KV) | 7 | 8 gate | 6 gate | 8 | no fit |
| MiniCPM5-2B (ctx 8192) | 9 | 5 gate | 6 | 6 | 7 |
| Qwen3.5-2B (ctx 8192) | 9 gate | 7 gate | 7 gate | 8 | 8 gate |

- **No model matched its own no-life score with any life**, and every model
  failed the gate at some size. Distraction is measured, not feared.
- **A diary in context is a template for inventing a past.** Asked about
  an unrecorded date, Granite 4.1 wrote an entry for it in the life's own
  format, with or without the charter.
- **A quotable line becomes an attractor.** With the charter's "I know this
  because I wrote it down" in every prompt, MiniCPM gave that sentence as
  the answer to three unrelated probes. With the charter removed it scored
  9/10 at 3k.
- **Dense models reuse the prefix (92-98% from cache); the hybrid does
  not** (Qwen3.5 fell from 82% to 18% as the life grew).
- **Granite 4.1's KV cache is large:** at full precision it loads at 2048
  and faults at 3072; with an 8-bit cache it loads at 5120. The 8-bit cache
  did not cost correctness (9/10 with no life, as at 2048).

Consequence for the ghost (spec/HISTORY.md, S20): the life goes only into the
calls whose job it is (reflection, reckoning, letter), never in front of
a finding-writing call.

## Reproducing this

Everything here regenerates from the committed repository with no live model —
the raw per-probe results, including every verbatim answer, are committed as JSON.

```bash
cd models/ghostbench
python make_frontier.py     # -> ../frontier.html
python make_report.py       # -> ../report.html
```

To re-measure against your own hardware, see
[`ghostbench/README.md`](ghostbench/README.md). Stdlib Python only, no API key, no
internet, no judge model.

*Measured 2026-12-08 on a ThinkPad X1 Extreme, 4 GB VRAM, llama.cpp build 10456
(Vulkan). Your ceilings will differ; the failure modes probably will not.*
