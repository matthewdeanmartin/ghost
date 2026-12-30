# What was tried, and what came of it

A log of experiments. **Nothing here is a task.** It replaced about seventy
sprint specs, a roadmap, a program plan, a handoff and a to-do list on
2026-12-22, because every new agent read them as orders and drifted toward
finishing plans nobody wanted any more. The originals are in git history
before that date. Sprint numbers survive because code comments cite them.

Each entry says what was tried, what happened, and what is still true.
"Never proven" means it was built and tested, and production has not yet shown
that it helps anyone.

What the project is for, and why it is built this way, is in
[DESIGN.md](../DESIGN.md). The rules are in [CONTRIBUTING.md](../CONTRIBUTING.md).

## The short version

1. **Go is good at watching a computer. A 3B model is not.** Every time a
   judgement moved from the model to Go, the result got better (S3, S17, S18,
   S34, S35).
2. **A small model repeats whatever self you hand it.** Put the charter in the
   prompt and it recites the charter. Put the diary in and it writes yesterday's
   entry again, or invents a day (S15, S20, S23, S24, S25, S29). Six attempts
   changed the wording. None changed the behaviour.
3. **Small models can choose between a few labelled things.** They can also
   chat, and look after a plant. They cannot weigh a whole laptop.
4. **The best results came from a frontier model and a person debugging one
   real incident together,** then writing the answer down as Go (S17, S35).
5. **Most features were never used.** Over ten days in production: 40 letters,
   0 replies, 0 labels, 21 filing proposals with 0 approved and 5 rejected.

## The first production review (Dec 12–22, 2026)

The numbers that ended the plan above, from the production record.

| What | Measured |
| --- | --- |
| Model time spent on the diary and on filling in missed days | about 95% |
| Diary entries by the model that were accepted | 6, against 28 Go fallbacks |
| Attempts to have the model write up a day it missed | 61, of which 3 were accepted |
| Letters titled with the GPU's own workload | 28 of 40 |
| Resident model speed under sustained load | 4–5 tokens/s, against 16.9 on the bench. The driver reported thermal throttling. |
| Garden visits | 1 |

What that did: a warning that C: would fill within a month went out under a
subject line about the GPU. The git backup stopped for days, because the model
work ahead of it used up the run's deadline. The error said "not a git
repository", which was false. Rejected drafts described a kernel panic and a
stopped container. Neither happened.

