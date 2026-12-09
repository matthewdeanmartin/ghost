# S7 — The other 99%

**Goal:** make the ghost worth having on the days when nothing is wrong.

**Done when:** a calm-day letter tells the operator something they did not know
about their own machine or lab — a service installed and never used, a capability
the hardware has and nothing is exercising, a sensible next thing to run.

**Depends on:** S3 (sensors), S4 (the runbook). Benefits from S6 (so
suggestions can be judged too, not just alerts).

---

## 1. Why this is the main event, not a nicety

The operator's point:

> "We should have some tasks for the other 99%. The bot should suggest things
> that the Lenovo can do, how to get more use out of the current home lab
> candidates for what to install, upgrades. I think if the bot is given a
> choice, 'do we need to freak out over a stat or is everything fine and we need
> to recommend installing a new docker container' then the bot has something
> more than '50%, should we freak out?'"

Two distinct arguments here, and the second is the stronger one.

**The obvious argument:** a monitor that only speaks when something is wrong is
silent 99% of the time, and a channel that is silent for weeks is a channel
nobody checks. By the time it does speak, the letter goes unread.

**The deeper argument, which is about model capability:** asking a 2B model
*"is 50% bad?"* is asking for a numeric judgement it is measurably poor at
(`FINDINGS.md` §1) and which it inflates when asked to grade (S3 §8.1). Asking
it *"given that everything is fine, which of these three suggestions fits?"* is
a **discrimination among labelled options** — which the same model does
correctly, demonstrably: on the first live run with the runbook wired in, it
chose `describe_only`, `mention`, `mention_reboot` and `list_upgrades`, all
four correct, in the same run where it got the severity grading wrong.

So the calm path is not a consolation prize for quiet days. **It is the task
shape the model is actually good at**, and giving it a real choice to make is
what turns a bad numeric judge into a competent runbook reader.

---

## 2. The stance already exists

S4 built `runbook.StanceCalm`, and the wildcard runbook entry already offers:

```json
{"id": "note_quiet",   "kind": "say",     "describe": "state briefly that this sensor read clean"},
{"id": "suggest_use",  "kind": "propose", "action": "suggest_lab_use",
 "describe": "point out something the machine or lab could be doing and is not"}
```

What is missing is anything behind `suggest_lab_use` and
`suggest_lab_addition`. This sprint fills them in.

---

## 3. The catalogue: what the ghost is allowed to suggest

Suggestions must come from a **curated, in-repo catalogue**, not from the
model's memory. Two reasons, and the first is about correctness:

**A 2B model's recall of software is bad and confidently wrong.** It will
recommend projects that do not exist, conflate two tools, and invent version
numbers. A catalogue means every suggestion names something real.

**It keeps suggestions auditable.** `suggestion_id` is a identifier that can be
counted, labelled and evaluated (S6). "The ghost suggested something" is prose.

### `spec/catalogue.json`

```json
{
  "entries": [
    {
      "id": "paperless_ngx",
      "name": "Paperless-ngx",
      "what": "scans and indexes documents, full-text searchable",
      "needs": {"ram_gb": 2, "disk_gb": 10, "docker": true},
      "fits_because": ["has_docker", "has_spare_disk"],
      "why_bother": "the laptop already runs the lab; documents are the one
                     thing a home server is unambiguously good at"
    }
  ]
}
```

`fits_because` names **machine facts the sensors can verify**. The ghost may
only suggest an entry whose preconditions the sensors actually confirm:
suggesting a 2 GB service on a machine with 400 MB free is worse than silence.
That check is Go's, not the model's — same rule as everywhere else.

### Seeding it

The catalogue is written by hand, from what the lab already is. Candidates
worth considering, given the existing stacks (`data-lab`, `dev-mirrors`,
`git-ci`, `offline-knowledge`): a metrics/dashboard stack to make the other
sensors visible, a document indexer, a local package mirror to make the
`winget_outdated` finding actionable offline, a backup target.

**Do not have the model generate the catalogue.** Entries are reviewed like
code, because each one is a thing the ghost will advocate on a real machine.

---

## 4. The "idle service" detector

The most valuable calm-day observation is about what the operator *already
installed and stopped using*. That is derivable from data the ghost already has:

- `docker_state` over time → a stack that has not been `running` for 30 days
- `lab_drift` → a compose file edited and never applied
- `disk` → a volume holding a large unused dataset

This is a **derived sensor** in the `disk_growth` mould: no OS call, just a
query over `reading` history. Call it `lab_idle`.

Honesty requirement: a stopped stack **is not a fault**. The right phrasing is
*"offline-knowledge has not run since 8 November; is it still wanted?"*, not
*"offline-knowledge is down."* The sensor's severity stays `info` forever. An
`idle_stack` entry at `StanceCalm` is the only place it appears.

---

## 5. Suggestion fatigue is the same disease as alert fatigue

A ghost that suggests something every six hours is as ignorable as one that
warns every six hours. S6's statistics apply directly, and the labels are the
same mechanism.

Rules:

