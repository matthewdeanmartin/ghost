# S22 — what the cache saved

PI1. 2026-12-09, after S21. Done while the operator was out; chosen to be
uncontroversial.

## Why

> "When we see opportunities to cache, I'm pretty sure we should do it.
> Granite, when no one is waiting on it, still might be a top model."

S20 showed the cache works in the bench. Nothing showed whether it works
in the ghost: no call recorded what the server reused. A cache you cannot
see is a cache you cannot tune, and Granite's slower prefill makes the
difference larger for it than for MiniCPM.

## What was built

- **Every attempt records the cache.** The model client reads llama-server's
  `timings.cache_n` / `timings.prompt_n` into `Usage.CachedTokens` /
  `FreshTokens`; `utterance` gains `cache_tok` and `fresh_tok`
  (migration); the API's `Utterance` carries `cacheTok` / `freshTok`; the
  waking page shows "N from cache, M read fresh" on each attempt, and
  nothing when the server did not say.
- **The host-RAM prompt cache is capped at 1 GiB** (`--cache-ram 1024` in
  `start-model.sh`). Its default is 8 GiB, on a laptop that has already
  run out of commit once.
- Tests: `TestCacheCountsAreRead` (model), `TestUtteranceKeepsCacheCounts`
  (store), and a waking-page test that the line appears only when counted.

## Measured

On a bench server (port 18801) with the production flags: one slot, a
1,705-token prompt A, then an unrelated prompt B, then A again. A came back
with **1,704 of 1,705 tokens from cache**. So with one slot, the
reflection's charter survives the perception calls that run between two
reflections, restored from the RAM cache rather than re-read. At Granite's
~45 tok/s prefill with a long prompt that is tens of seconds a waking.

## Not yet seen live

The model server is down. Once it is up, the waking pages will show the
counts. Expected: perception calls mostly fresh (each sensor's prompt
differs early), the reflection mostly cached after the first waking since
the server started. If the reflection reads fresh every time, the first
thing to check is whether anything early in its prompt changes per waking.
