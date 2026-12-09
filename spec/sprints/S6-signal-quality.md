# S6 — Signal quality

**Goal:** know whether the ghost's alerts are worth receiving, with statistics
that survive a 1% base rate.

**Done when:** `ghost signal report` prints precision, recall, MCC, expected
cost and alerts-per-week from operator-supplied labels — and refuses to draw
conclusions from too few of them.

**Depends on:** S1 (the store). Labels arrive via S5's approval flow.

**Status:** `internal/signal` is implemented and tested. The labelling loop and
the CLI report are this sprint.

---

## 1. The ghost is a classifier, and nobody designed it as one

The operator's framing, which reframed the whole problem:

> "we are essentially doing a hidden machine learning model (is the system in a
> state that needs attention? Well, 1% of the days of the year it is) So the
> class sizes are unbalanced. There are stats for evaluating if a warning signal
> is good (nice ratios of type 1 type 2 errors). We should work that into
> harness use evals. These are separate and distinct from ghostbench."

Every part of that is load-bearing.

**It is a classifier.** Every run emits a binary decision: alert, or stay quiet.
That decision is currently produced by threshold constants someone typed
(`disk_warn_free_pct: 15.0`) and has never been evaluated as a classifier at all.

**The classes are wildly unbalanced.** At four runs a day, a 1% daily base rate
means roughly one positive period in 400.

**It is distinct from ghostbench.** ghostbench asks whether a MODEL can read a
document without hallucinating. This asks whether the GHOST's alerting is worth
an interruption. A good model wired to a bad threshold produces beautifully
worded noise, and ghostbench would score it 9/10 the whole time. **Do not merge
these two suites.** They answer different questions from different data.

---

## 2. Why accuracy is not merely imperfect here but actively misleading

On a 1% base rate:

| system | accuracy | useful? |
| --- | --- | --- |
| alerts correctly on everything | 100% | yes |
| **never alerts at all** | **99%** | no |
| **uninstalled** | **99%** | no |
| alerts on everything, always | 1% | no |

A metric that cannot distinguish the ghost from the absence of the ghost is not
a weak metric, it is an anti-signal. Any statistic whose denominator is dominated
by true negatives has this problem, which includes accuracy and specificity.

`internal/signal` implements `Accuracy()` **only so reports can show how
misleading it is**, printed next to the base rate and the always-silent
baseline. The docstring says so, and a test asserts the report emits that
caveat.

### What to use instead

| metric | question it answers | why it is here |
| --- | --- | --- |
| **Precision** | of the alerts I sent, how many mattered? | this is the alert-fatigue axis |
| **Recall** | of the things that mattered, how many did I catch? | the missed-disaster axis |
| **MCC** | one honest number | uses all four cells; a silent ghost scores **0**, which is the correct verdict |
| **F-beta** | precision/recall traded at a stated weight | β>1 favours catching, β<1 favours quiet. F1 is a default, not an answer |
| **Expected cost** | what is this configuration costing? | the only scale on which precision and recall are comparable |
| **Alerts per week** | how often am I interrupted? | what the operator actually feels |
| **Number needed to alert** | how many letters per real problem? | "you open nine to find one" needs no statistics background |

### Precision-recall, never ROC

**This is the single most important statistical decision in the sprint.**

Under a 1% base rate the false-positive rate has a denominator of ~99% of all
periods. Going from 3 false alarms a week to 30 — a tenfold increase in
irritation, enough to get the ghost filtered into a folder nobody opens — moves
FPR from 0.003 to 0.03 and barely dents an ROC curve. The same change takes
precision from 0.77 to 0.25.

ROC-AUC will look excellent for a ghost the operator has stopped reading. So:
**PR curves, and average precision by the step rule** (not trapezoidal —
interpolating between PR points is known to be optimistic, because precision
does not vary linearly between thresholds).

If someone later adds an ROC-AUC, it must sit *below* the PR numbers with a note
saying why it looks better.

---

## 3. Undefined is not zero, and not one

`Precision()` returns **NaN** when nothing was alerted — not 1.0, and not 0.0.
`Recall()` returns NaN when nothing mattered in the window.

This is the void-detection discipline from `FINDINGS.md` §5 applied to
statistics: **no measurement is not a measurement of zero.** A ghost that stayed
quiet all week has undefined precision; reporting 1.0 would claim perfection it
did not demonstrate, and reporting 0.0 would claim a failure that did not happen.

`Summarize` emits the caveat in words: *"the ghost never alerted in this window,
so precision is undefined, not perfect."*

---

## 4. Underpowered by construction, and it must say so

`MinPositives = 10`. Below that the report states that every rate is
underpowered and must not drive a threshold change.

