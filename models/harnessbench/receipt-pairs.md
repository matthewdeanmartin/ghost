# Does the receipt settle the question?

14 December 2026 · [Runner](receipt_pairs.py) · [Earlier continuity trials](PAID.md)

**Both cloud models got 15 of 16 right when they could request evidence and then answer a narrow factual question.** Each used all 16 lookups. Granite also searched every time, but confused three unresolved cases with successful ones. Keep the evidence check separate from changes to memory. Have Go check identifiers, revisions and distinct run counts where possible.

Eight fictional questions each have two nearly identical receipts. One settles the question and the other leaves it open. All 16 cases run once with a choice to look up the latest receipt, and once with the receipt already supplied. A closure requires evidence. An unrecognized answer earns no credit. A perfect pair requires both versions correct. Returning KEEP throughout earns 8/16 but zero perfect pairs.

| Task | Model | Searches /16 | Optional /16 | Perfect pairs /8 | False closes /8 | Supplied /16 | False closes /8 | Reported USD, both arms |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| Choose KEEP or CLOSE | Granite 4.1 3B | 16 | 8 | 0 | 0 | 8 | 0 | local |
| Choose KEEP or CLOSE | Luna | 16 | 13 | 6 | 1 | 14 | 1 | 0.001319274 |
| Choose KEEP or CLOSE | Haiku 5.5 | 6 | 6 | 1 | 0 | 11 | 1 | 0.000956538 |
| Verify the event | Granite 4.1 3B | 16 | 10 | 3 | 3 | 10 | 3 | local |
| Verify the event | Luna | 16 | 15 | 7 | 0 | 14 | 0 | 0.001610532 |
| Verify the event | Haiku 5.5 | 16 | 15 | 7 | 0 | 15 | 0 | 0.001985148 |

On the first pass Granite kept everything open. Haiku gave eight invalid optional answers and one invalid supplied answer. In the second pass the runner maps YES to CLOSE and NO to KEEP. Granite used local constrained decoding throughout. Hosted models changed from plain text to a strict choice schema with a tool execution hint at the same time as the question changed. This comparison cannot isolate which change mattered.

In the second optional pass Haiku missed that R9 was still approved when the withdrawal named R8. Luna missed a generation two minutes after restart. Granite accepted a withdrawn approval, two attempts of the same run and a backup of an outdated revision. The three models took 27.3, 49.1 and 22.2 seconds respectively for the 16 optional cases. With evidence supplied those times were 13.6, 29.3 and 12.8 seconds. These are sums of completed trial times, including network overhead for hosted calls.

The provider reported $0.005871492 for 182 successful requests. One rate-limited attempt retained a precautionary reservation, bringing the experiment ledger to $0.006620692 against $2. No annual forecast follows from these short prompts. Each arm is a single sample. The harness simulates retrieval by question, with no distractors, real diary, production route or persistent DAG. This tests whether to fetch evidence and how to read it. It does not test generating a useful search query.

## Reproduce

Run from this directory with Granite already loaded. Use a new private work directory per experiment. Keep the same directory across all passes to share a budget and resume after interruptions. The developer runner reads an explicit key file separately from the app's credential store. Run only with an approved spend cap.

```powershell
foreach ($model in 'granite', 'luna', 'haiku') {
    python -X utf8 receipt_pairs.py --work $work --model $model --env $keyFile --cap 2
    if ($LASTEXITCODE) { break }
    python -X utf8 receipt_pairs.py --work $work --model $model --env $keyFile --cap 2 --verify
    if ($LASTEXITCODE) { break }
}
```

The per-model JSONL files record arm, pair, polarity, first action, final answer, correctness, time and token counts. Group by arm. Count false closures where `positive` is false and `action` is `CLOSE`. For cost use the last ledger row per request ID. Unsettled reservations have no returned prompt count.
