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
| S17 | **done.** Where the space went: C: really did fill on 2026-12-09 (both critical letters were true), but the letter could not say what filled it. A budgeted Go scan of the low volume, off-limits system folders, pagefile and hiberfil measured but not relitigated, a Go-written letter section, and `ghost space` for the operator | [done](sprints/S17-where-the-space-went.md) |
| S19 | **done (live week pending).** Notes and upkeep: the reflection leaves notes to self and puts them away (Go retires stale ones); the weekly reckoning may propose one charter change for approval; why memory is unused | [built](sprints/S19-notes-and-upkeep.md) |
| S20 | **measured.** A life in its head: the bench gains a life prefix; every model does its job worse with one, so judgements stay thin; Granite 4.1 is the default at ctx 5120 | [findings](sprints/S20-a-life-in-its-head.md) |
| S21 | **built (live pending).** The hive: tropes in DESIGN.md, Bees among them; the reflection is told which findings were made by rule and which by perception calls | [built](sprints/S21-the-hive.md) |
| S22 | **built (live pending).** What the cache saved: every attempt records tokens from cache vs read fresh, shown on the waking page; host-RAM prompt cache capped at 1 GiB; a prefix measured to survive an unrelated call | [built](sprints/S22-what-the-cache-saved.md) |
| S23 | **done.** No stock answers: the quotable charter line removed (template and production), a test refuses another; a frame against invented days measured on Granite and not shipped, because it did not help | [done](sprints/S23-no-stock-answers.md) |
| S24 | **done (a live week pending).** A longer memory: recent days oldest first since Monday of last week, budget 3,500, the prefix extends across wakings; Granite's reflections, all refused on format, now accepted | [done](sprints/S24-a-longer-memory.md) |
| S25 | **done.** Warm start: the slot is saved after a reflection and restored after a server restart (32 s cold to 0.6 s, measured); the wakings page shows what the cache saved; timeout 300 s for Granite. Found: Granite repeats its diary | [done](sprints/S25-warm-start.md) |
| S26 | **built (an approved start not yet seen).** Docker stopped is a fact, not two sensor failures; a rule proposes starting Docker Desktop, one proposal at a time; approved, the next wake-up starts it unless memory commit is at 80% or more | [built](sprints/S26-start-docker.md) |
| S18 | **after S17. The expert system.** Perception becomes Go: sensors measure and reduce, with no model call (pure perception is not AI). A Go module of rules, written by Claude as the expert, reads all of a run's perceptions *together* and draws conclusions none of them can draw alone ("the machine is hot and the CPU is at 1%: that is odd"). The model is called only for the cases the rules cannot settle, and then it gets the whole picture and enough tokens to weigh it ("is 500 MB enough? For browsing, yes; for pulling Docker images, no"). Rules are Go code, each with a test that proves it fires. This retires the zombies by construction | [done](sprints/S18-the-expert.md): rules, whole-picture prompt, DAG node |
| S16 | The admin site moves to Angular: a typed Go JSON API, generated TypeScript types, and a strangler migration that retired `templates.go` | [done](sprints/S16-angular.md) |
| S14 | reading the ghost: conversation maps (waking and run), Markdown by default, raw text as a diagnostic popup | [done](sprints/S14-reading-the-ghost.md) |
| S15 | the voice holds: prompt rubric, charter rev 2, `v3-household`, quoting vs copying, the weekly Reckoning (`digest.md`) | [done](sprints/S15-the-voice-holds.md) |
| S13 | the ghost moves in: harness sensor, canary vs production, logon tasks, `/tasks` tab, HTTPS + same-user site | [built; mkcert steps are the operator's](sprints/S13-the-ghost-moves-in.md) |

### Backlog (PI1, not yet a sprint)

- **Why is memory unused?** Answered in S19: the page is the operator's
  labels and decisions, and there have been none yet. See the S19 spec.
- **The charter's heading appears twice in the reflection prompt.**
  `reflect.Prompt` writes `# Who you are` and `buddha_nature.md` opens with the
  same heading. Small, but it changes the prompt, so it waits for the rubric
  freeze to lift.
- **Variety, for the diary's voice (operator, 2026-12-10).** "It needs a
  variety of prompts in a combinatorial explosion of forms or else you get
  roughly the same thing day after day. [...] A single prompt gets roughly,
  one response." Granite proved it on day one (S25): it rewrites its last
  entry and the echo check refuses it. What a good entry does: says what the
  ghost makes of the day, not a list of figures. Next voice sprint.
- **Upkeep (operator, 2026-12-09).** Notes to self: S19, every wake-up.
  Charter: S19, a proposal at most weekly. Memory compaction: the weekly
  digest; the operator's tables need none.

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
