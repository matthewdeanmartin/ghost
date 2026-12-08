# S4 — Simulated tools, and the calculator

**Goal:** develop and test the ghost without a live machine in a particular state,
by replaying recorded real readings. Plus the one *action* tool the findings
proved is needed: arithmetic.

**Done when:** `ghost run --fixtures disk-pressure` produces the letter the ghost
would write if the disk were at 94%, on a machine whose disk is at 61%, with no
code path differing from production except the sensor source.

**Depends on:** S1. Can run in parallel with S3.

---

## 1. Why this is not "mocking"

The readings are **recorded from the real machine**, not invented. S1 made this
possible on purpose by storing raw unjudged `reading.payload` separately from the
model's interpretation. Every real run therefore deposits a future fixture.

Invented fixtures drift from reality in exactly the ways that matter — plausible
numbers that no real disk ever produces, field combinations that cannot occur. The
bench learned this generally: a test whose control condition is subtly wrong looks
fine and reports noise.

**Rule: a fixture is a transcript, or it is labelled a synthetic.** If a value is
hand-edited, the fixture metadata says so and says which field changed. A letter
generated from a synthetic fixture is watermarked in its subject
(`[ghost][sim] ...`) so a simulated letter can never be mistaken for an
observation. This is the same discipline as the void/fail distinction: the system
must be able to say *"this is not a real measurement"*.

---

## 2. Fixture format

`testdata/fixtures/<name>/` with one JSON per sensor, plus a manifest:

```json
{
  "name": "disk-pressure",
  "recorded_at": "2026-12-08T14:02:11Z",
  "source": "transcript",
  "edits": [],
  "note": "C: at 94%, real reading from the operator's machine",
  "sensors": ["disk", "disk_growth", "memory"]
}
```

For a synthetic:

```json
{
  "name": "disk-critical-synthetic",
  "source": "synthetic",
  "base": "disk-pressure",
  "edits": [
    {"sensor": "disk", "path": "volumes[0].used_pct", "from": 94.0, "to": 98.7,
     "why": "no real reading above 95% exists yet; needed to exercise the critical branch"}
  ]
}
```

`ghost fixtures record <name>` captures the current machine into a transcript
fixture. `ghost fixtures list` shows name, source, recorded date, sensors.

**Privacy:** fixtures are recorded from the operator's real machine, so they can
contain volume labels, SSIDs and paths. Fixtures live under `$GHOST_STATE` and are
**gitignored by default**. A fixture may only be committed after an explicit
scrub, and `ghost fixtures scrub <name>` performs it: drop SSIDs, replace user
paths with `%USERPROFILE%`, drop volume labels. Committing an unscrubbed fixture
violates constraint #6, so add a pre-commit check.

---

## 3. The replay source

Implement `sensor.Source` as the seam:

```go
type Source interface {
    Sensors() []Sensor
}
```

`LiveSource` returns the real registry. `FixtureSource` returns sensors whose
`Read` loads from the manifest. **The only difference between a simulated run and
a real one is which `Source` was constructed.** Everything downstream — the model
call, the grammar, the store, the Maildir write — is identical code. If a
simulated run takes a different branch anywhere else, the simulation is testing
the wrong program.

Simulated runs write to the store with `run.trigger='sim'` and a `note` naming the
fixture, so they are filterable and cannot pollute `disk_growth` trends. Make
`disk_growth` exclude `trigger='sim'` rows explicitly — a derived sensor silently
reading simulated history would be a nasty bug.

---

## 4. The calculator tool

`FINDINGS.md` §1: **no model in the field both clears the hallucination gate and
computes `(512-47)/512 = 90.8%`.** The chosen model answered `53`. This is a
property of the parameter class, not a model we failed to find, and the operator's
call is to tune the harness toward tools rather than keep shopping.

### Design

The safest calculator is **no model-driven calculation at all**: Go computes every
derived number before prompting, and the prompt contains the finished figures. S1
already does this with `used_pct`. **Prefer this. Always.**

Where a model genuinely needs to compute something unforeseen, expose a tool with
a grammar-constrained call shape:

```gbnf
calc ::= "calc: " expr nl
expr ::= term (ws? [-+*/] ws? term)*
term ::= number | "(" ws? expr ws? ")"
number ::= "-"? [0-9]+ ("." [0-9]+)?
```

**Then evaluate it with a hand-written recursive-descent parser over that
grammar — never `eval`, never a shell, never a template engine.** The expression
language is numbers and four operators. It has no identifiers, no function calls
and no strings, which is what makes it safe; adding any of those turns it back
into a code-execution sink and breaks constraint #1.

Reject and log anything the parser does not accept; do not "fix up" a malformed
expression. Cap expression length (256 chars) and recursion depth (16).

### Why a grammar here when FINDINGS.md says grammars are not a boundary

Because this grammar's safety does not rest on the sampler. It rests on the
**evaluator** accepting only four operators and numbers. Even if the model emitted
something outside the grammar, the parser would reject it. The grammar makes the
common case efficient; the parser makes it safe. That is the correct division, and
it is the lesson of §7 applied properly: trust the thing you can audit.

---

## 5. Definition of done

- [ ] `ghost fixtures record <name>` captures a transcript from the live machine
- [ ] `ghost fixtures list` / `scrub` work; scrub removes SSIDs, user paths,
      volume labels
- [ ] `ghost run --fixtures <name>` produces a letter, subject-tagged `[sim]`
- [ ] a simulated run and a live run differ **only** in the constructed `Source`
      (asserted by a test that diffs the call graph entry points)
- [ ] `disk_growth` provably ignores `trigger='sim'` rows
- [ ] at least 3 transcript fixtures committed after scrubbing: a quiet machine,
      disk pressure, a stopped-lab state
- [ ] the calculator's parser has a test suite including: precedence, nested
      parens, division by zero, 300-char input, 20-deep nesting, `1; rm -rf /`,
      `__import__("os")`, and an empty expression — all rejected or handled
- [ ] `grep -rn "eval\|exec.Command" internal/calc/` returns nothing
- [ ] a pre-commit check refuses unscrubbed fixtures

## 6. Out of scope

Fuzzing the whole harness. Property-based testing. A general tool-calling
framework — this sprint adds exactly one tool, because exactly one was shown to be
necessary.
