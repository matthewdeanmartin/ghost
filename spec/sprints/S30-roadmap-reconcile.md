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
