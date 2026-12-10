# S25 — warm start, and what the cache saved

PI1. 2026-12-10, after S24.

## Why

> "When we see opportunities to cache, I'm pretty sure we should do it."

The RAM prompt cache dies with the server. After every restart (every
logon, since the server starts at logon; the operator kept it that way) the
first reflection read its whole charter and week fresh. And S22's counts
were only readable one waking at a time.

## What was built

- **Warm start.** `model.SlotTokens`, `SaveSlot`, `RestoreSlot` (llama-server's
  `/slots` API; `start-model.sh` has had `--slot-save-path` since S20). After
  an accepted reflection the ghost asks the server to save slot 0; at the
  start of a run, before any model call, if the slot is empty (the server
  has just started) it asks for it back. Perception calls that follow push
  it to the RAM cache, where the reflection still finds it. The ghost asks;
  it never starts or stops the server.
- **One file per model and state folder** (`ghost-<hash>.bin`): a KV cache
  belongs to the weights that computed it, and production and canary share
  the server. Nothing is restored for an unverified model. Every failure is
  logged and costs only the cold read.
- **What the cache saved**, on the wakings page: per kind of waking over 7
  days, attempts, tokens from cache and read fresh, the share, and the time
  saved, priced at that kind's own measured reading speed. The server's
  `timings.prompt_ms` is now stored per attempt (`utterance.prompt_ms`) to
  measure it. The page's old unmeasured claim ("caching saves about 10 s a
  run") is gone.
- **Model timeout 180 -> 300 s.** Granite generates ~3 tok/s with a long
  prompt here; a reply running to 768 tokens takes ~256 s, and the
  reflection's retry timed out on the canary.
- Tests: `TestWarmStart` (restore only into an empty slot, save only after
  an accepted reflection, nothing for an unverified model, separate files
  per state and model; the warm-slot guard mutated fails it),
  `TestCacheStatsByKind`, `TestCacheRowsPriceTheCacheAtTheMeasuredRate`,
  `TestCacheCountsAreRead`, and a wakings-page spec.

## Measured

A real restart, on a CPU server (port 18801, `--device none`, so the GPU
and production were untouched): a 1,395-token reflection-sized prompt read
cold in **32.1 s**; saved (60 MB, 55 ms); server killed and restarted;
restored (54 ms); asked again: 1,394 tokens from cache, **0.6 s**.

## Found: Granite repeats itself

Two canary reflections in a row were refused as echoes: Granite wrote its
previous entry again ("Lab drift entries (6 recent changes) noted but not
investigated. No immediate action required, but prioritize winget
upgrades..."). The echo check is doing its job: the day falls back to Go's
record rather than a stale diary. But it means Granite, on this prompt,
writes roughly the same entry each time, which is the operator's point
from another project:

> "It needs a variety of prompts in a combinatorial explosion of forms or
> else you get roughly the same thing day after day. [...] A single prompt
> gets roughly, one response."

That is the brief for the next voice sprint (backlog). Until then
production will see Go records on the days Granite repeats itself.
