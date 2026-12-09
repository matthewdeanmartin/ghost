# Program increments

Declared by the operator: **we are in PI1.**

The point of the boundary is that PI1 has a definition of done that does not
move every time something interesting turns up. Ideas that are good but not
load-bearing go to PI2 rather than into the current sprint.

## PI1 — a watchdog that is trustworthy and quiet

A ghost that reads this machine, says something useful when something is
wrong, says nothing when nothing is, and whose every claim can be checked
afterwards.

| Sprint | What | State |
|---|---|---|
| S1–S3 | sensors, store, Maildir, grammar-constrained judging | done |
| S4 | fixtures: record, scrub, replay; runbook; calculator | done |
| S5 | admin site, approvals, `rationale_hash`, inferred labels | done |
| S6 | signal quality: unbalanced-class metrics, priors, calm-day gate | done |
| S7 | the other 99%: quiet-time jobs, process + browser novelty, suggestions | in progress |
| S9 | the site shows the ghost's own life: wakings, prompts, diary, mail | done; weekly digest open |
| S10 | who said that: bylines, provenance, shell strip, voices, no JSON to the human | [mostly done](sprints/S10-who-said-that.md) |
| S17 | **after S16.** The disk sensor believes C: is full. On 2026-12-09 it reported "0.2 GB free out of 463.0 GB" (critical, twice) and `free_pct` 0, while C: had about 65 GB free. The ghost wrote two critical letters about a disk that was fine. Find out whether it reads the wrong volume, the wrong field or the wrong units; fix it, and add a fixture from a real reading. Then check what else trusted it (the Reckoning, the letters). | planned |
| S16 | **in progress.** The admin site moves to Angular: a typed Go JSON API, generated TypeScript types, and a strangler migration that retires `templates.go` | [planned](sprints/S16-angular.md) |
| S14 | reading the ghost: conversation maps (waking and run), Markdown by default, raw text as a diagnostic popup | [done](sprints/S14-reading-the-ghost.md) |
| S15 | the voice holds: prompt rubric, charter rev 2, `v3-household`, quoting vs copying, the weekly Reckoning (`digest.md`) | [done](sprints/S15-the-voice-holds.md) |
| S13 | the ghost moves in: harness sensor, canary vs production, logon tasks, `/tasks` tab, HTTPS + same-user site | [built; mkcert steps are the operator's](sprints/S13-the-ghost-moves-in.md) |

### Backlog (PI1, not yet a sprint)

- **Why is memory unused?** The memory page (labels, decisions, suggestions)
  is empty in production. Find out whether nothing writes to those tables,
  nothing reads them back, or nobody has labelled or decided anything yet.
  Operator, 2026-12-09: not a side quest today.
- **The charter's heading appears twice in the reflection prompt.**
  `reflect.Prompt` writes `# Who you are` and `buddha_nature.md` opens with the
  same heading. Small, but it changes the prompt, so it waits for the rubric
  freeze to lift.

PI1 is done when a calm week produces one heartbeat and nothing else, every
letter's reasoning is reconstructable from storage alone, and the admin site
can answer "what has this thing been doing?" without reading a log file.

## PI2 — curation

Deferred deliberately. Useful, not load-bearing, and it would have pulled a
second model into a 4 GB card to serve a job that runs weekly.

| Sprint | What |
|---|---|
| S8 | photo curation: weekly batched captioning behind a model switch, album proposals |
| S11 | **the ghost chooses its own weights**: a read-only tool that tells the model what weights exist, what each is good and bad at (from `models/FINDINGS.md`), and what a switch costs; the ghost may *request* a switch inside the weekly window. The operator expects Granite may end up doing most non-time-sensitive work. The ghost still never starts or stops the server -- a request is a proposal, not an action |
| S12 | **harnessbench**, after S8: the ghost's real tasks run through the real harness while temperature, voice (`internal/voice`), workflow and weights are varied. Distinct from ghostbench, which asked whether a model can read a document; this asks whether the *harness* gets good work out of a model. Entry condition: the harness has stopped changing weekly |
| — | home-folder curation beyond Downloads and Desktop |
| — | whatever S7's suggestion engine turns out to actually want |

**S8's entry condition is unchanged and still belongs to the operator:** spot-
check 20 real photos against a small VLM first. If the captions are generic
there is no clustering signal and the sprint should not start. Check EXIF
date/GPS grouping too -- it costs no inference and may be most of the value.
