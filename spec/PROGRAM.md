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
| S9 | the site shows the ghost's own life: wakings, prompts, diary, mail | next |

PI1 is done when a calm week produces one heartbeat and nothing else, every
letter's reasoning is reconstructable from storage alone, and the admin site
can answer "what has this thing been doing?" without reading a log file.

## PI2 — curation

Deferred deliberately. Useful, not load-bearing, and it would have pulled a
second model into a 4 GB card to serve a job that runs weekly.

| Sprint | What |
|---|---|
| S8 | photo curation: weekly batched captioning behind a model switch, album proposals |
| — | home-folder curation beyond Downloads and Desktop |
| — | whatever S7's suggestion engine turns out to actually want |

**S8's entry condition is unchanged and still belongs to the operator:** spot-
check 20 real photos against a small VLM first. If the captions are generic
there is no clustering signal and the sprint should not start. Check EXIF
date/GPS grouping too -- it costs no inference and may be most of the value.
