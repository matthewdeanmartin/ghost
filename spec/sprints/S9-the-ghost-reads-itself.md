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
