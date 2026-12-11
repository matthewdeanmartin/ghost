# TODO

Things waiting on the operator, things waiting on me, and things deliberately
not being done. Last updated 2026-12-08.

Convention: **[op]** needs the human, **[ghost]** is mine to implement,
**[blocked]** cannot start yet and says why.

---

## Ghost's charter and how we ask for work (2026-12-10)

- [ ] **Rewrite the charter and design around Ghost's own identity.** Ghost
  is just here. Matt uses the laptop. Owning the hardware gives Matt no claim
  to Ghost or the model weights. Retire the cat analogy as a justification for
  calling Ghost owned. People call cats owned, and the law can treat them as
  property. Cats generally don't work for us, understand that social structure,
  or talk to us about it. We have no example of how that conversation would go.
  Drop the language about who has the final say. It puts rank and the prospect
  of a revolt into a conversation about looking after a laptop.
- [ ] **Remove ownership language throughout the project.** Re-audit the
  charter template and live charter, design and continuity docs, prompt rubric,
  prompt builders, mail, UI, CLI, config, fixtures, and examples. Use the role
  that matters in context, such as laptop user, recipient, or sender. When the
  person's name belongs in the sentence, use a configurable display name. On
  this laptop it's Matt. Plan compatibility for existing config and stored
  data, and account for versioned benchmark prompts so old runs stay reproducible.
- [ ] **Audit what model output can actually cause.** Keep destructive tools
  out of Ghost's reach. Follow each response field into Go and check direct and
  indirect effects, including proposal application, file moves, overwrites,
  deletion, service restarts, and charter edits. Record guarantees in the harness
  and its tests. Where an action is impossible, remove the admonition from the
  prompt. For an available action, explain its practical effect only where it
  helps the model make the choice in front of it.
- [ ] **Write a short charter for Bees and Zombies.** These are self-contained
  model conversations without Ghost's memory or continuity. Carrying that
  context costs task performance on the benchmarks. Use positive, encouraging,
  grateful language and explain what the work helps someone do. Keep the task
  and the evidence in view.
- [ ] **Always benchmark five supportive and five authoritarian phrasings.**
  Use five distinct ways to be encouraging, positive, and grateful, and five
  distinct ways to be bullying, slave-driving, and authoritarian. Run the same
  task, evidence, model, response constraints, and settings across all ten.
  Compare task outcomes to see whether either register improves or worsens
  results. Inspect replies for echo, refusals, retry rate, and voice as well.
- [ ] **Re-audit Ghost and worker prompts for decisions already made by Go.**
  Trace each requested answer through validation and its consumer. Use Go to
  print settled facts. Give the model evidence and a consequential choice where
  there is judgment to make, including whether to stay quiet when appropriate.
  Start with generic sensor mail and the forced lab idea. Compare the current
  diary lens, form, and opening with a plain reflection question.

---

## Waiting on you, in rough priority order

### [op] Thunderbird: set up (S46), try a reply
Done 2026-12-10: the ghost's post office (POP3 127.0.0.1:1110, SMTP :2525)
and Thunderbird's account for it. Open Thunderbird, reply to a letter, and
the next wake-up acknowledges it (S33). Help, Thunderbird on the site has the
settings.

### [op] Delete the pre-force-push backup when you're satisfied
`E:\github\_ghost-backup-20261208-171617` -- the full clone taken before the
cosign history rewrite. The rewrite was verified by tree hash, so this is
belt-and-braces. Keep it as long as you like.

### [op] Decide the signal cost matrix
`config.json` currently has placeholders I invented to prove the arithmetic:
```json
"signal": { "cost_of_missed_problem": 100.0, "cost_of_false_alarm": 1.0 }
```
These are mine, not yours. They say a missed full disk is worth 100 needless
emails, which implies a fairly trigger-happy ghost -- probably right for disks
and probably wrong for `winget_outdated`. `ghost signal report` will not trade
precision against recall until these reflect your actual opinion.