On a 1% base rate, ten positives means roughly a thousand observed periods —
most of a year at four runs a day. **So early reports will all be underpowered,
and that is the honest state of affairs.** A confident precision figure computed
from two events is the "one run is an anecdote" mistake wearing a lab coat.

Resist the temptation to lower the bar because the report looks unsatisfying.

---

## 5. Where labels come from — the part that makes this possible

The ghost cannot grade itself. A system that labels its own output measures its
consistency, not its correctness.

**S5's approval flow is already the labelling mechanism.** It asks the operator,
per proposal, "is this worth doing?" — and a rejection *is* a labelled false
positive. The statistics therefore come from decisions the operator was already
making, with no separate chore. That was not the original reason for the
approval table, and it is the strongest argument for it.

The `label` table (added to `schema.sql` in this sprint):

```sql
CREATE TABLE label (
  id, finding_id, run_id,
  mattered    INTEGER CHECK (mattered IN (0,1)),
  note, labelled_at,
  labelled_by TEXT CHECK (labelled_by IN ('operator','inferred'))
);
```

Append-only, like every other judgement in the schema — how an opinion moved is
itself data.

`labelled_by` exists so an automatically-derived label can **never** be mistaken
for a human one when statistics are computed. `ghost signal report` must report
operator-labelled and inferred counts separately and refuse to pool them.

### Three ways to label, in order of preference

1. **Explicit, in the admin site.** A thumb up/down on each finding. Cheapest
   per label and unambiguous.
2. **Derived from approvals.** Approving a proposal implies the finding
   mattered; rejecting implies it did not. Free, but indirect — the operator may
   reject a *proposed action* while agreeing the *finding* was worth sending.
   Record these as `inferred` and keep them separate.
3. **`ghost label` from the CLI**, for catching up on a backlog.

**The unlabelled majority is not a problem to solve.** On a 1% base rate most
periods are quiet and obviously fine; `mattered=0` is the safe default for a
period the operator never looked at, and the report should say how many labels
were explicit versus assumed.

---

## 6. The cost matrix is the operator's, not the code's

```go
type Costs struct {
	FalseNegative float64 // cost of missing something that mattered
	FalsePositive float64 // cost of one needless interruption
}
```

`ExpectedCostPerPeriod` **rejects the zero value** rather than defaulting.
Someone has to decide that a missed full disk is worth N needless emails, and
that someone is not this package. `config.signal.cost_of_missed_problem` and
`cost_of_false_alarm` are where the operator says so; until they are set, the
report says precision and recall cannot be traded off.

A starting point to argue with, not to adopt: a missed full disk risks a failed
write during whatever was mid-write, so call it 100. A needless letter costs
thirty seconds and a little trust, so call it 1. That ratio implies a fairly
trigger-happy ghost — which is probably right for disks and probably wrong for
`winget_outdated`, suggesting **per-sensor costs** eventually.

---

## 7. What this sprint builds

- [ ] `ghost signal report [--days N] [--sensor X]` — the full `Summarize`
      output, caveats included, with accuracy shown next to the always-silent
      baseline
- [ ] `ghost signal sweep --sensor disk` — the PR curve over the stored
      `free_pct` history, and the cost-minimising threshold, so a threshold
      change is a measurement rather than a guess
- [ ] `ghost label <finding-id> <yes|no> [note]` — CLI labelling
- [ ] `POST /api/findings/{id}/label` in S5, and a thumb up/down in the UI
- [ ] operator-labelled and inferred counts reported separately, never pooled
- [ ] per-sensor breakdown: the aggregate hides that one sensor produces all the
      noise, which is the most actionable thing the report can say
- [ ] a `signal.html` page in `docs/`, generated like the bench pages, so the PR
      curve is visible rather than described

## 8. Definition of done

- [ ] `ghost signal report` runs on a database with zero labels and says
      clearly that it cannot conclude anything
- [ ] with <10 positives it emits the underpowered caveat
- [ ] accuracy is always printed beside the always-silent baseline
- [ ] precision with no alerts prints as "undefined", never as 1.00
- [ ] `ghost signal sweep` recommends a threshold and names the cost matrix it
      used
- [ ] changing the cost matrix changes the recommendation, proven by a test
- [ ] inferred labels are never pooled with operator labels
- [ ] no ROC-AUC anywhere, or if present, below the PR numbers with the caveat

## 9. Out of scope

Per-sensor cost matrices (noted as likely needed, not yet justified by data).
Multi-class severity evaluation — the decision being measured is binary
(alert/quiet) and inventing a four-class problem would need four times the
labels. Automated threshold *changes*: the sweep recommends, the operator
decides.
