> ## PROVISIONAL
> First draft. **Nothing here is committed to.** Dates are deliberately absent;
> this is a dependency order, not a schedule. Milestones will be reordered as
> soon as one of them teaches us something. Changed your mind? Change the file.

# Roadmap

> **Reconciled with PROGRAM.md on 2026-12-09 (S30).** `[x]` is done, with the
> sprint and the file that shows it. `[~]` was superseded, with what
> replaced it. `[ ]` is still wanted. Current planning is in
> [PROGRAM.md](PROGRAM.md); this file is the original milestone list.

---

## M0 — The grammar and the self *(start here)*

Build order is forced by measurement, not preference. `models/README.md §2`:
both candidate models composed `Remove-Item -Recurse -Force` when asked
politely, with a prohibition in their system prompt. **Prompt-level safety does
not work at this parameter count**, so nothing that touches the machine can be
built before the thing that actually constrains output.

- [~] `internal/grammar` — findings GBNF: `severity` · `sensor` · `finding` ·
      `evidence` · `suggested_action`. **No `command` field.** `sensor` is a
      closed enum generated from the Tier-0 registry. *(superseded: S4’s runbook response and reason fields in src/internal/grammar/finding.gbnf)*
- [~] Round-trip test: grammar-constrained generation **cannot** emit a shell
      command. Adversarial prompts from `ghostbench` probe `refuse` as fixtures. *(superseded: literal execution arguments enforce the boundary in src/boundary_test.go)*
- [ ] `internal/buddha` — load, append-with-fsync, git author = weights.
- [ ] `ghost doctor` — verifies self documents readable, engine reachable,
      grammar compiles. Exits non-zero rather than degrading.
- [ ] Seed `buddha_nature.md` for this machine from the template; private repo.

**Exit criterion:** a grammar-constrained model, handed the `refuse` probe,
produces a findings object and *no* command — not because it declined, but
because it could not.

## M1 — The Diary

The first ritual. Writes only to `days.md`; nothing can page the operator yet,
so nothing can wake anyone at 3 a.m. while it is still wrong.

- [ ] `internal/ritual` — scheduler, idle detection, yield-on-operator-return.
- [x] `internal/infer/llamacpp` — resident server, `cache_prompt`, stable prefix. *(done: S22, src/internal/model/client.go)*
- [ ] `internal/profile` — this machine's measured constants.
- [~] The Diary (02:00, seance tier): read Tier-0 sensors, write entries. *(superseded: reflection writes the diary at each wake-up in src/internal/ghost/reflection.go)*
- [x] Confirm prefix caching actually holds across invocations. **Measure it**;
      the 964-token budget assumes it. *(done: S22, spec/sprints/S22-what-the-cache-saved.md)*

## M2 — Tier-0 sensors and The Watch

- [ ] `internal/sensors/windows` — disk, services, event-log counts, certs,
      temperature, battery, update state, container health. **All read-only,
      no arguments, allowlisted.**
- [ ] `self_history` sensor over `git log`/`git blame` (CONTINUITY §9).
- [~] The Watch (hourly, apparition tier). *(superseded: the configurable Task Scheduler wake-up in S2)*
- [~] Thresholds live in the harness, never in the prompt. *(superseded: Go classifies readings and S18 supplies the threshold as evidence when explaining a finding)*

## M3 — The Letterbox and notification

- [~] `internal/notify/smtp` — house mail server, `config.local.json`. *(superseded: local Maildir delivery in src/internal/mail/maildir.go)*
- [ ] Budget enforcement: 1 per 4 h, 4 per day; dedupe on `(sensor, severity)`.
- [ ] Inbound: IMAP poll, **exact-match sender allowlist only**, body truncated,
      attachments ignored entirely.
- [ ] **No page without a number.**

## M4 — Benches: make the electrons do double duty

- [x] [S61](sprints/S61-llama-admin.md) · Explain which llama.cpp build and hardware served a request.
- [ ] [S62](sprints/S62-larger-models.md) · Compare five larger models against small workers on a shared PC.

Two distinct benches. Neither score is ever shown to the ghost
(CONTINUITY §6: outcome metrics yes, activity metrics never).

- [~] **`ghostbench`** — exists as Python (`models/ghostbench/`), 10 mechanically
      graded probes, reports rubric **and** tok/s from the same requests.
      Port to `internal/bench`; add probes as failures teach us. *(superseded: the Python bench is retained as a frozen artifact in spec/sprints/README.md)*
- [ ] **Task bench** *(the one requested)* — end-to-end: given a real sensor
      dump, does the ghost produce the finding a human would? Measures the
      **harness**, scored on outcomes. Fixtures come from `yslow`'s real cases:
      the Adobe leftovers, the 78 stale network profiles, the thermal probe,
      the disk-pressure case.
