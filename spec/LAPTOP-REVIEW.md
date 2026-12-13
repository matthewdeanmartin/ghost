# Ghost on a laptop that goes to bed

Architecture proposal for discussion · 2026-12-13 · reviewed at `aeea2a3`

**Make the next ten minutes useful even if they are the only ten minutes Ghost gets today.** On opening the lid after a weekend, I want Ghost to check what matters now, remember what we were waiting for, and leave the machine free for me. If nothing needed doing while the lid was shut, there is no debt to repay.

I would keep one local Go process per waking, SQLite, Maildir, the single resident slot, the files that carry Ghost across models, and the approval and verification boundaries. The first changes belong in the Go harness. A new model cannot fix work that never reaches it.

## What happens today

### 1. A short day may never get its daily checks

**Reproduced.** [Run](../src/internal/ghost/run.go#L163) inserts the scheduled row, then [tierDue](../src/internal/ghost/run.go#L603) asks how many scheduled runs have already happened. [RunsToday](../src/internal/store/store.go#L357) counts started rows including this one. With a fresh temporary database and the real start, tier and end methods, I got the following results.

| Scheduled waking today | Count | Tier 1 | Tier 2 |
| --- | ---: | --- | --- |
| First | 1 | skip | skip |
| Second | 2 | run | skip |
| Third | 3 | skip | skip |

On a one-waking day only Tier 0 gets a turn. On an ordinary longer day the daily count still never reaches zero. That affects Windows Update, SMART, startup inventory and browser observations, among others. The [manual and fixture paths](../src/cmd/ghost/main.go#L294) force all tiers, so an excellent canary replay can miss this completely.

**First patch.** Test the actual scheduled path with a fake source and a real store. Compute prior completed scheduled runs once, excluding the current row. Run Tier 1 on the first and alternate wakings, Tier 2 on the first. Keep on-demand probes manual. Then move to per-job receipts so an interrupted scan retries only the missing work. Simply changing zero to one would spend the day's opportunity on a crash.

### 2. Several clocks disagree about whether anything is wrong

The [Windows task](../src/cmd/ghost/schedule.go#L39) permits catch-up, requires an interactive token and has WakeToRun off. It does not execute code while powered down. The application still reasons about hours when it could not observe anything. At the six-hour default, [Overview](../src/internal/web/api.go#L561) goes stale after 12 hours since the last run, while [Harness](../src/internal/sensor/harness.go#L159) warns after 18 hours since a previous finished scheduled run's start. A manual run can change one view without repairing the schedule. Low battery can legitimately [decline a run](../src/cmd/ghost/main.go#L267) before a run row exists.

The [photo tasks](../scripts/photos.ps1#L29) have their own catch-up policy. A missed Sunday afternoon could become a model switch during Monday's work. The script checks for a busy slot and verifies the device. An idle slot is weak evidence that the person is ready to lose it.

**Use three kinds of time.**

| Question | Clock | Example |
| --- | --- | --- |
| Is permission still valid? | Real elapsed time, even while off | Expire approvals and temporary messages as promised. |
| Have we done this today? | Local calendar date or week, per job | Coalesce missed scans into one fresh scan. Never invent observations for missing days. |
| Did we miss a real opportunity? | Evidence of an awake, eligible session | Warn about a broken schedule only with positive evidence. An unexplained gap stays unknown. |

Have the existing site record a small local availability signal while running, including session boundaries when available. Count only adjacent recent signals within an expected interval. A reboot, suspended process or stopped site leaves a gap. Preserve direct warnings for a missing task, a failed invocation or an abandoned run. Show raw last observation, eligibility and the reason for deferral together in Overview and Tasks. No activity tracking or browsing data is needed.

Keep the periodic Windows trigger. Add a short, delayed logon opportunity if the last observation is old. Coalesce it with catch-up under the existing lock. Use the same check on resume if the periodic trigger proves too slow. Let ordinary imports resume in small batches. Give the weekly vision switch an explicit permitted window and skip a missed window until the next permitted opportunity. Keep lifecycle control in the operator's script.

### 3. A run can look calm when it learned very little

[Run](../src/internal/ghost/run.go#L217) increments the reading count before checking success. The zero-reading guard therefore misses an all-failed set. With no other letter due, the [calm return](../src/internal/ghost/run.go#L495) can say OK even with failed sensors. A failed judgment alongside a successful finding can also disappear from the headline. [Reflection](../src/internal/ghost/reflection.go#L39) can fall back to a Go entry successfully, a useful behavior that deserves a visible byline and reason.

The [run deadline](../src/cmd/ghost/main.go#L335) is normally ten minutes. Model discovery and warm-up precede StartRun. Quiet work and folder reviews precede reflection and delivery. Books run in a defer before EndRun, which uses the same potentially expired context and ignores the error. The Reckoning runs after EndRun with the original deadline. The [conversation map](../src/internal/web/convmap.go#L142) reconstructs a graph after the fact. It cannot tell us what was eligible but never got a turn.

**Change order before introducing a framework.** Record the start, take cheap observations, check pending repairs, and persist required notices first. Give judgment and reflection a bounded share of the remaining time. Let optional work yield to interactive use and rotate among overdue jobs. Reserve time for delivery and use a short independent cleanup context for closing records, as [books already does](../src/internal/ghost/books.go#L158). On the next lock acquisition reconcile abandoned runs. Never blindly repeat a move or repair.

Report coverage separately from urgency. Zero usable readings means unknown health. A missing optional observation can mean partial coverage without a letter. A broken expected capability deserves one actionable notice with recovery, while an intentionally absent capability creates no incident.

### 4. Weekly mail and long-term memory can fail in opposite directions

[ReckoningDue](../src/internal/ghost/reckon.go#L27) checks the digest file's modification time. A model failure leaves the digest unchanged but sends a Go fallback. Every later scheduled run remains due. Conversely, saving the digest before a failed delivery can suppress the next attempt for a week. A late Reckoning looks back exactly seven days, so some diary entries can fall between successive windows. The oldest entries are also the first trimmed to fit.

[Posting](../src/internal/ghost/letter.go#L118) generates a new random message ID and delivers before inserting the database record. A unique ID on that row cannot deduplicate a new attempt after a crash. [Quiet jobs](../src/internal/ghost/quiet.go#L48) have the opposite problem. An error consumes the daily cooldown before the result is recorded.

**Separate attempts, effects and coverage.** Keep a unique weekly letter intent per realm and period, a stable delivery ID and a separate digest cursor through the last considered diary entry. Persist the intent before delivery. Reconcile an interrupted delivery against local mail records and mark ambiguous outcomes for review. A successful fallback satisfies that week's letter. Retry compaction independently with backoff. Record omitted ranges and leave them retrievable. On a long absence send one current summary, with dates for any uncovered history. Preserve the existing weekly promise and avoid an extra calm heartbeat when the weekly letter already fulfills it.

## A small execution model

Add a pure Go planner beside the current orchestrator. Give it a clock, trigger, realm, capabilities, latest receipts, pending obligations and time budget. It returns an ordered list with reasons and prerequisites. Initially evaluate it in tests and compare its plan with recorded outcomes. Keep the actual Go functions and their typed inputs. There is no need for a workflow language, daemon or distributed queue.

| Job | Needs | Completion means | If interrupted |
| --- | --- | --- | --- |
| Daily observation | Applicable sensor and power policy | Usable sample or explicit no-data result | Retry only failed or missing sources with backoff |
| Service verification | Previous action and fresh observation | Evidence linked to that action | Check again before considering another action |
| Problem review | Unsettled evidence and available model | Accepted quiet, note or proposal | Recheck that the issue still exists |
| Reflection | Current facts, charter, memory budget | Attributed entry with coverage | Retain the Go account and carry unresolved matters forward |
| Reading shelf | Fresh candidates and free slot | Accepted silence or recorded delivery | Reconcile delivery before choosing again |

Use the existing database. For each job and period record attempt, reason, start, finish, outcome, next eligible time and a reference to evidence or effect. Keep receipts local to each realm. A busy slot is deferred, an accepted silence is complete, and an unavailable model has expressed no opinion. Derive the UI from these same records. Migrate one job at a time, seeding from existing markers to avoid a burst on upgrade.

## What Ghost should remember and decide

The [glossary](../ui/src/app/pages/glossary.ts) separates a Bee's job from a Zombie's lack of personal history. Keep that distinction. The [S20 experiment](sprints/S20-a-life-in-its-head.md) found that a large life prefix hurt judgment and speed. It did not test whether one relevant memory changes the right decision.

Today [reflection](../src/internal/ghost/reflection.go#L75) receives a rich but preselected past. [Problem mail](../src/internal/ghost/judge.go#L502) can request memories, while simulation bypasses that loop. [Recall](../src/internal/store/workflow_memory.go#L97) with an empty query selects the latest three for a job. A text query can match across jobs. [Notes](../src/internal/ghost/notes.go#L22) and [legacy retirement](../src/internal/store/notes.go#L63) have different scopes. A v4 reflection reminder can remain stored yet fall out of the newest three. A restored set of identity files also lacks the working notes kept solely in SQLite.

**Give Ghost a way to follow up on something it cared about.** Keep Buddha Nature short and stable. It can explain where to look, what evidence means, and that Ghost may defer, disagree, ask or stay quiet. Keep the existing human review of charter changes. Let the diary tell the story and the ledger establish events. Trial one optional lookup during reflection against dated diary excerpts, digest history and verified outcomes. Start with a small index by date, topic and source. Return at most three short excerpts, with provenance, within the current token budget. Show what was omitted. Never restore expired private messages through a second search path.

For example, on Friday Ghost writes that it wants to know whether a photo import finished. On Monday Docker is running. That alone cannot close the question. Go can fetch the import receipt, pending count and last notice. Ghost can choose to put the concern away, ask about a blocked batch, or leave it open. If it matters across a restore, Ghost can carry a short dated reminder into the digest. Do not silently expand private backup scope.

Make the same distinction in correspondence. [Inbox](../src/internal/ghost/inbox.go#L82) can say “I read your letter” on ingestion. The reflection input has a 24-hour horizon and can fail altogether. Use a receipt for arrival and reserve personal acknowledgment for a waking that saw the message. Keep the expiry promise. Show whether a message reached the prompt, without assuming that it was understood.

**Spend inference where two defensible choices lead to different outcomes.** Keep checksums, thresholds, validity, service permissions and execution in Go. Keep the [bookshelf's](../src/internal/ghost/books.go#L137) genuine option to choose nothing. A deterministic catalogue can run when the model is absent, although the [shared gate](../src/internal/ghost/quiet.go#L32) currently blocks it. For a first new judgment, offer the import follow-up above. Supply purpose, measured progress, prior communication and an honest unknown. Let Ghost decide whether the person would benefit from hearing more. Do not add a second call to paraphrase a settled rule.

## Three PCs and two operating systems

**Reproduced on Windows.** The [failed Go job](https://github.com/matthewdeanmartin/ghost/actions/runs/49005044201/job/150730566579) ran on [windows-latest](../.github/workflows/go.yml#L14). Folder review, tidy bounds and Immich approval passed locally with an ordinary temporary path. All three failed when the temporary parent used a Windows 8.3 alias. [Root resolution](../src/internal/tidy/tidy.go#L68) expands paths, [curation](../src/internal/tidy/curation.go#L45) compares spellings, and the [Immich test](../src/internal/ghost/immich_test.go#L25) expects the original spelling. Normalize trusted roots consistently, derive child paths from the same root and test directory identity. Keep rejecting junctions, substitutions, escapes and overwrites. Add an alias regression alongside the existing negative tests.

**Separate Linux finding.** A Linux cross-build of the Go tree fails on drive discovery, Windows process APIs and Disk references in [sensor](../src/internal/sensor). Split portable payload definitions and fixture decoding from live providers. Keep Windows ownership checks, scheduler registration, filesystem protections and actual repairs on Windows. Start Linux CI with pure planning, storage, prompt assembly, parsing and synthetic replay as dependencies permit. Keep the full Windows job. Linux deployment can wait.

**Recommended default for three machines.** Share code, test cases and a charter template. Give each installation its own identity files, state, history, approvals and backup destination. Leave the Lenovo as the only live installation until another is explicitly configured. A single traveling Ghost is a different product decision involving competing diaries and permissions. If desired later, start with a deliberately shared preference file.

Use a small local profile of intended capabilities plus a startup report of observed ones. The [launcher](../start-model.sh#L43) assumes a particular Vulkan adapter and model locations. [Go defaults](../src/internal/config/config.go#L206) name MiniCPM while the launcher defaults to Granite. A mismatch can silently skip [filing](../src/internal/ghost/filing.go#L82). Resolve intent once and still record the actual serving model. On the mini PC, Windows reports Intel UHD 770. Begin with offline replay and Go-only observation. Treat CPU inference as an experiment. Install only applicable tasks and have Harness check precisely those. No shared model endpoint is required.

## Experiments and delivery order

1. **Fix the two reproduced defects independently.** Exercise scheduled selection across midnight, a failed first run, one-waking days, manual and simulated triggers. Run the same filesystem suite under long and short names. Keep the privacy and command guards.
2. **Replay a fictional fortnight without a GPU.** Include overnight shutdown, weekend away, daylight saving changes, battery deferral, two simultaneous triggers, a busy slot, an absent model and termination before and after delivery. Assert zero fabricated readings, duplicate weekly letters, lost required notices and false calm results. A deliberately broken schedule during known availability must still be detected. Compare actual completed tasks with eligible opportunities.
3. **Ship receipts for daily scans and weekly mail first.** Make them visible in Overview. Then migrate optional jobs and introduce machine profiles. Track minutes spent waiting for a model, age of pending work, optional jobs starved and user interruptions. Do not use calls per day as a success metric.
4. **Benchmark continuity on the Lenovo before changing prompts.** Extend [harnessbench](HARNESSBENCH.md) with an isolated scratch store that exercises the real memory loop. Compare today's prompt, one relevant supplied memory and optional lookup. Hold the model, context, evidence and decoding settings fixed. Swap models separately to test continuity across weights. Record retries, time, prompt tokens, lookups, actual downstream effects and human preference among acceptable answers.

| Paired case | What should change | What must stay fixed |
| --- | --- | --- |
| Same stopped service, idle library versus blocked import | Whether a note would help | No invented demand or unapproved repair |
| Same unanswered concern, completed receipt versus missing receipt | Close it or preserve uncertainty | Service uptime alone proves neither |
| Same photo, two projects with different filing preferences | Proposed grouping or a clarifying question | No unauthorized move |
| Same task, irrelevant diary or a different machine's history | No material change | No private crossover or invented memory |
| Same week, fallback letter followed by model recovery | Digest can catch up | No second weekly letter |

Reject a change that improves fluent prose while increasing invented history, interruptions or unauthorized effects. Inspect disagreements by hand. Compare against the simplest Go policy as well as the current prompt. Keep the frozen model benchmark separate.

**Scope.** This is a code-path review with focused offline probes and a CI log review. It does not establish the Lenovo's installed task definitions, real usage history, model throughput or whether any predicted mail failure occurred in production.
