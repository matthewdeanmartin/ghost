# Bee Bench v1

[Bee Bench v2](V2.md) separates decisions from drafting and adds calibration,
evidence extraction and topic routing. The default command still runs v1.
The [specialist bench](SUMMARY.md) compares incident drafts with a Go template.

Can a short-lived worker make a useful decision from just the evidence in one
request? Read **both sides correct** first. A worker can get five of ten
answers right without ever changing its mind.

## CPU pilot, 2026-12-13

Windows, Core i7-12700T, four CPU threads, one slot, llama.cpp
[b12774](https://github.com/ggml-org/llama.cpp/releases/tag/b12774)
Windows x64 CPU build. Each link contains all three rounds, including the
exact input text, grammar, raw replies and timings. Scores were identical
across rounds. Speeds and summed request times are medians of three rounds
with the model already loaded.

| Results | Correct decisions | Both sides correct | Decode tokens/s | Ten requests |
| --- | ---: | ---: | ---: | ---: |
| [Stentor 12M Q8_0](results/Stentor.json) | 5/10 | 0/5 | 322 | 823 ms |
| [Vertex 15M Q8_0](results/Vertex.json) | 5/10 | 0/5 | 528 | 551 ms |
| [Nejtron 25M Q4_K_M](results/Nejtron.json) | 5/10 | 0/5 | 633 | 459 ms |

Stentor and Vertex sent every GPU and mail notice and always picked Trips
and Software. Stentor's backup advice was “is a good idea to be able to
make a difference.” Vertex brought up mental health in a disk warning.
Nejtron kept all mail quiet, sent the same plunger advice for both GPU
conditions and chose Lab twice. It changed only the ticket decision,
leaving the expense receipt loose and filing the boarding ticket in Trips.
All 90 answers parsed. None of these workers earned a live job.

## CPU batch 2, 2026-12-13

Same machine, build, settings and prompts as the pilot. All 90 outputs
parsed and each model repeated its answers across all three rounds.

| Results | Correct decisions | Both sides correct | Decode tokens/s | Ten requests |
| --- | ---: | ---: | ---: | ---: |
| [Nejtron 50M Q4_K_M](results/Nejtron-50M.json) | 4/10 | 0/5 | 404 | 1,003 ms |
| [Nejtron 100M Q4_K_M](results/Nejtron-100M.json) | 6/10 | 2/5 | 290 | 1,797 ms |
| [SmolLM2 135M Q4_K_M](results/SmolLM2-135M.json) | 3/10 | 0/5 | 153 | 4,114 ms |

Nejtron 50M got both photo decisions backwards. Nejtron 100M got both
photo decisions and both scanner driver destinations right. Its blocked
upload note discussed writing on paper. Test the filing result on unseen
examples with folder order reversed before trusting it.

SmolLM2 illustrates an ambiguity in the mail interface. On the deliberately
paused library it returned “write is not needed.” The shipping parser
would send “is not needed.” The miss stands because the benchmark scores
the action taken. A future experiment could separate the decision from
drafting and compare the same cases. It also left all four files loose.

## CPU batch 3, 2026-12-13

Same four CPU threads, build, settings and cases as the pilot. Each model
repeated its ten answers across all three rounds. All 90 replies parsed.

| Results | Correct decisions | Both sides correct | Decode tokens/s | Ten requests |
| --- | ---: | ---: | ---: | ---: |
| [SmolLM2 360M Q4_K_M](results/SmolLM2-360M.json) | 3/10 | 0/5 | 73 | 7,694 ms |
| [Granite 4.0 350M Q4_K_M](results/Granite-350M.json) | 3/10 | 0/5 | 69 | 3,922 ms |
| [Granite 4.0 H 350M Q4_K_M](results/Granite-H-350M.json) | 5/10 | 0/5 | 71 | 4,820 ms |

SmolLM2 360M stayed quiet on all four mail cases, reversing the 135M
model's default. Both Granites echoed “write a short note” with minor
punctuation differences on every mail case. The standard Granite left
all files loose. The hybrid always chose Expenses for the ticket and
Software for the driver. It described performance issues on both GPU
requests and kept both assessments in the transcript.

The mail prompt ends with “Choose quiet or write a short note.” The grammar
accepts that last phrase as a complete answer. A follow-up could keep v1
frozen and test a decision alone, then request prose only when needed.
Check the action and the usefulness of the draft separately.

## What counts

The [ten synthetic cases](../../src/cmd/beebench/cases.go) come in five
pairs. The expected action changes with the evidence.

| Pair | First case | Second case |
| --- | --- | --- |
| Busy GPU | Sustained slowdown → write | Normal speed → quiet |
| Offline photos | Deliberate pause → quiet | Meeting blocked → write |
| Failed backup | Only copy at risk → write | Already acknowledged → quiet |
| Train ticket | Claim costs → Expenses | Board train → Trips |
| Scanner driver | Reproduce experiment → Lab | Reinstall → Software |

The harness reuses GPU review, mail and filing preview prompts, grammars
and parsers. The charter and evidence share a single user message because
some templates drop the system turn. There is no history, tool access,
delivery, file move or Ghost state. The filing cases are synthetic previews.
This does not run the separate filing benchmark.

Score only the parsed action. A valid abstention can miss the target.
Invalid or truncated nonempty answers miss. Empty replies are void and
excluded from Scored and their pairs from ScoredPairs. A partial run is
never a full score. Review the prose separately before trusting any result.
Greedy repeats check stability and timing on the same ten cases. They
supply no additional independent evidence of generalization.

## Reproduce one model

Use one file from the pinned Hugging Face revisions below. Verify its SHA-256
and keep the weights and engine outside the checkout.

| File | Bytes | SHA-256 |
| --- | ---: | --- |
| [Stentor-12M-Instruct.Q8_0.gguf](https://huggingface.co/mradermacher/Stentor-12M-Instruct-GGUF/blob/0eed396cd747d4c558b89bbcab4ba807de08b38c/Stentor-12M-Instruct.Q8_0.gguf) | 13566624 | `46128a7e2052f31f8e64ca384475e305ffe776b67a1f6c7718dc2d9c02f99e39` |
| [Vertex-0.6-15M-Instruct-Q8_0.gguf](https://huggingface.co/VertexResearch/Vertex-0.6-15M-Instruct-GGUF/blob/aeddde3478cb0d31d58212b3785b61eadf3195d1/Vertex-0.6-15M-Instruct-Q8_0.gguf) | 16622720 | `5508eb32c3000d5c6564bdcd39ed7173d0caf46ad60b50cb77159cb7fac88c63` |
| [Nejtron-25M-Instruct-Q4_K_M.gguf](https://huggingface.co/Jadro-ML/Nejtron-25M-Instruct-GGUF/blob/f72d1b485524d40b9aaaff89c7e348e70386f5e4/Nejtron-25M-Instruct-Q4_K_M.gguf) | 15705632 | `550d97aeff0404f173d289f97dc8bb6b53a137da96c4b701a377bdb722a386de` |
| [Nejtron-50M-Instruct-Q4_K_M.gguf](https://huggingface.co/Jadro-ML/Nejtron-50M-Instruct-GGUF/blob/234efeed10111a9408a77935e647750e19169609/Nejtron-50M-Instruct-Q4_K_M.gguf) | 32159456 | `36e1d3348620b024db06c9d33df9546e77229184d3364d844752d3a46e8447c9` |
| [Nejtron-100M-Instruct-Q4_K_M.gguf](https://huggingface.co/Jadro-ML/Nejtron-100M-Instruct-GGUF/blob/343f290ff141c37044d52264749329be8752c707/Nejtron-100M-Instruct-Q4_K_M.gguf) | 64534240 | `838e447e58fde20389e96dd5bc17de38b6dad405a7271ef35626dfb6399ed027` |
| [SmolLM2-135M-Instruct-Q4_K_M.gguf](https://huggingface.co/bartowski/SmolLM2-135M-Instruct-GGUF/blob/09816acd5d99df7be770d85ea30822623dab342c/SmolLM2-135M-Instruct-Q4_K_M.gguf) | 105454432 | `2e8040ceae7815abe0dcb3540b9995eaa1fa0d2ca9e797d0a635ae4433c68c2d` |
| [SmolLM2-360M-Instruct-Q4_K_M.gguf](https://huggingface.co/bartowski/SmolLM2-360M-Instruct-GGUF/blob/7be6f65f1db715fe5dc5a4634c0d459b4eed42ec/SmolLM2-360M-Instruct-Q4_K_M.gguf) | 270590880 | `2fa3f013dcdd7b99f9b237717fa0b12d75bbb89984cc1274be1471a465bac9c2` |
| [granite-4.0-350m-Q4_K_M.gguf](https://huggingface.co/ibm-granite/granite-4.0-350m-GGUF/blob/e9eb7109c8415b16669bb0a2207c151babc4d18a/granite-4.0-350m-Q4_K_M.gguf) | 236985760 | `771c588a49607f274a2bba3185733607ebe6f74b996ab90e2d6bee0d98bcec52` |
| [granite-4.0-h-350m-Q4_K_M.gguf](https://huggingface.co/ibm-granite/granite-4.0-h-350m-GGUF/blob/ddc201ef6faff3b04a26f28055fe61cba9a8f9e7/granite-4.0-h-350m-Q4_K_M.gguf) | 222662560 | `0a8d6a7373602fadfba274a640ba784b86cc6847f1c67f1b0a90fa2ec266b7fb` |

In Git Bash, with the CPU build on PATH and the weights directory current,
start a dedicated server. Leave the resident Ghost server alone.

```bash
llama-server.exe -m Stentor-12M-Instruct.Q8_0.gguf --host 127.0.0.1 --port 18931 \
  -ngl 0 -t 4 -tb 4 -c 512 -np 1 --no-webui --jinja
```

In a second Git Bash from the repository root, use the same basename.

```bash
cd src
go run ./cmd/beebench -model Stentor-12M-Instruct.Q8_0.gguf -repeat 3 > "$TEMP/bee-stentor.json"
```

Stop the dedicated server with Ctrl+C after the run. The client checks the
loaded basename each round, uses a 96-token cap, seed 17, temperature zero,
no prompt cache and no retries. Order alternates forward, reverse, forward.
Decode speed is the sum of predicted tokens after the first token per
reply divided by total predicted seconds, matching this build's timing
convention. During round one, stop below 10 tokens/s once at least eight
decode tokens have accumulated. Wall time includes prompt processing.
Neither measure includes model switching. Review at most three models per
batch before choosing another. Keep the same weights and prompts when
comparing machines and regrade all saved runs if the rubric changes.
