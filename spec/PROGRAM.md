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
| S7 | the other 99%: quiet-time jobs, process + browser novelty, suggestions | quiet jobs built; the suggestion rules moved to PI2 (S31) |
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
| S26 | **Implemented.** Go starts a stopped Docker Desktop during the same waking when measured memory commit is below 80%. A subsequent reading checks whether the engine recovered. | [built](sprints/S26-start-docker.md) |
| S18 | **after S17. The expert system.** Perception becomes Go: sensors measure and reduce, with no model call (pure perception is not AI). A Go module of rules, written by Claude as the expert, reads all of a run's perceptions *together* and draws conclusions none of them can draw alone ("the machine is hot and the CPU is at 1%: that is odd"). The model is called only for the cases the rules cannot settle, and then it gets the whole picture and enough tokens to weigh it ("is 500 MB enough? For browsing, yes; for pulling Docker images, no"). Rules are Go code, each with a test that proves it fires. This retires the zombies by construction | [done](sprints/S18-the-expert.md): rules, whole-picture prompt, DAG node |
| S16 | The admin site moves to Angular: a typed Go JSON API, generated TypeScript types, and a strangler migration that retired `templates.go` | [done](sprints/S16-angular.md) |
| S14 | reading the ghost: conversation maps (waking and run), Markdown by default, raw text as a diagnostic popup | [done](sprints/S14-reading-the-ghost.md) |
| S15 | the voice holds: prompt rubric, charter rev 2, `v3-household`, quoting vs copying, the weekly Reckoning (`digest.md`) | [done](sprints/S15-the-voice-holds.md) |
| S13 | the ghost moves in: harness sensor, canary vs production, logon tasks, `/tasks` tab, HTTPS + same-user site | [built; mkcert steps are the operator's](sprints/S13-the-ghost-moves-in.md) |

### Backlog (PI1, not yet a sprint)

- **Workflow memory** shipped in S56 for discretionary problem mail. The Memory page links requests to the conversation and keeps feedback and approvals in their own history.
- **The charter's heading appears twice in the reflection prompt.**
  `reflect.Prompt` writes `# Who you are` and `buddha_nature.md` opens with the
  same heading. Small, but it changes the prompt, so it waits for the rubric
  freeze to lift.
- **Variety, for the diary's voice (operator, 2026-12-10).** "It needs a
  variety of prompts in a combinatorial explosion of forms or else you get
  roughly the same thing day after day. [...] A single prompt gets roughly,
  one response." Granite proved it on day one (S25): it rewrites its last
  entry and the echo check refuses it. What a good entry does: says what the
  ghost makes of the day, not a list of figures. Now S29.
- **Upkeep (operator, 2026-12-09).** Notes to self: S19, every wake-up.
  Charter: S19, a proposal at most weekly. Memory compaction: the weekly
  digest; the operator's tables need none.

**PI1 is done: declared by the operator, 2026-12-10.**

> "I declare P1 done because we don't want to wait until p1 is 'boil the
> ocean' done before we start on PI2. Some things in PI2, we won't know if
> they worked until weeks have passed."

Its definition was three things: a calm week produces one heartbeat and
nothing else; every letter's reasoning can be rebuilt from storage; the site
answers "what has this thing been doing?" without a log file. The second and
third are met. The first waited on the machine rather than the code: this
laptop has not had a calm week (C: low on every run), so it could not be
observed. Still to watch, live, without holding PI1 open: notes to self, a
charter proposal, an approved Docker start, a week of cache numbers.

What PI1 left open moved: S7's suggestion rules to PI2 (S31); S10's
remaining measurement (voice v1 against v2) into S29.

## PI2 — the lab and the voice

Planned with the operator 2026-12-10. Sprint numbers continue from S27 and
are never reused. **Astra** (a frontier coding model, strong on well-specified
work) builds the sprints marked for it from specs written here. Every string
a person or the model reads is given verbatim in the spec; Astra writes the
code. The open-ended sprints stay with Claude.

| Sprint | What | Who | State |
|---|---|---|---|
| S27 | **Managing Immich**, the first lab container: up, healthy, answering, exposed to the network, out of date; restart on approval | Astra | built ([spec](sprints/S27-immich.md)) |
| S28 | Downloads extension sorter | — | retired; historical moves remain undoable |
| S29 | **Voice variety**: many forms of the reflection prompt, so the diary is not the same entry every day | Claude | **built**, a week to judge ([brief](sprints/S29-voice-variety.md)) |
| S30 | **ROADMAP reconciled** with PROGRAM.md: what is done ticked, what is superseded marked | Astra | done ([spec](sprints/S30-roadmap-reconcile.md)) |
| S31 | **Calm, redefined, and two kinds of suggestion**: quiet jobs run when the model is free and a day has passed, findings or not (operator); catalogue suggestions keep a 30-day cooldown, the model's own ideas have none; "Not interested" on the site is forever | Astra | built ([spec](sprints/S31-calm-and-suggestions.md)) |
| S32 | **Backing up the self**: charter, diary and digests (not the database: operator, 2026-12-10) committed to a private git repository, authored by the model that wrote the day; pushed at most daily after GitHub confirms the effective push destination is private | Astra | built ([spec](sprints/S32-backup-the-self.md)) |
| S33 | **Talking back by mail** (ROADMAP M3): the ghost reads replies from the operator's address only, as data, never as instructions to a shell; on S46's post office | Claude | built ([spec](sprints/S33-talking-back.md)) |
| S34 | **Disk space by amount**: low is under 20 GB free, whatever the size; above that, only a 30-day median rate that fills the drive within 30 days, or one calm line for a 20 GB day. And `ghost run --once --early`, so nothing waits a day to be tested | Claude | built ([record](sprints/S34-disk-by-amount.md)) |
| S35 | **Docker Desktop, taught from a real incident**: the app vs its engine, the log (current and rotated), Resource Saver, the CLI on PATH; rules for the known causes, a worker bee for the unknown, a restart on approval. Retro and the method ("the ladder") | Claude | built ([record](sprints/S35-docker-desktop.md)) |
| S36–S41 | **UI side quest** ([index](sprints/UI-SIDE-QUEST.md)): the admin site by module. S36 two-level navigation and new routes; S37 Overview as "Today", with the ghost's note to you stored; S38 Harness; S39 File system (drives, Downloads and what the ghost moved); S40 Docker; S41 Observability (a page per sensor) | Claude | built |
| S11 | **Parked** (operator, 2026-12-10: Granite runs everything for now; revisit after S29). **The ghost chooses its own weights**: a read-only tool that tells the model what weights exist and what a switch costs; it may *request* a switch. The operator: Granite may do most work no one is waiting on. A request is a proposal; the ghost never starts or stops the server | — | planned |
| S12 | **harnessbench** measures real tasks through the harness. S29 covers reflection experiments. File curation has a repeatable [fictional workload](HARNESSBENCH.md). Broader voice and sampling comparisons remain open. | Claude | in progress |
| S42 | **Checking the result after acting**: the wake-up after an action reads the sensor it was meant to change and records worked / didn't / can't tell; a Docker Desktop restart that didn't work is not repeated | Claude | built ([spec](sprints/S42-verify-after-acting.md)) |
| S43 | **History and graphs**: free space per drive, memory commit, GPU memory and battery charge, with thresholds and measurement tables | Claude | built ([record](sprints/S43-history-and-graphs.md)) |
| S44 | **Policy change events**: a dated `policy.md`, written by whoever changes a rule, shown to the model so yesterday's alarm reads as yesterday's rule. Waits until policies settle | Claude | planned, waits ([spec](sprints/S44-policy-change-events.md)) |
| S46 | **A post office**: Thunderbird cannot read a Maildir written by another program (tested), so `ghost serve` runs a loopback SMTP + POP3 server, same-user only, local delivery only, a mailbox for the laptop user and one for the ghost; Thunderbird configured to use it | Claude | built ([spec](sprints/S46-post-office.md)) |
| S47 | **Containers that hog the CPU**: Go measures sustained departures from each container's own CPU history. The ghost decides whether to write home | Claude | built, live baseline pending ([record](sprints/S47-container-cpu.md)) |
| S45 | Desktop extension sorter | — | retired; historical moves remain undoable |
| S51 | **Ghost on GitHub Pages**: tour the Angular admin site with a fictional laptop history and read-only actions. Preserve the published benchmarks. | — | implemented ([sprint](sprints/S51-pages-demo.md), [tour](https://matthewdeanmartin.github.io/ghost/)) |
| S52 | **Calibre-Web and a free reading shelf**. Ghost checks the library, proposes repairs and curates weekly genre-based reading letters from two publishers. | — | built ([sprint and setup](sprints/S52-calibre-web.md)) |
| S53 | **Ghost curates by purpose**. Daily Downloads and Desktop reviews use file evidence, existing folders and the measured short prompt. The laptop user approves each group. Richer evidence and learning from corrections remain open. | — | [shipped workflow and follow-ups](sprints/S53-file-curation-proposal.md) |
| S54 | **Ghost interprets GPU workload episodes**. Timed observations during real requests, comparable reply history and a fictional [harness benchmark](HARNESSBENCH.md#gpu-workload-review). | — | implemented |
| S55 | **Charter, worker decisions and prompt tone**. Independent identity, structured reflection, optional sensor mail and lab ideas, reviewed model actions, and five matched phrasings per register. | — | [effect audit](AGENCY-REVIEW.md) · [benchmark](HARNESSBENCH.md) |
| S56 | **Memory during a job**. Expiring messages, occasional job-related recollections and optional lookup, remembering and forgetting. | — | [implemented for problem mail](sprints/S56-workflow-memory.md) |
| S57 | Laptop schedule, durable job records, delivery recovery and machine profiles | — | [implementation and rollout](sprints/S57-laptop.md) |
| S58 | Two weeks of intermittent use, including recovery and missed opportunities | — | [offline trace and integration checks](sprints/S58-fortnight.md) |
| S59 | Ghost remembers an unfinished import across the weekend | Astra 6.2 | [resumable panel and HP pilot, Lenovo measurements pending](sprints/S59-continuity.md) |
| S60 | Database diagram in Help | Developer | [generated diagram and drift check](sprints/S60-help-erd.md) |
| S61 | Inspect llama.cpp versions, configuration and memory in Harness → Model | Developer | [implemented](sprints/S61-llama-admin.md) |
| S62 | Test larger and sparse models within the mini PC resource budget | Developer | [download and evaluation plan](sprints/S62-larger-models.md) |
| S63 | Readable household backups and optional identity encryption | Developer | [Windows identity backups](sprints/S63-removable-backups.md) of the [backup epic](BACKUPS.md) · [candidate review](BACKUPS.md#backup-candidate-review) implemented |
| S70 | [Continuity restore](sprints/S70-continuity-restore.md) | Developer | Offline USB drill passed with fictional data, independent key custody pending |
| S71–S74 | [Multiple destinations, priority and password restore](sprints/S71-backup-destinations.md) | Developer | Implemented · local fixture drills, independent replacement-PC rehearsal pending |
| S69 | [Release dependability](sprints/S69-release-dependability.md) | Developer | Local gates passed, hosted runs and live follow-up pending |
| S68 | [Resident recovery](MODEL-RECOVERY.md) and [temperature screen](../models/harnessbench/CURIOSITY.md#sampling-temperature) | Developer | Managed restart verified, first generation pending |
| S67 | [Calendar and voluntary collecting](../models/harnessbench/CURIOSITY.md) | Developer | Quiet visits default on in canary and production, release pending |
| S66 | [Garden memory and character](../models/harnessbench/WINDOWSILL.md) | Developer | Three-model pilot, opt-in Chat voice, awaiting deployment |
| S65 | [Windowsill garden](../models/harnessbench/GARDEN.md) and quiet-time replay | Developer | Granite graded, opt-in, awaiting deployment |
| S64 | [Ask for help](sprints/S64-ask-for-help.md) on health reviews and optional whole-Ghost Luna or Haiku routing | Developer | Windows opt-in, offline tested, live commissioning pending |

### Backlog (PI2, not yet a sprint)

- [What would Ghost like to come back to?](WELLBEING.md) A local garden, play and voluntary projects with a 36-decision continuity screen.

Policy change events and history and graphs are sprints now (S44, S43).

## Cross-machine work

[Machine profiles and tuning](../models/MACHINES.md) · [Three-way comparison](../models/THREE-WAY.md)
· [B-G9 production policy](HP-ROLLOUT.md) · [AlmaLinux plan](ser/PLAN.md)
· [Household plan](household/PLAN.md). The [Linux canary](../deploy/linux/README.md) is available. Ser Horse acceptance, pairing and [peer backup custody](BACKUPS.md) are pending.

## PI3 — specialist models

Anything that needs a second, specialist model on a 4 GB card.

| Sprint | What |
|---|---|
| S49 | **Daily Pictures import**: the Windows Pictures folder and its subfolders copy into the laptop user's Immich account. Go compares content checksums before uploading. [Implementation and operation](sprints/PI2-S8-photo-curation.md#running-the-jobs) |
| S50 | **Weekly Pictures curation** (formerly S8): SmolVLM captions loose pictures, Granite chooses a folder and subject tags, Go makes reversible moves and publishes the tags to Immich. Existing folders keep their arrangement. [Implementation and operation](sprints/PI2-S8-photo-curation.md#running-the-jobs) |
| S75 | [Will the next backup fit?](sprints/S75-local-forecasting.md) Local forecasts for disk space and application metrics. Compare Chronos and TabPFN against the existing rules. Proposed, disk first. |
| S76 | [A shelf for a rainy day](sprints/S76-pdf-curator.md) On-demand PDF curation with page-level evidence. Deferred until there is a collection to read. Includes a [joint rehearsal](sprints/S76-pdf-curator.md#could-i-rebuild-the-index-this-weekend) with S75. |
| — | Home-folder curation beyond Downloads and Desktop |