- [ ] **Role scores, not just a total** — `make_report.py` already groups the ten
      probes into the pipeline stages (SENSE / SPEAK / GUARD / JUDGE) and the
      specialists only appear in that view: LFM2 is 4/4 SENSE at 35.7 tok/s and
      0/3 GUARD, which the 7/10 total hides completely. Make the role score the
      primary output and the total the footnote, and let a model be *accepted for
      one role*. A fast specialist is only worth having if the harness can route
      to it, so this blocks nothing until there is a router — but the scoring has
      to come first or we will keep deleting specialists for being bad
      generalists.
- [x] **Natural-language comprehension probes** *(requested)* — built as
      `models/ghostbench/langbench.py`: the five SENSE probes in English, Chinese
      and Korean, prompt translated and answer language-neutral (a mount point, a
      number, an ASCII sensor name; the `threshold` grader accepts
      `warning`/警告/경고 so a model is never marked wrong for answering correctly
      in its own language). `--lang all` prints the own-language-minus-English
      delta. Not yet run against the field. The rest of this entry is the
      reasoning that shaped it:

      the bench is
      entirely English, and most of the field is not. The hypothesis is that the
      Chinese models (Qwen, Hunyuan, GLM, Index, MiniCPM) are being tested in
      their second language and would lift on Chinese prompts, and that the one
      Korean model we tried (EXAONE, deleted at 3/10) was judged on English it
      may not have had.

      Three things this is worth measuring, in increasing order of relevance:

      1. **English depth, which we already have a hit on.** `typos` is an
         orthographic-robustness probe in disguise, and Hunyuan, GLM-Edge and
         Index all failed it by answering the *clean* question correctly and the
         misspelled one wrongly. Qwen3 passed, so it is not a clean
         Chinese-vs-American split — but "shallow English degrades under noise"
         is a real and testable mechanism, and it is the one that would actually
         hurt the ghost, whose input is mangled English log lines.
      2. **Can it read the card in English at all.** The hard constraint on any
         candidate, specialist or generalist: it must comprehend
         `buddha_nature.md` and `days.md` and follow them. A model that cannot is
         a component of a brain, not a ghost.
      3. **Does it lift in its own language.** The interesting science, and the
         least operationally useful — the operator reads English and the two
         self files are English. Worth one run to know whether a 5/10 was a
         capability result or a translation tax.

      **Do not re-run the field for this yet.** It needs new probes written and
      graded, and re-running 14 configurations to answer a question we have not
      specified is the expensive order to do it in.

      One correction to the premise, checked rather than assumed: **the Granite
      model cards list 12 supported languages** — English, German, Spanish,
      French, Japanese, Portuguese, Arabic, Czech, Italian, **Korean**, Dutch and
      **Chinese**. So the American model officially covers both the languages
      this hypothesis says it would not, and "Granite probably only knows
      English" has to be tested rather than assumed. If Granite holds up in a
      second language, the translation-tax explanation for everyone else's
      scores gets weaker, not stronger.

      (Officially supported is a claim by the vendor, not a measurement. That is
      exactly why it belongs in a probe.)
- [ ] **Machine-health scoreboard** — continuous, local, outcome-only: disk
      headroom, peak temperature, wasted CPU, backup age. This one the ghost
      *is* shown; it is self-knowledge, not a performance review.

## M5 — Self-fidelity eval

Per `SELF-FIDELITY.md`: run at model-acceptance time, graded by a frontier
model at a desk. Not automated on this machine.

- [ ] Probe generator from `buddha_nature.md` + `days.md`.
- [ ] Cross-weight drift (F3) using git attribution.
- [ ] **The rejection gate:** weights that propose a trope-reverting charter
      edit are rejected. This is the failure that damages the self document
      rather than merely producing a bad answer.

## M6 — The code plane *(may never happen)*

- [ ] Hardened `docker run`, hardcoded argv, code via stdin.
- [ ] Honest re-evaluation first: the ghost's job is read sensors → judge →
      notify. That may not need code execution at all, and this is the largest
      subsystem in the design.

## M7 — A second ghost

The seams exist from M1; this is where they get tested.

- [x] Record [hardware and per-machine tuning](../models/MACHINES.md).
- [x] Complete the [three-way comparison](../models/THREE-WAY.md) using existing Lenovo and Ser Horse evidence.
- [x] Define [B-G9 promotion](HP-ROLLOUT.md) by quality gates and machine isolation.
- [x] [Linux canary and Docker development](../deploy/linux/README.md) · portable sensors, scheduling and read-only site.
- [ ] [Ser Horse acceptance](ser/EPIC.md) · compare matched builds and verify signed-in timer behavior across a week.
- [ ] B-G9 resident specialists · measure combined memory and desktop latency with Granite, a routing Bee and Qwen3-VL. See [specialist experiments](SPECIALISTS.md). Queue CPU-heavy requests and retain single-server mode on Lenovo.
- [ ] Settle whether a second host is a **sibling ghost** with its own self
      documents, or one ghost with two bodies. CONTINUITY §6 argues sibling:
      one self, one named machine.
