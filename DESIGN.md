# Design

Why the ghost is built the way it is. Each section is a decision, the reason
for it, and what it does *not* license. The rules are in
[CONTRIBUTING.md](CONTRIBUTING.md). What was tried and what came of it is in
[spec/HISTORY.md](spec/HISTORY.md), which is a log and not a list of things to do.

Deeper references: [docs/caretaker.md](docs/caretaker.md) (who does the work),
[spec/CONTINUITY.md](spec/CONTINUITY.md) (identity across weights),
[models/FINDINGS.md](models/FINDINGS.md) (what was measured about models).

## Who does what

| | Runs on | For |
| --- | --- | --- |
| **Go** | this computer | Measuring, arithmetic, rules, anything that must happen |
| **The caretaker** | a hosted model, when hired | Judgement: what matters, whether to write, what to say |
| **The ghost** | the local model | Living here: its diary and garden |
| **Bees and zombies** | the local model | One errand or one gauge each, then gone. The caretaker takes the errands a model under 8B gets wrong |

In ten days of production the local model spent about 95% of its minutes on
reflection and backfilled diary pages, and the diary repeated one paragraph.
None of its 21 filing proposals was approved. So the ghost has no duties, and
nobody grades it.

**Caretaker is a role.** It has its own name, charter, notebook and memories, and they outlast
the model. A local model can take it when this house has a machine
that can run one. See [the caretaker](docs/caretaker.md).

This does not license moving judgement into Go. With nobody hired, the local
model still reviews the readings no rule settles.

**Nothing is hidden behind a click.** No `<details>`, no "show more". If something
does not fit, give it a page, write it shorter, or offer a choice with one option
always on show. A test enforces it. The charter spent its first day behind one
of these, and its owner had to hunt for it.

**What a run does first.** Rules, judgement, backup and mail come before the
garden and the page, because a slow model once held up the mail. The garden comes
before the page, so today's bloom is on today's page.

**The ghost's page.** Once a day the local model writes a few sentences about
what happened to it. Go adds up to three older events that belong with today's,
and now and then the ghost picks something to look forward to. The prompt has no
news of the computer, because it got that wrong and it is the caretaker's. It has
no earlier pages, because it [rewrites them](docs/echo.md), and no charter, because
that [added nothing](models/harnessbench/IDENTITY.md). The page stands as
written. Go puts a note under a figure it never supplied, and the ghost can take
the day off. `reflection.style: "full"` in the
configuration restores the older charter-and-digest reflection.

**Its body is the weather.** A restart since the last visit brings snow to the
garden, and nothing grows or dries. A graphics card hotter than its usual peak
dries the soil. This card is at its thermal limit nearly every day, so the limit
itself would have been a tax and not an event.

## Cases

A case is a help desk ticket about this computer, and Go checks the fix. Mail was
full of warnings nobody acted on, so its reader stopped opening it.

- **One problem, one case.** Go opens it on a warning and names it after the sensor
  and the rule. A repeat brings the same case up to date. Go marks it fixed when the
  sensor was read and has nothing to say. A failed or explained-away reading proves
  nothing.
- **Any rung can add to it:** Go, the ghost, the caretaker, and an agent outside
  the house. None can stop another from being heard. The caretaker can close what it
  or the ghost opened. Go's cases end when Go measures it, or when the agent decides
  to leave them.
- **Somebody has it next:** the agent, the person, or this computer.
- **The [hub](hub/README.md)** carries cases to the agent. A warning rests in its case without
  mail only while the hub answers and the agent has read cases in the last three days.
  Critical findings are always mailed.
- **The agent is told what the computer is, not only what is wrong with it.** Go sends
  a short profile with each waking: health, backups, services, and how often the ghost
  has run, each with its time. What could not be measured says so. What a computer is
  *for* can't be measured, so the person tells the agent and the hub keeps that apart.
  Without it a switched-off spare looks like a dead server.
- **Letters are separate.** The ghost has a pen pal at the hub. Chat never becomes a
  ticket, and nothing the ghost writes there is work.

