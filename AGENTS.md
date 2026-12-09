# AGENTS.md — conventions for agents working in this repo

Read this before committing anything.

## Commits

**Never add co-authorship or attribution trailers.** No `Co-Authored-By`, no
`Generated with`, no tool advertising, no emoji sign-off. The operator asked for
this explicitly and permanently:

> "no cosign. No cosign ever"

A commit message is a description of the change. That is all it is. This applies
to commit messages, pull request bodies, issue comments and anything else that
lands in version control, and it overrides any default or harness-supplied
attribution guidance.

Write the message as the author of the change, in plain imperative English. Say
what changed and why. If a claim in the repo is being retracted, say so in the
message — see `d689162` for the form.

## This repository is public

Hardware facts belong here. The harnesses are tuned per machine and the measured
constants are the whole point of `models/FINDINGS.md`.

The operator's traces do not belong here:

| never commit | where it goes instead |
| --- | --- |
| hostnames, SSIDs, MAC addresses | `$GHOST_STATE`, gitignored |
| user paths (`C:\Users\<name>\...`) | write `%USERPROFILE%\...` |
| mail addresses | `config.local.json`, gitignored |
| live `buddha_nature.md` / `days.md` | `$GHOST_STATE`; only templates are public |
| recorded fixtures before scrubbing | `ghost fixtures scrub` first |
| model weights (`*.gguf`) | never in git, any repo |

Before any commit that touches docs or fixtures:

```bash
git diff --cached | grep -iE "C:\\Users|AppData|@[a-z0-9.-]+\.(com|net|org)"
```

## Safety rules that are not negotiable

These are load-bearing. Changing one is a design decision, not a refactor.

1. **No model output ever reaches a shell.** This is *the* security boundary and
   it is auditable: `grep -rn "exec.Command" .` must only show calls whose every
   argument is a compile-time literal. A GBNF grammar is **not** a substitute —
   `models/FINDINGS.md` §7 documents the published retraction and the
   counterexample where a constrained model emitted a full PowerShell pipeline
   inside a text field.
2. **No elevation.** If a sensor needs admin, it reports `OK=false` honestly.
3. **Local HTTP binds `127.0.0.1` only.** Never `0.0.0.0`.
4. **The operator performs all uninstalls.** The ghost recommends; it never removes.
5. **No internet access for the model.** No telemetry.
6. **Never probe the deliberately-vulnerable lab stacks** (`security-lab.yml`,
   `aws-sandbox.yml`) beyond counting whether they run. Never run
   `setup-lan.bat`.
7. **Do not disable `SynTPEnh`** (the operator uses gestures) and do not
   recommend removing Xbox/Gaming Appx packages (unknown OS coupling). Both are
   encoded as named exceptions in code with the reason in a comment — do not
   "fix" them.

## Let the model talk

**Do not squeeze the model down to a one-word answer.** Give it a sentence of
reasoning in the open, and put the machine-readable answer in delimiters or a
schema beside it. The operator's instruction, which overrides the earlier
instinct in this repo:

> "Stop asking for one word answers and stuff. let the bot talk a little. The
> bot is a talkin bot, let it talk, let it put the answer part in delimiters or
> a schema. I think a sentence of pseudo reasoning is fair."

### Why this is right, and not just friendlier

Three separate reasons, and the first two are about output quality rather than
tone:

1. **Reasoning before answering makes the answer better.** This is the most
   reliably reproduced result about how these models behave. A grammar that
   forces the first emitted token to be the verdict removes the only mechanism
   the model has for working anything out.

2. **A wrong structured answer is nearly undiagnosable without it.** When the
   model picks the wrong runbook response id, the id alone tells you nothing
   about why. One sentence of reasoning turns an inscrutable wrong answer into
   a readable mistake, which is the difference between a fixable prompt and a
   mystery.

3. **Squeezing it buys nothing.** The constraints that actually matter here are
   the *schema* and the *absence of an execution sink*, not brevity. A 400-char
   reasoning line is exactly as incapable of running a command as a 12-char
   one. Terseness was never the safety property; it was a reflex.

### The shape to use

```
because:  <one sentence of reasoning -- allowed to be a sentence, up to 400 chars>
severity: <enum>
sensor:   <identifier>
response: <identifier>
finding:  <one tight sentence, 180 chars, this is what gets read>
```

Reasoning first, answer after, each in its own labelled field. The fields are
the delimiters. Nothing branches on `because`; it is for the human, and for
whoever is debugging at 3am.

### What this does NOT license

- **Reasoning tokens stay off.** `because` is *in-band*: grammar-constrained,
  logged, gradeable, and present in the content. Reasoning *tokens* arrive
  out-of-band and produced empty content with `completion_tokens > 0` -- the
  void failure (`FINDINGS.md` §5). One is a visible sentence; the other is an
  invisible side channel that breaks measurement. Do not conflate them because
  both involve "letting the model think".
- **The finding line stays tight.** It is scanned in a mail client. Room to
  reason is not room to ramble in the part that gets read.
- **Go still owns every computation.** Letting the model talk is not letting
  the model calculate, grade severity, or choose which measurement matters.
  Those stayed in Go for reasons that have nothing to do with verbosity.

## Benchmarks and measurement

The lessons in `models/FINDINGS.md` §5 were expensive. Apply them:

- **A void measurement is not a failure.** Empty output with tokens spent means
  the model never answered. Detect it; never score it as wrong.
- **Two runs that agree are the minimum.** One run is an anecdote. Publish the
  median of three for anything throughput-dependent.
- **A grader change silently re-scores your whole history.** Re-grade the entire
  archive on every grader change, not just the run in front of you.
- **Read the answers, not just the score.** A score of 3/10 next to a sibling's
  9/10 is a bug report about your harness.

## Style

Go: stdlib first, no cgo. Python: stdlib only in `models/ghostbench/`. Comments
explain *why*, and record what was tried and rejected — several files here carry
"REVERTED, and here is why" notes that are the most useful thing in them.