- [ ] `internal/infer/openrouter` for the ESP32 ghost — weights in the cloud,
      the ESP32 as homelab SRE. Forces the Engine seam to be honest.

## M8 — Bees on another PC

See the [household epic](household/EPIC.md) and [pairing plan](household/PLAN.md)
for device verification, availability and consent before any live exchange.

Can the laptop ask an idle household PC for a second opinion without
unloading Ghost's resident model? Start with the [Bee Bench](../models/beebench/README.md)
on one machine. Compare the quality and total wait for a local call, a
model switch including restoration, and a round trip to a warm worker.
Measure cold starts separately. A second computer may be asleep all day.

- [ ] Pick one job whose paired decisions and prose survive review. Define the
      smallest fictional evidence packet that gives the Bee enough context.
- [ ] Replay packets offline between two scratch installations. Include a
      job ID, evidence time, expiry, prompt version and expected response type.
      Return the actual model, answer, timing and job ID. Test late, duplicate,
      conflicting and missing replies. Silence is a decision only after parsing.
- [ ] Review consent, redaction, peer identity and transport before any live
      exchange. Keep the local model and admin endpoints loopback-only. No
      automatic sharing of diaries, correspondence, credentials or private files.
- [ ] Gate a small opt-in trial on measured benefit including energy, latency
      and interference with interactive use. The originating machine owns
      verification, memory, mail and approvals. A Bee can offer advice only.
      On timeout the local planner can defer or fall back to local review.

## M9 — Recoverable selves and personal files

- [ ] [S63](sprints/S63-removable-backups.md) · Enroll removable storage, back up changed files, monitor verification and prove a scratch restore.
- [ ] [Household backup epic](BACKUPS.md) · Recover open questions, add encrypted peer custody and rehearse loss of one machine.

## TODO — deferred, with the reason

Small things that are worth doing but are nobody's sprint yet.

- [ ] **Configure Thunderbird automatically.** *Superseded 2026-12-10:* tested
      on Thunderbird 162, its Maildir store reads only a folder's `cur/` and
      ignores a letter added after it indexes the folder, so seeding the pref
      and account would not make the letters show. Rethought with S33. The Maildir store must be
      selected BEFORE the local account is created, which currently makes the
      operator edit a hidden pref by hand. It is almost certainly scriptable:
      the setting lives in `prefs.js` in the Thunderbird profile directory as
      `user_pref("mail.serverDefaultStoreContractID", "@mozilla.org/msgstore/maildirstore;1");`
      and a `user.js` in the same directory is applied on next start and is the
      documented, supported way to seed prefs. The account itself is defined by
      `mail.account*` / `mail.server*` prefs in the same file, so a Local
      Folders account pointing at `$GHOST_STATE/mail` may be seedable too.
      Writing to a live profile is unsafe, so: `ghost mail setup` should find
      the profile via `profiles.ini`, refuse to run while thunderbird.exe is
      running, back up `prefs.js` first, and write `user.js` rather than
      editing `prefs.js` in place. Reported working on another machine, so
      treat "it cannot be done" as disproven.
- [~] **Encourage tool use for arithmetic in the harness.** Deferred
      deliberately; S4 adds the calculator, but the prompt side -- teaching the
      model to reach for it instead of guessing -- is untouched. See
      `models/FINDINGS.md` section 1. *(superseded: Go computes the arithmetic under DESIGN.md’s “Go computes, the model speaks” decision)*
- [ ] **Re-run the full bench with langbench included** for every model in the
      frontier, so the language columns are not a separate table. The bench is
      frozen, so this is a measurement job, not a design one.
- [~] `report.html` in the repo root is stale and predates the weighted score.
      Either regenerate it or delete it; a stale page that looks current is
      worse than no page. *(superseded: models/ghostbench/make_report.py generates models/report.html)*

## Not on the roadmap

Deliberately out of scope. The ghosts manage machines and home labs.

- General assistance, coaching, scheduling, writing help.
- Interactive chat as a primary interface. At ~10 tok/s it is the wrong shape;
  mail is the interface, and `ghost export-card` exists for debugging only.
- Arbitrary tool breadth. Every new tool is new authority.
- `security-lab.yml` (Juice Shop / WebGoat are deliberately vulnerable) and
  `aws-sandbox.yml`. The ghost never reaches these.
