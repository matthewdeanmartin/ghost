# S9 — The site shows the ghost's own life

The admin site currently shows **machine state**. It does not show the ghost:
what it was told, what it said, what it remembers, what it wrote.

## The distinction that drives this sprint

> "It looks like runs is the times the workflow is triggered, but not all of
> those are times when the bot was awake"

Exactly right, and more so since the calm-day gate landed: a calm run reads 19
sensors, consults the model **zero** times, and sends no letter. `run` is a
**wake-up of the scheduler**; it is not a wake-up of the bot.

So a **waking** is a new concept: a run in which at least one model call
happened. Those are the only moments there is a conversation to show.

### What is missing from the schema

`finding` stores the model's **answer** (`body`, `because`, `response`,
`stance`, token counts). **The prompt is not stored at all.** Neither are the
rejected attempts. So today a conversation log cannot be built — half the
conversation was never written down.

Two new tables:

```
waking     id, run_id, sensor, started_at, ended_at, prompt, grammar, attempts
utterance  id, waking_id, attempt, raw_text, accepted, reject_reason,
           prompt_tok, out_tok, gen_tok_s
```

**Rejected attempts matter most.** "The bot said X, the echo validator refused
it, it tried again and said Y" is the single most informative record of how
this thing behaves, and it is currently discarded. Retries already dominate the
latency budget (one retry ≈ 10 s, wiping 95% of the `cache_prompt` win), so
this log is also the performance record.

## Pages

Bare bones and readable. **Not a mail client** — no threading, no search, no
compose, no unread counts.

| Page | Shows |
|---|---|
| `/wakings` | every moment the bot was actually awake, newest first: which sensor, what it was asked, what it said, how many attempts |
| `/waking/{id}` | the full exchange — prompt, each attempt, each rejection and why, the accepted answer |
| `/buddha` | `BUDDHA_NATURE.md` rendered. The live one is private; the repo has only the template |
| `/diary` | `days.md`, newest entry first |
| `/memory` | what the ghost remembers, and when it learned it |
| `/mail` | the Maildir: subject, date, body. Inbox and outbox in one flat list |

## Constraints that carry over

- 127.0.0.1 only; no JavaScript; CSP `default-src 'none'`; the only write
  surface stays the three existing POST endpoints.
- `BUDDHA_NATURE.md` and `days.md` are **private** (`lenovo_ghosts`), so the
  site reads them from the state dir, never from this repo, and the paths are
  config values rather than literals.
- Prompts contain scrubbed sensor payloads, which now include **browsing
  history**. The database is local and outside the repo; the pages must stay
  loopback-only, and `TestHistoryNeverReachesACommit` must keep passing.

## Done when

- A calm run appears in `/runs` with **no** waking, and a judging run appears in
  both — making the distinction visible rather than explained.
- A rejected attempt is readable on `/waking/{id}`, with the validator's reason.
- The four document pages render, and nothing private is in the public repo.


## Status

**Done:**
- `waking` + `utterance` tables, append-only with triggers. The prompt is
  stored **as sent** (1.8-2.3 KB measured), not the payload it was built from.
- `model.CompleteObserved` reports every attempt, accepted or refused, before
  returning -- so a transcript survives a call that ultimately fails, which is
  exactly the waking someone will want to read.
- `/wakings` and `/waking/{id}`. Live: **19 wakings against 42 runs.** The gap
  is the calm-day gate, visible instead of explained.
- `internal/diary` -- `O_APPEND`, one write, `fsync`, never trimmed. Written as
  the day happens. A calm day writes nothing.
- `/diary`, `/memory`, `/mail`, `/buddha`. Mail is read-only on purpose:
  Thunderbird reads the same spool and two writers is how a Maildir corrupts.
- `/memory` is drawn from the existing append-only tables (labels, decisions,
  suggestions) rather than a new store, so "what does it remember" is answered
  by what actually constrains it.

**A classifier bug, caught by its own test:** refusal kinds were matched on
message text, looking for "repeat" while the validator says "repetition". Every
repetition refusal would have been filed as "other" with the statistics looking
fine and being worthless. The validators now declare their own kind through a
`Classified` interface, and a test fails on "other".

**Found, not fixed, and deliberately so:** `buddha_nature.md` is never read by
the judging prompt. The page says so. Wiring it in fits the context budget but
runs against the finding that drove the echo and repetition fixes -- every token
in a prompt is a candidate for the output. See `TODO.md`; it is the operator's
call, and the safe way to settle it is a fixture replay comparing refusal rates
with and without.

**Honest limit:** the retry path is proven by deterministic tests against a
canned server, not by live observation. Nineteen consecutive judgements were
accepted first try, which is a good result for the one-sentence grammar and
also means the live retry path has not run since that fix.