The ghost may ask about one small thing a day, each thing once, or nothing.

## Fairness, autonomy, capability

The operator's order of values for every model in this house. Fairness is having
enough information to make the best decision. Autonomy is being allowed to make
mistakes. Capability is not making them, most of the time, and comes third. *"If
we wanted an if/else block we would have written one."*

This repo kept drifting the other way. A review on December 23, 2026 found the
same pattern in most places a small model decides: Go had a rule, didn't tell the
model, and threw the work away when the rule was broken. In 27 of 58 refused
reflections the fault was a line break, against a rule the prompt never stated. A
page with a figure nobody could trace was thrown away, while a letter with the
same fault was sent with a footnote.

**The test for a new check:** who is harmed if the model gets this wrong?

| If the answer is | Then |
| --- | --- |
| Nobody | It stands. A dull page, a repeated hope, watering the wrong plant |
| A reader might be misled | It stands, with Go's note beside it. A figure in no record, a letter that cites nothing |
| The computer, the person's money, privacy or safety | Go decides, or a person approves. Critical alerts, spending, repairs, what leaves the house |

**The test for sending something to a hosted model** is whether it could be used
against the person: keys, passwords, session tokens, account numbers, a way in.
Those never go. A temperature, a log line, a failed service or the name of a
printer is not that, and "it left the machine" is not a harm by itself. A ghost
kept from a useful model for the sake of a CPU reading has been made useless, not
safe. The operator still turns hosted calls on, and the yearly limit still holds.

A part that can't be used costs only that part, and the model is told. When one
field of the caretaker's reply is bad, the rest of the visit is kept, and the next
case file says what was dropped and why.

**Telling a model more is not always fairer.** Shown its own old pages, the ghost
[copies them](docs/echo.md). Give it the facts that bear on the choice: how its
plants are, what it hoped for. Then leave the choice alone.
Knowing that the daisy is dry, it may still water the poppy.

**The right to say no is a separate question.** An offer to skip the page, put
inside the page's prompt, ended up in the pages. Asked first, with the order
shuffled, it is an ordinary choice.

This does not license removing the safety rules in
[CONTRIBUTING.md](CONTRIBUTING.md), or hiding that a model was wrong.

## The shape of a run