- **At most one suggestion per letter**, chosen by Go, not by the model.
- **A suggestion is not repeated** until it is accepted, declined, or 90 days
  pass. A `suggestion` table records what was suggested and when.
- **A declined suggestion is never raised again.** `label.mattered = 0` on a
  suggestion means "stop telling me this", and the ghost must honour it
  permanently. This is the one place a single label is enough to change
  behaviour, because the alternative is nagging — and nagging is the specific
  failure the `D:` dead-volume fix (S3 §8.6) already established as worse than
  silence.
- **Suggestions are rate-limited independently of alerts**, so a busy week of
  real problems does not also bring a week of ideas.

Track suggestion precision separately in S6: *"of the things the ghost
suggested, how many did you want?"* is a different and more forgiving question
than alert precision, and pooling them would hide both.

---

## 6. What this sprint builds

- [ ] `spec/catalogue.json`, hand-written, with preconditions the sensors verify
- [ ] `internal/suggest` — matches catalogue entries against current readings,
      filters by verified preconditions, picks at most one
- [ ] `lab_idle` derived sensor — stacks not running for N days, compose files
      edited and never applied
- [ ] `suggestion` table: what was suggested, when, and the operator's verdict
- [ ] the `calm` runbook entries wired to real suggestion ids
- [ ] rate limiting: one suggestion per letter, no repeat within 90 days, never
      after a decline
- [ ] a calm-day letter template that is short and does not pad — a quiet day
      should produce a SHORT letter, not an essay about nothing
- [ ] suggestion precision tracked separately from alert precision in S6

## 7. Definition of done

- [ ] a run with nothing wrong produces a letter containing exactly one
      suggestion, naming a real catalogue entry
- [ ] a suggestion whose preconditions the sensors do not confirm is never made,
      proven by a test with a nearly-full disk
- [ ] declining a suggestion prevents it recurring, proven by a test
- [ ] no suggestion repeats within 90 days
- [ ] an all-quiet letter is under 150 words
- [ ] the model never invents a service name: every suggestion traces to a
      catalogue id, asserted by a test
- [ ] `lab_idle` describes a stopped stack as a question, never as a fault

## 8. Out of scope

Installing anything — every suggestion is a proposal at most, and the operator
installs. Fetching the catalogue from the internet (the model has no network, and
neither should this). Personalised recommendations from usage patterns. Any
suggestion involving the deliberately-vulnerable lab stacks.

## Status after this session

**Done:**
- `internal/quiet` framework. Jobs declare what NEW DATA wakes them, not a
  schedule; a job that cannot say what wakes it fails a test.
- `TestNothingInThisPackageCanDelete` — the operator's "obv the bot would not
  be allowed to delete anything", enforced by the build rather than by care.
  Verified in both directions: it catches `os.Remove`, and it ignores prose
  that merely mentions it.
- `internal/quiet/inbox.go` — topical arrangement of Downloads and Desktop.
  Proposes moves, never performs them; records every origin so the whole
  arrangement reverses exactly; skips partial downloads; refuses to create a
  folder for a single file, which is how a tidy-up becomes a worse mess.
- `sensor.Process` — names and instance counts, never command lines. Not a
  privacy rule: a command line carries API tokens, adds nothing the catalogue
  can use, and would put a live credential in the database and in a model
  prompt for zero benefit.
- `sensor.Browser` — Firefox novelty, by the operator's explicit decision and
  reasoning: the model is local, in VRAM, with no network, and a model fed only
  its own weights "will never say anything new or interesting". Measured live:
  20,418 places, 38,939 visits, 985 visits in the window, 10 genuinely new
  hosts, 1.6 KB payload.
- `spec/catalogue.json` — 8 candidates, each with preconditions about THIS
  machine. Data, not model output: a 2B model asked what to self-host produces
  the same plausible unanchored list every time, which is the toilet-bowl
  problem restated.
- `TestHistoryNeverReachesACommit` — the one constraint that survived the
  decision to read everything, and it is not a preference: this repo is PUBLIC.
  Shape-based rather than a domain list, because a list of forbidden domains
  would have to be committed in order to work.

**Corrections made during the work:**
- `browser_novelty` was first judged like any other sensor, and the model wrote
  "New hosts appeared in the measurement window compared to the baseline" — a
  restatement of the schema, naming nothing, suggesting nothing. The prompt was
  not the problem; the ARCHITECTURE was. Browsing novelty is input to a
  suggestion, not a fault to report. Both new sensors are now recorded and
  never judged, and generate zero findings.
- The first live read reported `127.0.0.1` as the top new host with 28 visits:
  the ghost's own admin site, built an hour earlier. A watchdog counting its
  own UI as evidence of the operator's curiosity is a feedback loop, and it
  would have crowded the real signal out of a 10-entry list. Loopback and
  RFC1918 are now filtered.

**Still to do:**
- Wire `quiet.Registry` into the calm-run path, so a calm day actually RUNS a
  job rather than merely being eligible to.
- Suggestion persistence and the 30-day cooldown. The cooldown logic exists;
  nothing writes the history it reads, so every suggestion is currently "new".
- `lab_idle` derived sensor.