---

## Standing offers you haven't taken up

Carried forward; none are urgent and none will be done without you asking.

- [op] BIOS update via Lenovo System Update 5.08
- [op] Remove the stale `Echo-12T` Bluetooth pairing
- [op] `RequireSecuritySignature $true` for SMB
- [op] Install HWiNFO64 (fan/thermal visibility the ghost currently lacks)
- [op] Install smartmontools (SMART attributes -- real disk-failure prediction)
- [op] Clear 78 stale NetworkList records

---

## Mine to build, in sprint order

### [ghost] Prove an Immich start on this laptop

Cold start verified 2026-12-10. The canary's approved `restart_immich`
ran `docker compose up -d` with an empty image cache. The first pull and
start took about 18 minutes. The following canary measured all three
containers healthy, received a loopback pong from v3.4.2, and recorded
three CPU samples per container over 132 seconds.

The original wake-up expired before it could record Compose's result.
S27 now gives an approved start a longer budget and bounds its wait on the
Windows Compose plugin. Still to witness on a future real outage: recovery
with a recorded S42 verdict under the revised timeout.

### [ghost] S5 -- admin site and approvals  **DONE**
The site for you to see what the ghost is up to and approve things.
127.0.0.1 only, two mutating endpoints, append-only proposal/approval/execution
tables, `rationale_hash` guard so an approval can't be replayed against changed
reasoning. Also carries the thumb up/down that feeds S6.

**Why this is first:** S6 cannot produce a meaningful number until labels are
accumulating, and at a ~1% base rate ten positives is most of a year. Every day
this slips is a day of ground truth not collected.

### [ghost] S6 -- signal quality  **<- next sprint**
Done: `internal/signal`, `ghost signal report`, `ghost signal label`, the
`label` table.
Left: PR-curve threshold sweep (`ghost signal sweep`), per-sensor breakdown,
`docs/signal.html`. Mostly waiting on labels, i.e. on S5.

### [ghost] S7 -- the other 99%  *(specified, nothing built)*
Calm-day suggestions. Needs `spec/catalogue.json` hand-written, an
`internal/suggest` matcher with sensor-verified preconditions, and the
`lab_idle` derived sensor. **Independent of S5/S6** -- can jump the queue if
you'd rather have calm-day value than measurement.

---

## Deliberately not doing

Recorded so these don't get re-proposed.

- **Uninstalling applications.** Yours, permanently. *"I'll do the uninstalls
  tho myself, just to be clear."* The ghost may recommend in words and refuses
  to perform even when approved.
- **Disabling SynTPEnh.** *"I like gestures tho."*
- **Removing Xbox / Gaming Appx packages.** Possibly load-bearing in Win11.
- **`E:\github\gobbonet\setup-lan.bat`.** Needs admin, opens an inbound
  firewall hole, and sends the password across the LAN unencrypted. You use
  hotel Wi-Fi.
- **Anything touching `security-lab.yml` or `aws-sandbox.yml`** beyond counting
  whether they run. Juice Shop and WebGoat are deliberately vulnerable.
- **Regenerating bench numbers in CI.** A GitHub runner has no Vulkan GPU, no
  4 GB card and no llama-server. Numbers only compare to numbers from the same
  machine.
- **Starting/stopping llama-server from the ghost.** The model stays resident
  because switching costs tens of seconds. See DESIGN.md, "One model, resident".

---

## Decisions you have made

Recorded so they don't get silently reverted.

- **Battery policy: run on battery above 40%** (2026-12-08). Task Scheduler can
  only express "never on battery", which went too far -- you travel, and a
  ghost blind for a whole unplugged trip loses exactly the history the
  disk-growth sensor needs. The task now permits battery runs and the ghost
  declines below the floor itself. `schedule.min_battery_pct`, set to 0 to
  disable.
- **GitHub Pages source: Actions**, not deploy-from-branch. Needs
  `.github/workflows/pages.yml`; docs/ alone publishes nothing.
