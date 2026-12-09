# S18 — the expert

PI1. Planned 2026-12-09, after S17.

## Why

The conversation map (S16) showed that every perception waking was a
**zombie**: a 2B model handed one sensor's numbers, a task and nothing of
itself, asked to judge what Go had already judged. "C: is below 15%" became a
model call that could only restate the threshold. The operator's verdict:

> "If the bot is really just applying if/then/else this is a stupid way to do
> AI. If we feed it lots of info (is 500mb enough space to browse the web,
> sure. enough space to keep downloading docker files, no) then it has enough
> info to evaluate. [...] Pure perception should be Go code. [...] if we got
> some edge case that we can put into, basically an 'expert system' then we
> need an LLM."

> "Who is the expert, you claude are of course."

## Decisions (operator, 2026-12-09)

| Question | Decision |
|---|---|
| Rules in | **Go code.** Not a rule language: those promised experts would write rules and ended with programmers writing them in a weaker language. The explanation trace is kept: every conclusion lists the facts it rests on. |
| Who writes them | Claude, as the expert. Each rule has a test that fires it and a test that holds it back. |
| The model | Only for what no rule settles. |

## Shape

- **`internal/expert`.** `Facts` holds every successful reading of the run;
  a failed reading is absent, so no rule reasons from a measurement not
  taken. A `Rule` speaks for one sensor and may read all of them. `Settle`
  runs the rules in order; for each sensor the first that fires settles it.
- **A `Conclusion`** has a severity, Go's words, the facts (`Because`, each
  prefixed with its sensor), an optional runbook response, and `Quiet` for
  "settled, nothing to say" (said under another sensor, or explained away).
- **The run** perceives everything, settles, and only then judges. Settled
  readings become findings with `rule` set and no model; quiet-settled ones
  join the quiet sensors; the rest go to the model as before. A rule may
  speak for a reading that was not interesting alone (a slow clock).
- **The letter** shows a rule's finding with no byline and a line naming the
  rule and the sensors it read. The findings page shows "go rule" and the
  rule id; the facts are the grey line under the finding.
- **A new perception, `cpu_load`**: busy percent over one second, from
  `GetSystemTimes`. Never interesting alone; it gives the clock ratio its
  meaning.

## The first rules

| Rule | Speaks for | Knows |
|---|---|---|
| `disk.low` | disk | how fast it is filling (only from a day of samples), where the space is (S17 scan), a 40 GB pagefile, what Docker could give back |
| `disk.filling` | disk_growth | a disk with room that will be full within a week, measured over a day or more |
| `memory.commit` | memory | commit, not RAM, is what runs out first; names the largest committers |
| `thermal.throttled` | thermal | a slow clock on a busy CPU on mains is the machine holding itself back; on battery it is power saving; on an idle CPU it is nothing |
| `uptime.reboot` | uptime | a pending restart, with the queued updates it would finish |
| `updates.with_reboot` | updates_pending | quiet: already said under the restart |
| `updates.waiting` | updates_pending | queued updates, named |
| `winget.outdated` | winget_outdated | a count and three names; the ghost installs nothing |
| `lab.changed` | lab_drift | changed lab files; forbidden stacks counted, never named |

Not ruled yet, and still the model's: smart, defender, firewall,
docker_state, battery, browser_novelty, network, startup, appx, harness,
model_gpu, process. Most are rarely interesting; browser_novelty is the
kind of judgement a model is for.

## What the rules cannot see yet

The operator's example, "a hot machine with the CPU at 1% would be weird",
needs a temperature, which takes elevation the ghost never has. The clock
ratio is the only heat signal available, and it answers the opposite question
(busy and slow). The rule says so rather than guess.

## Done when

- [x] Every rule fires on its case and holds back on the case that only looks
      like it (`internal/expert/rules_test.go`); every guard was broken once
      and a test failed (mutation check).
- [x] A run test: a ruled reading is never sent to the model, an unruled one
      still is, and the letter and the record say which is which.
- [x] A canary run on this machine: 4 findings, 4 by rule, no perception
      waking; the model was called only for the diary.
- [x] `make check` passes.

## Step 2 (needs the operator)

The unsettled cases should get the whole picture: the rules' conclusions and
the run's other perceptions, not one sensor alone. That changes the
perception prompt, which is frozen until the operator says otherwise.