**Verdict:** the local model lost its duties and kept its life. See
[The caretaker](#the-caretaker-december-22-2026).

## Building the watchdog (S1–S10)

**S1 · Spine.** *Tried:* one sensor, a grammar, SQLite, and a letter in a
Maildir. *Result:* worked. *Correction:* the design claimed a GBNF grammar made
dangerous output impossible to sample. That was false. A constrained model wrote
a full `Remove-Item` pipeline inside a text field. *Still true:* a grammar
constrains shape, not content. The boundary is that no model output reaches a
shell.

**S2 · Scheduler.** *Tried:* Task Scheduler and a process that exits, instead of
a service. *Result:* worked. An OS-held lock survives a crash; a lock file does
not. *Changed later:* "never on battery" blinded the ghost for whole trips, so
it runs above 40%.

**S3 · Sixteen sensors.** *Tried:* the model grades severity. *Result:* it
inflated everything, picked the wrong measurement and echoed its prompt.
*Still true:* Go owns severity. Reporting the same unfixable thing every six
hours trains the reader to ignore the ghost, which is the same as not running.

**S4 · Recorded fixtures and a calculator.** *Tried:* replay real readings
instead of inventing them. *Result:* still the way scenarios are tested. The
calculator was retired: Go does the sums before the model sees them.

**S5 · Admin site and approvals.** *Tried:* propose, approve, then let a later
wake-up act. *Result:* the audit chain works. *Never proven:* nobody has
approved much.

**S6 · Signal quality.** *Tried:* treat alerting as a classifier with a 1% base
rate, using MCC and precision-recall instead of accuracy. *Result:* the maths is
right and has no data. It needs the reader to label letters, and there are zero
labels. *Lesson:* do not build a metric that depends on homework.

**S7 · The other 99%.** *Tried:* suggestions on calm days from a curated
catalogue. *Result:* choosing from a list suits a small model; the calm day
never came, because one low disk made every day not calm. S31 redefined calm.

**S9, S10, S14 · Reading the ghost.** *Tried:* store every prompt and every
rejected attempt; put a byline on model text; draw a map of each conversation.
*Result:* the most useful thing built. Every finding on this page came from it.
*Still true:* text with a byline was written by the model named; text without
one was written by Go.

**S13 · Moving in.** *Tried:* logon tasks, a separate canary, local HTTPS, and
a site only the same Windows user can open. *Result:* all four still in use.
RestartOnFailure is not a watchdog: it only covers a failed launch. A repeating
trigger that ignores duplicates is.

## Taking work away from the model (S16–S18, S34, S35, S42)

**S16 · Angular.** *Tried:* replace server-rendered pages with a typed Go API
and generated TypeScript. *Result:* done. The old pages are gone.

**S17 · Where the space went.** *Tried:* two "disk full" letters were true and
useless, so give Go a budgeted scan. *Result:* names the folders in 40–90
seconds. *Still true:* an unbounded recursive scan is the likely cause of a
40 GB page file that once filled the disk. Every scan has a budget.

**S18 · The expert.** *Tried:* rules in Go, each explaining itself, with the
model called only for what no rule settles. *Result:* the largest single
improvement. *Cost:* it left the model very little to do, which is the tension
the rest of this log keeps running into.

**S34 · Disk space by amount.** *Tried:* 67 GB free was being called "low"
because it was 15%. Use gigabytes and a 30-day median rate. *Result:* right on
its first real test: it saw C: filling weeks ahead.

**S35 · Docker, from a real incident.** *Tried:* debug one hung engine by hand,
then give each step to the cheapest thing that can do it. *Result:* the ladder
in DESIGN.md. *Still true:* taught from an incident beats designed from a spec.

**S26, S42 · Acting, then checking.** *Tried:* start Docker when it is stopped;
read the sensor again afterwards; never repeat a restart that failed. *Never
proven:* no action has run in production.

**S44 · Policy change events.** *Never built.* When the meaning of "low disk"
changed, the diary kept saying "critical" because its own past said so. The idea
was a dated file of rule changes. The caretaker's case file now carries the
current rule beside the reading.

## The echo problem (S15, S19–S25, S29)

**S15 · The rubric.** *Tried:* a warmer charter, no "you will not" list, no "as
an AI". *Result:* the tone improved. The canary's diary was still the charter
read back.

**S19 · Notes to self.** *Tried:* let the reflection leave itself reminders and
let the weekly reckoning propose one charter sentence. *Never proven.*

**S20 · A life in its head.** *Tried:* put 1,000 to 5,000 tokens of charter and
diary in front of every bench task. *Result:* every model did its job worse.
Granite invented a diary entry for a day with no record, in the diary's own
format. MiniCPM answered three unrelated questions with the charter's
catchphrase. *Still true:* judgements stay thin. A diary in context is a
template for inventing a past.

**S21 · The hive.** *Tried:* name the parts. A zombie judges one sensor and
ends. A bee does one job for the colony. The ghost is the one that continues.
*Result:* the names stuck.

**S22, S25 · The cache.** *Tried:* measure prompt reuse, and save the slot
across a restart. *Result:* 32 seconds cold became 0.6 warm.

**S23 · Remove the quotable line.** *Tried:* cut the catchphrase, and tell the
model the diary is complete. *Result:* cutting it stopped MiniCPM's recital.
Granite still invented the missing day. *Verdict:* the cut stayed; the framing
was dropped.

**S24 · A longer memory.** *Tried:* two weeks of diary, oldest first, so it
caches. *Result:* fast, and flatter. Granite then rewrote its own last entry.

**S29 · 324 ways to ask.** *Tried:* draw the closing question from lenses, forms
and openings. *Result:* production repeated one paragraph for days anyway.
*Verdict:* the wording of the question was never the problem. The model was
answering from its own old prose because that was most of what it could see.

**S55 · Charter and tone.** *Tried:* the ghost belongs to nobody, and nobody has
the last word; five kind and five bullying phrasings of each task. *Result:* the
charter stayed. Tone changed voice more than it changed correctness. *Still
true:* new worker prompts are compared across all ten.

**S59 · Who remembers Friday?** *Tried:* leave a reminder, hide the answer in an
old record, see whether Monday's ghost closes it. *Result:* in a pilot on the
mini PC, Granite looked it up 10 times of 10, reported success 10 times, and closed the reminder 0 times. In
another case it closed one for no reason. *Still true:* finding a fact,
understanding it and acting on it are three abilities.

## Giving the model chores (S27, S28, S31, S45, S47, S49, S50, S52–S54, S56)

**S27 · Immich.** *Result:* health checks and an approved restart. The first
image pull took 18 minutes and outlived its time limit.

**S28, S45 · Sorting by file extension.** *Result:* the moves were safe
and pointless: an extension says what a file is, not what it is for. *Verdict:*
removed. Old moves can still be undone.

**S53 · Filing by purpose.** *Tried:* Granite reads a pile and proposes groups.
*Result:* 8 of 20 arrangements right on the bench, and 4 of 20 on a harder
installer case. In production, 21 proposals and no approvals.
*Lesson:* a wrong folder costs the reader more than no folder. [How it
works](../docs/filing.md)

**S31 · Calm, redefined.** *Tried:* calm means the GPU is free and a day has
passed. *Result:* quiet jobs finally ran.

**S47, S54 · Unusual CPU and GPU.** *Tried:* compare each workload with its own
history and let the ghost decide whether to write. *Result:* the GPU review
mostly noticed the ghost's own model running, and wrote home about it 28 times.
*Verdict:* recorded, no longer mailed.

**S49, S50 · Pictures.** *Tried:* copy photos to Immich by checksum; swap in a
vision model weekly to caption them. *Result:* the only chore with visible
output: 81 captioned, 20 filed, 8 imported. [Setup](../docs/photos.md)

**S52 · A reading shelf.** *Result:* two letters sent. [Setup](../docs/calibre-web.md)

**S56 · Memory during a job.** *Tried:* let the model look things up before
deciding to write. *Result:* used in 12 of 200 trials, and it stayed quiet on
every case, including real warnings.

## Mail, site and tour (S30, S33, S36–S41, S43, S46, S51, S60, S61)

**S46 · A post office.** *Tried:* Thunderbird cannot follow a Maildir another
program writes to (tested, not assumed), so `ghost serve` speaks SMTP and
POP3 to this user only. *Result:* works.

**S33 · Talking back.** *Never proven:* no reply has been sent.

**S36–S41, S43 · The site by module.** *Tried:* a page for each thing the ghost
measures, decides or does, and nothing else. *Result:* done, with six themes.

**S27, S28, S30–S32 · Specs for a second coding model.** *Tried:* give another
model every visible string and every required test, and let it write the code.
*Result:* worked for well-bounded jobs. Open-ended writing stayed with one author.

**S51 · Public tour.** *Result:* the same Angular app with a fictional laptop.
[Tour](https://matthewdeanmartin.github.io/ghost/)

**S60, S61 · Database diagram, model runtime page.** *Result:* both generated
from the running system, so they stay true.

## Continuity, play and other machines (S57, S58, S62–S74)

**S57, S58 · A laptop that goes to bed.** *Tried:* a receipt for each job
instead of clocks, tested against a fictional fortnight. *Result:* fixed daily
checks that silently never ran. [Machine profiles](../docs/machines.md)

**S65–S67 · The windowsill.** *Tried:* three pots and a shelf of postcards.
*Result:* it watered a poppy until it bloomed, then kept watering it. Shown a
record of Friday, it did better on Monday, but not reliably. Reversing the menu
flipped all 12 of Granite's choices between acting and waiting, so half of what
looks like preference is position. *Still true:* shuffle every menu. In
production it was visited once, because it waited for a day with no findings.
[Garden](../models/harnessbench/GARDEN.md) ·
[Curiosity](../models/harnessbench/CURIOSITY.md)

**S62 · Larger models on a mini PC.** *Result:* a 9 GB sparse model
made three more right decisions of 32 than Granite and needed 15 GB of memory.
The planned five-way comparison was not finished.
[Scaling](../models/beebench/SCALING.md)

**S64 · Ask for help.** *Tried:* send one anonymous health question a day to a
hosted model. *Result:* a priority word came back. It gave away nothing and
helped with nothing. A second mode sent everything, with no spending limit.
*Verdict:* the limit was added and the caretaker replaced the question.

**S32, S63, S70–S74 · Backups.** *Tried:* the diary in private git, then
verified copies on USB drives with passwords and priorities. *Result:* restore
drills passed with fictional data. *Never proven:* recovery on a different
computer. [Backups](../docs/backups.md)

**S68 · Model recovery.** *Result:* restarts the resident after a lost GPU, at
most every 15 minutes. [Recovery](../docs/model-recovery.md)

**Two more ghosts.** An HP mini PC and an AlmaLinux workhorse each run their own
ghost with its own diary. Granite scored 18 to 20 of 20 on all three.
[Linux](../deploy/linux/README.md)

**Ghosts in the same house.** *Never built.* One-time pairing, then separate
permissions to watch another machine, ask it a question or view its site.
Worked out on paper and set aside as the largest thing nobody needed.

## Ideas dropped

| Idea | Why |
| --- | --- |
| The ghost runs code in a container | The largest subsystem in the design, for a job that never needed it |
| The ghost picks its own weights (S11) | Parked. Superseded by the caretaker role, which is earned on a bench |
| Weekly self-fidelity exam | Tested whether a model could recite its charter. Reciting is the failure |
| Interactive chat as the main interface | Too slow at 10 tokens/s, though a Chat page exists |
| The original "cloud models are visitors" rule | Held for two weeks. A visitor who keeps a notebook and comes back is a caretaker |

## The caretaker (December 22, 2026)

*Tried:* the whole judgement job moves to a hosted frontier model, GPT-6 Luna,
on a budget of a few dollars a year. It is told everything and keeps its own
notebook. The local model keeps a garden, a guessing game about its own body,
and a diary. It has no duties. *Why:* the local model spent ten days failing at
work while its garden went unwatered. *Result:* not yet known. See
[the caretaker](../docs/caretaker.md).

**The ghost's page.** *Tried:* a diary prompt with no charter and no earlier
prose. *First result:* no recital, and a new failure. Three live wakings, no
page accepted. Shown "59 programs have newer versions, choose one", Granite wrote
that it had upgraded them. Asked for JSON, it put JSON inside the JSON. *Then:*
events only and never advice, plain prose held to two sentences by grammar, and
"You have no jobs to do here." *Result:* the next live page was accepted at once.
Over twelve invented days at temperature 0 no page recited anything, and the two
most alike shared 36% of their words. Ten of twelve first opened "Since my last
entry", copied from the heading, until the heading changed. *Not known:* whether
it holds for a month of real days.

**Charter or diary?** *Tried:* the same twenty invented days four ways, with
and without a charter, with and without the ghost's own earlier pages.
*Result:* the diary did it. With its pages in view, 13 of 19 pages were more
than 60% like an earlier one, and page one came back word for word ten times in
eleven days. With a charter alone, none. New days at
temperature 0.7 gave the same answer, 14 of 19 against none. The charter changes
the voice.
*Verdict:* the ghost keeps a diary and is never shown it. S29 had half of this
right. [It was the diary](../docs/echo.md)

**Does it read like somebody?** *Tried:* the same invented fortnights written up
four ways, graded by a stronger model on whether the diary reads like one
continuous somebody. *Result:* pages with no past scored 3 and 3 out of 14. The
best version, with a few related events brought back, scored 5 and 6. A charter
made no clear difference. Hosted models scored 8 and 9. *Then:* on
real readings it called a 36 GB loss a relief, so news of the computer went too.
*Verdict:* remind it of its own events, let it look forward to one thing, leave
the charter and the disk figures out.
[The identity bench](../models/harnessbench/IDENTITY.md)

**Word lists as judges.** *Tried:* refusing a page for certain words. *Result:* they
passed a page that was wrong about the day and refused good ones. *Verdict:* code
checks what has an exact answer. A rubric and a stronger model judge writing.

**The second reboot.** On December 22, 2026 the ghost's identity was started
again, for the second time. The old charter told it to maintain vigilance over a
computer it no longer looks after, and its diary was one paragraph ten times. The
old ghost is archived and nothing was deleted. The garden stayed. The first
reboot was never written down here, which is why this one is.

**The gaps.** *Asked:* does switching the laptop off cost the diary several days?
*Result:* not in the twelve days on record. The longest time between wakings was
23.5 hours. December 15 to 17 had no page although the ghost woke four times each
day: every attempt failed. *Also found:* the installed wake-up task had been
registered before the logon trigger was written, and nothing said so. *Changed:* a
failed page is tried on up to three wakings, a stale registration is reported, and
the site asks for an overdue or interrupted waking. Days away become something that
happened to the ghost. Not yet seen: a real absence of several days.

**Fairness, autonomy, capability.** *Asked:* are the models here told enough to
decide, and allowed to be wrong? *Result:* the caretaker mostly was, the ghost
mostly not. Go refused its pages for rules it was never told, and asked what it
hoped for and liked best without a fact in the question. *Changed:* its pages stand,
with a note under a figure nobody supplied. It sees how its plants, hopes and
guesses have gone. It can hope for the same thing twice, or take the day off. One
bad field no longer voids a caretaker's visit. *Tried first:* an offer to answer
"pass" in the page's prompt. As the last line, two of four small hosted models
answered it on 26 of 36 days. Earlier in the prompt it leaked into the pages. As a
question of its own it was taken on 2 of 63 days. *Expected:* more repeats and
wrong figures.

**Five tokens a second.** *Asked:* is it the long charter? *Result:* partly. Long
prompts take 17 to 23 seconds to read. Heat is the bigger part: the same short
prompt wrote at 15.6 tokens a second cool and 4.5 hot. The processor and the
graphics card are both rated for more than this laptop can cool.

**Weather.** *Tried:* the computer's body changes the garden. *Changed before it
shipped:* "a hot graphics card dries the soil" would have fired nearly every
day, because this card lives at its thermal limit. It now needs to beat its own
usual peak, which it did on 3 of 11 days.

**The interview.** *Built:* saved case files that other models can answer, and a
person who picks a reply without knowing whose it is. *Not yet used.*

**A name and a memory.** *Built:* the caretaker had a notebook that scrolled
away. It now also keeps memories that are read every visit, and the operator can
add or put away any of them. The name Luna belongs to the job. *Not yet known:*
whether it keeps anything worth keeping.

**Errands above the local model's level.** Hiring a caretaker first took over
only judgement and letters. Books, pictures and filing stayed with a 3B model that
had 21 filing proposals and no approvals. *Built:* below 8B parameters the
caretaker picks books and, with separate permission, files loose downloads. *Not
yet measured:* whether it picks better. *Removed the same day:* sending it small
copies of pictures. They are private, and a switch that is off can be turned on.

**The routing menu.** "Local only", "Local with paid assistance", "Hosted first"
and "Whole Ghost cloud" were written when a local model did everything and could
ask for help. With a caretaker hired, two of the four did nothing. *Verdict:* ask
where the ghost runs, show who does each job, and hide a choice with no effect.

**Expandos.** *Verdict:* gone, all 35 of them. They were how pages avoided
deciding what mattered.

**Set aside.** Asking the ghost and the caretaker to guess the same readings, as
a test of embodiment. A direct OpenAI connection. Scoring the caretaker's own
predictions, until it has made some.

**What would prove it wrong:** the caretaker's letters are no more useful than
Go's; it costs more than the cap; or the ghost, freed of work, still recites.

**Caretaker is a job, not a model.** When this house has a machine that can run
something capable, a local model can apply for it.

**The guessing game, removed December 29, 2026.** *Tried:* once a day Go picked a
gauge and the ghost guessed whether it would read more or less next time.
*Result:* it answered "more" 8 times in 8, whichever word came first, and was
right about 3 of the 7 that settled. *Verdict:* it never varied its answer, so it
could not learn. The operator called it a stupid game. Old rows are kept.

**Cases and the hub, built December 29, 2026.** *Tried:* warnings become tickets
that Go opens and closes, and a cloud agent reads and answers them through a
Cloudflare Worker. *First run:* a canary with an empty record made one case and one
pen pal letter, both the ghost's. No verdict yet. What would settle it is whether
anything gets fixed because of a case, and how many cases the agent hands to the
person.

**A profile of each computer, built December 30, 2026.** The agent said cases alone
didn't let it tell broken from unused. *Tried:* Go now sends health, backups and
services, and the agent keeps what the person says a computer is for. *Learned:*
drive health and battery wear need no administrator on Windows (`Get-PhysicalDisk`,
WMI), nor SMART on Linux through udisks. The `smart` sensor had called itself
unavailable since it was written, while the sibling project computer_mummy already
read the full NVMe health log unelevated. That read is now `sensor/nvme.go`. Look in
the operator's other repositories before calling a measurement impossible. The SMART values of a real SATA or NVMe drive under
udisks have not been seen yet: the Pi's memory card has none.

## Open questions

- Can a small model with nothing to do and something of its own say anything
  that is not in its prompt?
- Would a letter with one clear subject ever get a reply?
- Does a restored identity count as the same ghost on a different computer? The
  drill has not been run.
- Is a second machine a sibling with its own diary, or one ghost with two
  bodies? So far: siblings.

## Left with the laptop's user

Offers made and not taken up. None is urgent.

- Lenovo BIOS update; HWiNFO64 for fan readings.
- Remove the stale Bluetooth pairing and old network records; require SMB signing.
- Delete the full clone kept from before the history rewrite.
- `config.json` says a missed problem costs 100 false alarms. That number was
  invented to test the arithmetic.