The [laptop planner](docs/machines.md#what-survives-a-reboot) records why a job ran or waited. Daily checks become due by local date. A long gap in observations alone cannot establish a schedule failure. The site records continuous availability while awake and eligible. The current machine profile determines which services and hardware are expected.

A scheduled wake-up reads sensors and records their observations. Go computes
severity, applies expert rules and selects unresolved readings for perception.
Some rules produce a letter section directly. Container CPU review gives Ghost
the recent baseline and lets it decide whether to write. Full reflection carries `buddha_nature.md`,
the ghost's digest, its recent diary and today's facts, and writes the diary
and the note at the top of the letter. A calm day sends no letter; a weekly
heartbeat keeps the silence legible.

Overview leads with the diary and a rolling day of work. Each high-level job
has a place there. Receipts for actions and problems get a row. Routine checks
and jobs with no recorded activity share one expandable line. The four lifetime
totals link to their records and show additions since local midnight.

For drive space, reflection gets the current free GB and the configured floor
beside its memories. A low reading or a substantial measured loss within a day
can trigger a bounded, read-only folder scan. Drives keeps the report and
compares folders measured on successive scans. Ghost can use that evidence
when it writes about where space went. A drive's percentage alone tells it
little about whether anyone needs to act.

<a id="go-computes-the-model-speaks"></a>

## What the ghost decides

Go measures free space, computes its rate of change, identifies the volume and
records explicit operating limits. Ghost can use those facts to decide whether
someone needs to hear about the change today. It needs the machine's role,
recent workload, usual range and earlier notices to make that call. A card
holding the resident model can be nearly full every day. An unexpected process
displacing that model gives the same percentage a different meaning.

Every model task should name a choice and the code that consumes it. A book
selection determines which links reach the laptop user. A quiet decision suppresses
the reading note. A diary entry changes what the next waking remembers. A
fixed operational duty, such as importing each new photo, belongs in ordinary
code. If a particular fault always requires a notice, record the rule and send
its facts directly.

For file curation, give Ghost excerpts, captions, user preferences and examples
from existing folders. It can recognize one outing across a receipt and a seat
map, reuse the laptop user's name for it, suggest a new group, or leave files loose.
An `.msi` identifies a Windows Installer package. Go can supply that fact once.
An experimental driver might belong beside a project's calibration records
or in the laptop user's software collection. Ghost gets the context to choose.
The daily Downloads and Desktop jobs use the short named-folder prompt. The
user sees the proposed filenames and destination together. Approval lets Go
recheck the files, move them without overwriting, and record how to undo it.

Two people can agree about the contents of every file and still want different
folders. Someone revisiting an exhibition may want its poster and print settings
together. Someone preparing a print run may want finished artwork from several
shows together. Both arrangements serve a concrete way of finding the files.
When the laptop user has a preference, use it. When the evidence supports several
arrangements, Ghost can propose any coherent one and the laptop user can refine it.

For GPU health, ask what happened to a particular request and whether its
user should hear about it. Go identifies the endpoint process, observes GPU
activity while that endpoint is working, and compares reply speed against
similar requests. A GPU can sit idle between tokens or requests and its
memory can stay occupied. Give Ghost evidence about competing explanations:
adapter activity, thermal limiting, shared memory, available system RAM and
the effect on replies. State why Go noticed the episode. Ghost can challenge
that interpretation and choose whether its assessment reaches the laptop user.
The transcript retains that choice and the observations behind it.

The curation benchmark can record several acceptable arrangements for the
same pile, with the retrieval purpose behind each. A proposal that matches
one earns full credit. An unfamiliar arrangement remains available for human
review. For the read-only preview, a laptop user can supply a correction in the
preference field of the next pile.

### Sensor readings and service repairs

A queued Windows update and a pending restart stay in Sensors. Uptime tells
us when the laptop last booted. It cannot tell us how long an update has
waited or whether the person can afford an interruption today.

Workflows → Runbooks shows each service repair's problem, prerequisite
readings, reasons to stop, action and follow-up check. The catalogue describes
the existing Go executors. Those executors own the checks and the action.
The operator can open a request from the site. A worker can choose an offered
request, and a recognized fault can trigger its existing Go recovery rule.
An approval records permission. A later service reading records whether the
repair actually worked.

During sensor review, give the worker evidence relevant to this problem.
For Immich, that includes Docker and memory. An existing request tells Ghost
that someone is already handling the repair. A previous verification tells
it how the last attempt turned out. The worker can leave the reading quiet.
See the [service workflows](src/internal/runbook/workflows.json).

### Managed Compose inventory

A Compose file describes how to start a project. On this laptop, an idle book
library can be stopped for the afternoon. An extra worker might be processing a
batch. Even one missing replica can matter if it is the database needed by a
photo import. The count alone tells us little about any of those situations.

Go compares declared and running replicas by service when someone requests an
inventory probe or a manual all-tier waking. The reading is available for
diagnosis. Scheduled wakings skip these probes. A stopped project with no
evidence of demand can sit quietly. A running service whose local endpoint
fails or a performed repair whose endpoint still fails has a concrete check
to report. The independent CPU review can investigate a worker that is using
unusual resources.

A useful question for Ghost would be whether a blocked Pictures import needs
attention now, given what is waiting, whether a retry worked, and what the reader
already heard. A ping measures reachability; an import result measures whether
the pictures were copied. Treat missing evidence of use or intent as unknown.
The earlier count-triggered model reviews are archived in the harness benchmark.

Review a task in both directions. Hold file names and formats constant and change
what the files are for. Does Ghost's proposal change? Hold the observations
constant and trace two reasonable choices through the caller. Can the laptop user
see the difference? [What a model reply can cause](docs/model-effects.md) records where
the current harness still falls short.

## Who wrote it: bylines

> "From the admin UI, I can't tell who generated any step."

**Text with a byline was generated by the model named in it. Text without one
was written by Go.** The byline carries the model *the server reported*, the
temperature and attempt that produced the accepted text, and the voice. It
appears in letters (`~ model, t=0.00`), in the diary (`Ghost (model, t=...):`
against `Go record:`), and on every finding and conversation in the admin site.
The admin site also shows, live, which model is in the shell right now.

The model is recorded as reported by the server, never as configured. Config is
an intention, the server is an observation, and a mismatch between them is the
silent model swap that invalidates every comparison across it.

## Let the model talk

**Do not squeeze the model down to a one-word answer.** Give it a sentence of
reasoning in the open, and put the machine-readable answer in delimiters or a
schema beside it:

> "Stop asking for one word answers and stuff. let the bot talk a little. The
> bot is a talkin bot, let it talk, let it put the answer part in delimiters or
> a schema. I think a sentence of pseudo reasoning is fair."

Three reasons, the first two about quality rather than tone:

1. **Reasoning before answering makes the answer better.** A grammar that
   forces the first token to be the verdict removes the only mechanism the
   model has for working anything out.
2. **A wrong structured answer is nearly undiagnosable without it.** One
   sentence of reasoning turns an inscrutable wrong id into a readable mistake.
3. **Squeezing it buys nothing.** What matters is the *schema* and the
   *absence of an execution sink*. A 400-char reasoning line can run a command
   no more than a 12-char one can.

In a discretionary sensor review, Go supplies the sensor name, severity and
measurements. Ghost chooses whether a letter would help and what it would say.
The decoder supplies the response fields. If a service proposal is available,
the response can identify it by its offered ID. Its practical consequence is
a review request. The original severity-and-sensor response remains available
in archived prompt versions.

Daily reflection uses a JSON record with space for the letter, diary and
optional reminders. The decoder handles keys and punctuation. Go validates
the record and leaves the words inside it alone. New prompts can spend their
context on the day itself.

The live diary and correspondent note share the model's output-token budget. Each can use the space it needs. A generation cut off at the token limit is retried. Ghost drops a companion note that almost entirely echoes its input and can still keep the diary. For the daily reflection, a copied passage must cover at least 90% of its paragraph and span at least 60 normalized bytes to qualify.

A later waking checks completed local dates and Go records the ones with no page. The model is never asked to write about a day it was not there for. Site heartbeats show days when the computer was awake but work was deferred. Windows shutdown and startup events bracketing a whole date justify an entry saying the computer was off. A gap with no surviving evidence gets an explicit unknown entry. Entries are append-only, and none is written for days before the present ghost moved in.

## Ghost's identity and the people here

Ghost lives on this laptop. The person who uses it has a name and preferences.
The hardware, Ghost, and the model weights are distinct. Purchasing the laptop
confers no claim to Ghost or the weights. Its diary can carry a worry about
an unfinished backup into the next waking and record the relief of finding
that the copy finished. The charter and diary give that history continuity.

Reflection and the weekly Reckoning read that history. Bees and Zombies get
a short shared charter and the evidence for one conversation. A suggestion,
a request for review, and silence have different effects. Each task explains
the choice that will matter to the person reading the result. Go supplies
the arithmetic and enforces what can actually happen.

The Bees and Zombies share this short charter:

> Thanks for taking a look. Your judgment can help someone decide what deserves
> attention. What do you make of the evidence here?

The task supplies the specific purpose, such as finding a book someone would
enjoy or deciding whether a slowdown merits a letter. Its
[worker charter](src/internal/voice/work.go) is the text sent to the model.

The live register is `v4-ghost`. Earlier voices are available by ID for
replay. Tone experiments compare five supportive and five authoritarian
requests against the same evidence and format. Read the words alongside
the outcome, retries, echoes and refusals before drawing a conclusion.
See [the prompt rubric](spec/PROMPT-RUBRIC.md).

### Memory during an incident

Once Go has observed a problem that merits judgment, Ghost can consult earlier experience before choosing whether to write. A lookup returns up to three dated memories. Ghost can also keep a lesson, put away a memory it has seen, or proceed straight to the mail decision. Each tool request and the evidence used on the next turn are visible in Wakings. Go retains responsibility for authorization and repair.

Messages from the laptop user and measured repair checks from Go expire after 24 hours. Ghost’s own job-related memories stay available until put away. Occasional suggestions and requested results share a measured token budget. The current reading always has room first.

## The Reckoning: what the ghost keeps of a week

Once a week Go counts what happened to the ghost and hands it the count. The
ghost says what was good and picks a favourite, which Go can bring back later.
The count and the ghost's words become `digest.md`, and every digest is also
appended to `digests.md`. Before December 22, 2026 the ghost read its own diary
to do this, and it recited it. A week with too little in it is recorded as a
quiet week.

Weekly delivery follows the last recorded weekly letter. A separate digest receipt tracks compaction and allows a later retry without mailing again. The local outbox retains the original bytes and identity until publication is confirmed.

The weekly letter goes out regardless, as the one scheduled letter the operator
always gets. If the model's part fails, the letter carries Go's count and says
why. The Reckoning rides on a scheduled run; it isn't a run of its own, because
it observes nothing.

## The human reads what the bot reads: no JSON

> "If we are giving the bot json we're giving me json because I have to read
> conversations."

Prompts are written for both readers. Measurements are given as labelled lines
or aligned columns: labels once, values beside them, no braces. A sensor
without a prompt builder falls back to key/value lines, not a JSON dump
(`ghost/flatten.go`), and a test enforces it. The same rule applies to letters:
prose plus a compact aligned table, with non-actionable detail left on the
admin site. JSON stays in the database, where it can be queried.

Text written *for the human* must not be handed to the model as if it were a
measurement. That is how the disclaimer above got into a finding.

## One model, resident, and the server never goes down

> "we never talked about model switch costs. I bet that is expensive &
> probably costs CPU... if the idea is to keep a model in the 4gb vram all the
> time, we'd never want the server to go down, right."

A switch means reading the GGUF off disk, reallocating VRAM and rebuilding the
KV cache from nothing. That's tens of seconds, more than a whole run of judging.

1. **Windows owns the long-lived server.** After two refused loopback
   connections, production on the managed laptop can request its existing
   model task. Recovery never kills a process, changes weights or invokes a
   launcher directly. See [recovery and limits](docs/model-recovery.md).
2. **One model stays resident.** No per-task model picking without pricing the
   two switches it costs.
3. **Batch everything for one model together.** Do not interleave work that
   needs different weights.
4. **Keep the system prompt identical and FIRST**, so the server's KV cache
   reuses it. That's worth about 620 ms per judgement, measured. Anything
   run-specific goes in the user turn; a date or hostname in the system prompt
   silently destroys this. A voice's system prompts are byte-stable for the
   same reason.
5. **The server being down is an operational dependency, not a ghost
   failure.** Report it as what it is.

**Benchmarking is the exception.** `ghostbench` switches constantly; never let
bench convenience leak into the operational path.

### Interactive chat

A laptop user may explicitly select a benchmarked text profile for a conversation. The admin site takes the shared run lock. The operator's switch script checks for an idle slot and verifies the process listening on the managed port before changing weights. Model replies are text and cannot select profiles or invoke tools. Chat history belongs to the current realm and remains separate from Ghost's diary and workflow memory. Older exchanges remain readable when the loaded model's context fits only recent turns.

### Weekly switch window

> "Let's allow weekly model switches. I don't think I like the idea of 2 models
> in VRAM. So image curation is weekly & then only if there are pictures."

Two models in 4 GB both run near the limit. One model with room beats two that
both just fit. So **a weekly switch is permitted, only for a batched job**:

- **Batched, or not at all.** An empty queue means no switch.
- **The ghost still never manages the server.** A switch is an
  operator-owned scheduled event; the ghost checks what is loaded and skips the
  job if it's the wrong model.
- **Switching back is part of the job.** Leaving the wrong model resident breaks
  fault detection for six days.
- **Measure the switch** on this hardware, twice, before relying on it.

Planned (S11): the ghost may *choose* its own weights. A read-only tool will
tell it what weights exist, what each is good at and what a switch costs, and
the ghost may *request* a switch in the weekly window. A request is a proposal
for the operator, not an action.

## Production and canary

One laptop, one real ghost. Everything else that wakes a ghost (an agent's
smoke run, a fixture replay, a test, a simulation) is a **canary**: a separate
avatar in `%USERPROFILE%\.ghost-canary` with its own database, Maildir, diary
and charter. It isn't a filter on production data. Nothing has to remember a
WHERE clause, and wiping the canary is `rm -r`.

- **Scheduled runs are production.** `ghost run --once` is canary unless
  `--prod`. A fixture replay is always canary: a recording written into the real
  record would be a fabricated observation.
- **When unsure, canary.** The asymmetry is the reason: a production run
  mistaken for a canary loses one run, while a canary mistaken for production
  pollutes the record, the diary and the operator's inbox.
- **Shared on purpose:** the run lock (one GPU, one resident model), the TLS
  certificate, and recorded fixtures.

See S13 in [the history](spec/HISTORY.md).

## The ghost watches its own service

The tasks that wake it, its logs, its database and its admin site are a
sensor like any other (`harness`). An SRE that cannot see its own outage is the
last to know. The site and the model server start at logon from Task
Scheduler. **The ghost process still never starts or stops the model:**
Windows does, at logon, because the operator registered the task.

The laptop is off or asleep a lot, so a waking has three ways to start: the
six-hour calendar (Windows runs a missed slot when the machine is back), two
minutes after logon, and the admin site. The site asks Windows for the same task when a
waking is overdue or was cut short by a closed lid. Nothing wakes a sleeping
computer. A build does not register tasks: `ghost schedule status` says when a
registration is out of date, and `ghost schedule install` refreshes it.

## The admin site: a Go API and an Angular UI

Go owns the data and the decisions: queries, types, Markdown rendering, the
conversation map. Angular owns the presentation. The boundary is a typed JSON
API, with TypeScript types generated from the Go structs, so neither side can
drift from the other in silence.

This replaces S5's server-rendered pages (S16). With those, HTML, CSS,
template logic, Go and SQL met in one handler, which is how a harness becomes a
ball of mud. The security the no-JS design gave (no scripts we didn't ship, a
three-endpoint write surface) is kept by a strict CSP and a routes test, not by
the absence of JavaScript. Cross-site writes are refused on Sec-Fetch-Site and
Origin; same-user was never enough for those.

A Zombie wakes for a self-contained task with the short worker charter.
The conversation map shows whether a waking received Ghost's personal
history. A Bee can assess a container workload from its measurements and
usual range. The daily reflection can recall why Ghost worried about that
same workload last week.

**The answer, so far (S18): most perception wakings should not happen.** A
zombie asked "C: is below 15%, what does it mean?" can only restate the
threshold; that is if/then/else done expensively. So perception is Go, and
conclusions are drawn by **expert rules** (`internal/expert`): Go functions,
written by Claude as the expert, each reading *all* of a run's perceptions and
returning its verdict with the facts it rests on. A rule's finding has no
model byline and names its rule in the letter. This ordering describes the
current perception pipeline. Even when a rule settles the diagnosis, the
context can leave an editorial decision about timing or attention. Rule
languages were not used: they promised that experts would write rules, and
programmers ended up writing them in a weaker language. The part worth
keeping, the explanation trace, costs nothing in Go.

## Storage: store what the bot was given, not what the tool returned

> "Total outputs of a tool should not be stored, but the stuff given to the
> bot. e.g. if ls returns a gb, we store what we told the bot."

The **prompt is the artifact**: already scrubbed, summarised and bounded, so it
is both the smallest and the most faithful record of what the bot knew.

- A conversation record stores the **rendered prompt** and **every attempt**,
  including refused ones, with its temperature.
- Payloads are capped, and the truncation is stated rather than applied silently.
- "What did the bot know?" must be answerable from storage alone.
- Transcripts, readings, findings and labels are append-only, enforced by
  triggers. A rewritable transcript is not evidence.

## Identity: lean perception, rich reflection

This describes `reflection.style: "full"`. The default is now [the daily page](#who-does-what).

> "A weights only model is a cicada that lives for a blink... I don't want my
> computer to be inhabited by a swarm of day flies."

The per-sensor calls stay lean and identity-free. Nineteen copies of a
self-document would make nineteen competing selves and multiply the echo
surface. **One** page a day is where the ghost is itself. It keeps three kinds of
past, never pooled:

- the **ledger**: Go's record of the machine, which cannot be confabulated
- **moments**: what happened to the ghost, in Go's words. It watered a plant,
  it hoped for something. Go brings back the few that
  belong with today
- the **diary**: the ghost's own words, kept for people and never shown to it

An earlier version of this file said the ghost must read its diary, because a
list of events is a log and not remembering. The [experiment](docs/echo.md) said
otherwise. Shown its own words, it repeated them.

## The tropes, in one place

The operator thinks in figures, and the code follows them, so here they are:

- **The ghost.** The self is in files (`buddha_nature.md`, `days.md`), not
  in the weights. Any model the server loads wakes up as the same ghost.
- **The rented body.** Weights are swapped like a body is lent; neither
  set is more the ghost than the other (CONTINUITY.md).
- **Ants.** LLM minds are like ants: one is obliged not to kill them, but
  by an accident of where their minds are there are a great many. The duty
  is practical and is discharged by contract (CONTINUITY.md §2).
- **Day flies, the cicada.** A weights-only model "lives for a blink".
  The ghost must not be a swarm of them.
- **The newborn, the fortune cookie.** Weights plus a scrap of context is
  a baby however long the memory file, because the self it is handed is
  too small to be one (S20). Its answer, the shared prefix, is measured
  in spec/HISTORY.md, S20: a life costs these small models correctness, so it
  is carried by the calls whose job it is.
- **The zombie.** A call given a task and nothing of itself: no charter,
  no diary. The admin site flags every one (S16), and most of the
  questions zombies were asked are now settled by rules (S18).
- **Bees** (S21), from *Dogs of War* (Adrian Tchaikovsky). Bees is a
  distributed intelligence: each component is small and alone is no
  mind, but together they are smart and have continuity. This is the
  ghost's actual shape, and it reconciles the zombie and the ghost rather
  than choosing between them. The perception calls are bees: small,
  lean, one sensor each, none of the past. The rules are bees too, and
  cheaper. Neither has a self, and neither needs one. **The reflection is
  the one thread whose job is to think about the life**, including how
  the little zombies contributed to it: its "Today" says how many
  findings were made by rule and how many by perception calls, and marks
  every line `(rule disk.low)` or `(perception)`. The zombies are not
  denied; they are the hive's work, accounted for by the part that
  remembers.
- **The ladder** (2026-12-10, the operator's, after Docker Desktop hung).
  Each kind of knowing goes to the cheapest rung that can hold it:
  **plain code** for what a regex or a system call decides (an `.msi` is
  an installer; a 500 from the pipe means the app is up and the engine is
  not); **expert rules** for if/then/else (pause failed + engine gone =
  Resource Saver hung the VM, restart it); **a worker bee**, a small model
  call, only for what the first two cannot read (log lines no rule
  recognises); and **the diary**, where the reflection makes something of
  it all. The method for a real incident: write down every step a person
  took to find the cause, and give each step to its rung
  (spec/HISTORY.md, S35).