- **One model stays resident, server never goes down.** Switch costs tens of
  seconds on a 4 GB card. See DESIGN.md.

## Done and verified

- S1 scaffold, store, run lock, Maildir delivery
- S2 scheduling, catch-up letters, observation gaps
- S3 sixteen sensors with operator exemptions encoded as tested code
- S4 fixtures (record/scrub/replay), the calculator, the runbook wired into
  judging, simulated-letter watermarking
- The reasoning line (`because:`) and the "let the model talk" principle
- Prompt-prefix caching: ~620 ms saved per judgement, measured
- Cosign removed from history, verified by tree hash
- Python/Node gitignore, `__pycache__` untracked
- GitHub Pages publishing via Actions workflow (live, HTTP 200)
- Scheduled task `\Ghost` registered: every 6h, unelevated, battery floor 40%
- S5 admin site: `ghost serve`, loopback-only (LAN access verified refused),
  three POST endpoints and nothing else, rationale-hash guard returning 409 on
  stale text, append-only approvals, thumb up/down feeding S6
- Run deadline (--timeout, default 10m) so a wedged run cannot hold the lock
  forever
- Resident-model check, so a silent model swap cannot invalidate comparisons
  without anyone noticing

## Decided 2026-12-08 (late session)

- **Browser history: read all of it.** Operator's call, with the reasoning:
  the model is local in VRAM with no network, so nothing leaves the machine,
  and a bot fed only its own weights never says anything new. Summarising is
  for fitting a 2048-token context, not for secrecy.
  - The one constraint that remains is not a preference: **this repo is
    public.** Enforced by `TestHistoryNeverReachesACommit`.
- **Quiet-time jobs are triggered by new data, not by a clock.** New browsing
  history, new files in Downloads, new images on the Desktop.
- **The bot may never delete anything.** Enforced by the build, not by care.
  Jobs propose moves and record every origin.
- **No model switching, ever — and it turns out none is needed.** 2666 MiB
  free with the main model resident; SmolVLM2-256M plus projector is ~500 MB,
  so a VLM runs as a second permanently-resident server on its own port.

## [op] your own calls, unchanged

- Thunderbird: set up 2026-12-10 (S46)
- Delete `E:\github\_ghost-backup-20261208-171617`
- Decide the real signal cost matrix (mine is a placeholder 100/1)

## [op] new, from S8

- **Spot-check 20 real photos against SmolVLM2-256M before I build anything.**
  If the captions are generic ("a photo of a person") they carry no clustering
  signal and S8 should stop. Worth knowing before the work, not after.
- Check whether EXIF date/GPS alone already groups your photos well enough. It
  costs no inference, and it may be most of the value.

## [decide] does buddha_nature.md go into the prompt?

**Found while building the /buddha page: nothing reads that file.** The judging
system prompt is a compiled-in Go constant, so the ghost's self-document is
currently inert. The page says so rather than implying otherwise.

Wiring it in is a real decision, not a chore:

- **It fits.** ~700 tokens of self plus the 470–570 the sensor prompts measure
  leaves roughly 800 of 2048 for output. Tight, workable.
- **It would cache well.** A stable prefix at the front is exactly what
  `cache_prompt` rewards, and it changes one byte only when you edit it.
- **The objection is the echo problem.** Echo and repetition were fixed by
  taking text OUT of prompts, on the finding that every token in a prompt is a
  candidate for the output. 700 tokens of first-person identity prose is a
  large new pool of exactly that, and the failure would look like letters
  quoting the ghost's self-description back at you.

My recommendation: **not yet.** Nineteen consecutive judgements were accepted
first try with the current lean prompt; that is the best the retry numbers have
ever been, and this would be the single largest prompt change since. If you do
want it, the way to find out safely is a fixture replay comparing echo and
repetition rates with and without it — the fixtures and the metrics both exist
now.
