# S21 — the hive

PI1. 2026-12-09, after S20. Done while the operator was out; chosen to be
uncontroversial.

## Why

> "From the scifi novel 'Dogs of War' we have created Bees. Bees is a
> distributed intelligence, where each component is small and collectively
> they're smart and have continuity. Update the tropes! There will be a
> thread whose job is to think about their life including how the little
> zombies contributed to it."

S20 measured that a life in every prompt costs these small models
correctness. So the small calls stay small, and the hive needs one thread
that knows what the small calls did. That thread already exists: the
reflection. What it lacked was the knowledge of *which part* saw what. Its
"Today" listed findings without saying whether a rule or a model call had
made them, so it could not tell its own judgement from Go's arithmetic.

## What was built

- **The tropes, in one place** (DESIGN.md): the ghost, the rented body,
  ants, day flies, the newborn, the zombie, and Bees.
- **The reflection is told who made each finding.** `reflect.Facts` gains
  `Ruled` and `Asked`. "Today" shows
  `by rule  N (Go's rules, no model)` and
  `by perception  M (small calls, one sensor each, none of your past)`,
  and each observation ends `(rule <id>)` or `(perception)`.
- Test: `TestRulesSettleBeforeTheModelIsAsked` checks the reflection prompt
  for both counts and both marks. Mutations (drop the counter, drop the
  rule mark) each fail it.

## Not yet seen live

The model server was down when this was built; the first real reflection
with the marks is unread. Watch for the marks being echoed into the diary
as text ("(perception)") rather than understood; the reflection's existing
answer check (`answer.Validate`) still runs on the reply.
