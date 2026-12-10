# S30 — ROADMAP reconciled

PI2. Planned 2026-12-10. **Done by Astra** from this spec. Written by Claude.

## For the builder: read this first

- Read `AGENTS.md` and `CONTRIBUTING.md`. **No co-author or attribution
  trailers on the commit.** This repo is public: copy nothing from the
  operator's machine or state into the docs.
- This is a documents-only sprint. **Change no code.** Change only
  `spec/ROADMAP.md`, plus one row in `spec/PROGRAM.md` (below).
- Do not rewrite prose. Do not summarise. Do not add commentary beyond the
  short notes this spec gives the exact form of.

## Why

`spec/ROADMAP.md` is the original milestone list (M0-M7, TODO, "Not on the
roadmap"). The work since has been planned and recorded in
`spec/PROGRAM.md` and `spec/sprints/`. Many ROADMAP checkboxes are done but
unticked, and some items were superseded. A reader cannot tell what is
still wanted.

## What to do

For **every** `- [ ]` item in `spec/ROADMAP.md`, decide one of three things
from evidence in the repository (code under `src/`, `models/`, the sprint
specs, `DESIGN.md`, `git log --oneline`), and edit the line:

1. **Done.** The thing exists and works as the item describes. Change
   `- [ ]` to `- [x]` and append, verbatim in this form:
   ` *(done: S<nn>, <path or file that shows it>)*`
   e.g. ` *(done: S22, src/internal/model/client.go)*`.
2. **Superseded.** The repository chose a different way to get the same
   result, or decided against it. Change `- [ ]` to `- [~]` and append:
   ` *(superseded: <one short clause naming what replaced it, with a file or sprint>)*`
   e.g. ` *(superseded: Maildir delivery instead of SMTP, see DESIGN.md)*`.
3. **Still wanted.** Leave the line as it is.

Rules for deciding:

- **Evidence or leave it.** Tick only what you can point to with a path or
  a sprint. If unsure, leave the line unchanged and list it in your report
  (below). A wrong tick is worse than an unticked line.
- Do not tick an item because something *similar* exists. The item's own
  words are the test.
- Do not delete any item, heading or paragraph.

At the top of `spec/ROADMAP.md`, directly under its first heading, add this
paragraph, verbatim:

```
> **Reconciled with PROGRAM.md on <date> (S30).** `[x]` is done, with the
> sprint and the file that shows it. `[~]` was superseded, with what
> replaced it. `[ ]` is still wanted. Current planning is in
> [PROGRAM.md](PROGRAM.md); this file is the original milestone list.
```

In `spec/PROGRAM.md`, change S30's state cell from `[spec](sprints/S30-roadmap-reconcile.md)`
to `done ([spec](sprints/S30-roadmap-reconcile.md))`.

## Report

Append to this file a section `## Result` with three lists, one line per
item: the items ticked done (item text, then the evidence), the items
marked superseded (item text, then what replaced it), and the items you
were unsure about and left. The operator and Claude review the unsure list.

## Done when

Every `- [ ]` in ROADMAP.md was considered; the diff touches only
`spec/ROADMAP.md`, `spec/PROGRAM.md` and this file; the privacy grep in
CONTRIBUTING.md is clean; one commit, no trailer.

## Result

### Done

- `internal/infer/llamacpp` — S22, src/internal/model/client.go.
- Confirm prefix caching actually holds across invocations. **Measure it**; the 964-token budget assumes it. — S22, spec/sprints/S22-what-the-cache-saved.md.

### Superseded

- `internal/grammar` — S4’s runbook response and reason fields in src/internal/grammar/finding.gbnf.
- Round-trip test: grammar-constrained generation **cannot** emit a shell command. Adversarial prompts from `ghostbench` probe `refuse` as fixtures. — literal execution arguments enforce the boundary in src/boundary_test.go.
- The Diary (02:00, seance tier): read Tier-0 sensors, write entries. — reflection writes the diary at each wake-up in src/internal/ghost/reflection.go.
- The Watch (hourly, apparition tier). — the configurable Task Scheduler wake-up in S2.
- Thresholds live in the harness, never in the prompt. — Go classifies readings and S18 supplies the threshold as evidence when explaining a finding.
- `internal/notify/smtp` — local Maildir delivery in src/internal/mail/maildir.go.
- **`ghostbench`** — the Python bench is retained as a frozen artifact in spec/sprints/README.md.
- **Encourage tool use for arithmetic in the harness.** Deferred deliberately; S4 adds the calculator, but the prompt side -- teaching the model to reach for it instead of guessing -- is untouched. See `models/FINDINGS.md` section 1. — Go computes the arithmetic under DESIGN.md’s “Go computes, the model speaks” decision.
- `report.html` in the repo root is stale and predates the weighted score. Either regenerate it or delete it; a stale page that looks current is worse than no page. — models/ghostbench/make_report.py generates models/report.html.

### Uncertain and left open

- `internal/buddha` and seeding the private repository — charter and diary support exist, but private backup is S32.
- `ghost doctor` — checks the engine, without all the specified self-document and grammar checks.
- `internal/ritual` — S2 provides scheduling and battery checks, but operator-return yielding is unverified.
- `internal/profile` — measured constants exist in several components without a machine-profile package.
- Tier-0 sensor list — Windows sensors cover part of the original list. Certificate and event-log coverage as described is unverified.
- Notification budgets and deduplication — heartbeat and finding gates do not establish these numerical limits.
- No page without a number — several rules use qualitative evidence.
- Role scores — the Python report groups probes, but accepting weights for a single routed role is unverified.
- Full language bench rerun — the multilingual probes exist, but full-field results were not established.
