// Package signal evaluates whether the ghost's alerting is any good.
//
// THIS IS NOT GHOSTBENCH. ghostbench measures whether a MODEL can read a
// document without hallucinating. This package measures whether the GHOST's
// alerts are worth receiving. Different question, different data, different
// statistics, and they must not be merged -- a good model wired to a bad
// threshold produces beautifully-worded noise.
//
// THE PROBLEM, in the operator's words:
//
//	"we are essentially doing a hidden machine learning model (is the system in
//	 a state that needs attention? Well, 1% of the days of the year it is) So
//	 the class sizes are unbalanced."
//
// That is exactly right, and it has a sharp consequence: ACCURACY IS USELESS
// HERE. A ghost that never alerts scores 99% accurate on a 1% base rate. So
// does a ghost that is switched off. Any metric whose denominator is dominated
// by true negatives will flatter a useless system.
//
// What to use instead, and why:
//
//   - PRECISION (of the alerts I sent, how many mattered). This is the
//     alert-fatigue axis. Low precision is what teaches the operator to ignore
//     the ghost, which is indistinguishable from the ghost not running.
//   - RECALL (of the things that mattered, how many did I catch). This is the
//     missed-disaster axis.
//   - PRECISION-RECALL, NOT ROC. Under heavy imbalance the false-positive rate
//     has an enormous denominator, so ROC curves look excellent while the
//     operator drowns. PR curves do not hide this. This is the single most
//     important statistical point in this file.
//   - MATTHEWS CORRELATION COEFFICIENT as the one-number summary. MCC uses all
//     four cells and does not inflate under imbalance the way F1 and accuracy
//     do. It is the honest scalar.
//   - EXPECTED COST, with an explicit cost matrix. Precision and recall say
//     nothing about whether a miss is worse than a false alarm. Here it plainly
//     is, and by how much is a decision the operator makes, not a default.
//   - ALERTS PER WEEK and NUMBER NEEDED TO ALERT. Operational, not
//     statistical, and the numbers the operator will actually feel.
//
// WHERE THE LABELS COME FROM. The ghost cannot grade itself. But S5's approval
// flow already asks the operator, per proposal, "is this worth doing?" -- and a
// rejection is a labelled false positive. The admin site is therefore the
// labelling mechanism, and signal quality is computed from decisions the
// operator was already making. No separate chore.
package signal

import (
	"fmt"
	"math"
	"sort"
)

// Outcome is one labelled alerting decision for one period (a run, or a day).
type Outcome struct {
	// Alerted is whether the ghost raised something above `calm`.
	Alerted bool
	// Mattered is the LABEL: did this period actually need attention?
	//
	// Supplied by the operator, directly or via an approve/reject. It is never
	// inferred from the ghost's own output -- a system that labels its own
	// output measures its consistency, not its correctness.
	Mattered bool
	// Score is an optional continuous severity (0..1) for threshold sweeps.
	Score float64
	// Sensor and RunID are carried for per-sensor breakdowns.
	Sensor string
	RunID  string
}

// Matrix is the confusion matrix. Named in full because TP/FP/FN/TN get
// transposed constantly.
type Matrix struct {
	TruePositive  int // alerted, and it mattered
	FalsePositive int // alerted, and it did not matter      -- alert fatigue
	FalseNegative int // silent, and it mattered             -- missed problem
	TrueNegative  int // silent, and it did not matter       -- the 99%
}

func Confusion(outcomes []Outcome) Matrix {
	var m Matrix
	for _, o := range outcomes {
		switch {
		case o.Alerted && o.Mattered:
			m.TruePositive++
		case o.Alerted && !o.Mattered:
			m.FalsePositive++
		case !o.Alerted && o.Mattered:
			m.FalseNegative++
		default:
			m.TrueNegative++
		}
	}
	return m
}

func (m Matrix) Total() int {
	return m.TruePositive + m.FalsePositive + m.FalseNegative + m.TrueNegative
}

// BaseRate is the fraction of periods that actually mattered. The operator's
// estimate is about 1%. Everything else in this file should be read against it.
func (m Matrix) BaseRate() float64 {
	if m.Total() == 0 {
		return math.NaN()
	}
	return float64(m.TruePositive+m.FalseNegative) / float64(m.Total())
}

// Precision: of the alerts raised, the fraction that mattered.
//
// Returns NaN when nothing was alerted. NOT 1.0, and NOT 0.0: a ghost that
// never speaks has UNDEFINED precision, and reporting either extreme would be
// a claim the data does not support. This is the same discipline as the void
// check -- no measurement is not a measurement of zero.
func (m Matrix) Precision() float64 {
	d := m.TruePositive + m.FalsePositive
	if d == 0 {
		return math.NaN()
	}
	return float64(m.TruePositive) / float64(d)
}

// Recall (sensitivity): of the periods that mattered, the fraction caught.
// NaN when nothing mattered in the window, which on a 1% base rate is common
// and is not a score of zero.
func (m Matrix) Recall() float64 {
	d := m.TruePositive + m.FalseNegative
	if d == 0 {
		return math.NaN()
	}
	return float64(m.TruePositive) / float64(d)
}

// Specificity: of the quiet periods, the fraction correctly left alone.
//
// Reported for completeness and then largely ignored. Under a 1% base rate the
// denominator is ~99% of all periods, so this number is high for any system
// that is not screaming constantly. It is the metric that makes bad monitors
// look good.
func (m Matrix) Specificity() float64 {
	d := m.TrueNegative + m.FalsePositive
	if d == 0 {
		return math.NaN()
	}
	return float64(m.TrueNegative) / float64(d)
}

// FalseDiscoveryRate is 1 - Precision, stated plainly because it is what
// alert fatigue actually is: the share of the operator's interruptions that
// were wasted.
func (m Matrix) FalseDiscoveryRate() float64 { return 1 - m.Precision() }

// Accuracy is implemented ONLY so that reports can show how misleading it is.
//
// Do not use it to make a decision. On a 1% base rate, "always silent" scores
// 0.99 here. It is included because someone will ask for it, and the honest
// answer is to show it next to the base rate.
func (m Matrix) Accuracy() float64 {
	if m.Total() == 0 {
		return math.NaN()
	}
	return float64(m.TruePositive+m.TrueNegative) / float64(m.Total())
}

// FBeta weights recall beta times as important as precision.
//
// beta > 1 favours catching problems (a missed dying disk costs data).
// beta < 1 favours not crying wolf (alert fatigue costs trust).
// beta = 1 is F1, which is a default, not an answer.
func (m Matrix) FBeta(beta float64) float64 {
	p, r := m.Precision(), m.Recall()
	if math.IsNaN(p) || math.IsNaN(r) || (p == 0 && r == 0) {
		return math.NaN()
	}
	b2 := beta * beta
	den := b2*p + r
	if den == 0 {
		return 0
	}
	return (1 + b2) * p * r / den
}

// MCC is the Matthews correlation coefficient: -1 to +1, 0 being no better
// than chance.
//
// THE PREFERRED SINGLE NUMBER. It uses all four cells, so unlike F1 it cannot
// be gamed by ignoring true negatives, and unlike accuracy it does not reward
// silence under imbalance. A ghost that never alerts scores 0 here -- which is
// the correct verdict on it.
func (m Matrix) MCC() float64 {
	tp, fp, fn, tn := float64(m.TruePositive), float64(m.FalsePositive),
		float64(m.FalseNegative), float64(m.TrueNegative)
	num := tp*tn - fp*fn
	den := math.Sqrt((tp + fp) * (tp + fn) * (tn + fp) * (tn + fn))
	if den == 0 {
		// One or more margins is zero -- e.g. the ghost never alerted, or
		// nothing ever mattered. MCC is conventionally 0 here, and 0 is the
		// right reading: no demonstrated correlation.
		return 0
	}
	return num / den
}

// Informedness (Youden's J) is Recall + Specificity - 1: the share of the
// decision that is better than guessing, on the class-balanced scale.
func (m Matrix) Informedness() float64 {
	return m.Recall() + m.Specificity() - 1
}

// Costs is the operator's judgement about what mistakes are worth.
//
// There is no defensible default, so the zero value is explicitly rejected by
// ExpectedCost. Someone has to decide that a missed full disk is worth N
// needless emails, and that someone is not this package.
type Costs struct {
	// FalseNegative: the cost of missing something that mattered.
	FalseNegative float64
	// FalsePositive: the cost of one needless interruption. Small per event,
	// but it compounds -- the real damage is cumulative loss of trust, which a
	// per-event cost models only roughly.
	FalsePositive float64
}

// ExpectedCostPerPeriod is the average cost the current configuration imposes.
//
// This is the number to minimise when choosing a threshold, and the only one
// that lets precision and recall be traded on a common scale.
func (m Matrix) ExpectedCostPerPeriod(c Costs) (float64, error) {
	if c.FalseNegative <= 0 || c.FalsePositive <= 0 {
		return 0, fmt.Errorf("signal: both costs must be positive; " +
			"there is no defensible default for what a missed problem is worth")
	}
	if m.Total() == 0 {
		return 0, fmt.Errorf("signal: no periods to average over")
	}
	total := float64(m.FalseNegative)*c.FalseNegative +
		float64(m.FalsePositive)*c.FalsePositive
	return total / float64(m.Total()), nil
}

// AlertsPerPeriod is the operational number the operator feels.
//
// A ghost running every 6 hours produces ~28 periods a week. At 10% alert rate
// that is three interruptions a week; at 50% it is fourteen and will be
// filtered to a folder nobody opens.
func (m Matrix) AlertsPerPeriod() float64 {
	if m.Total() == 0 {
		return math.NaN()
	}
	return float64(m.TruePositive+m.FalsePositive) / float64(m.Total())
}

// NumberNeededToAlert is how many alerts the operator reads per real problem
// found -- the monitoring analogue of number-needed-to-treat.
//
// It is the most legible statistic here: "you open nine letters to find one
// real problem" needs no statistical background to act on.
func (m Matrix) NumberNeededToAlert() float64 {
	if m.TruePositive == 0 {
		return math.Inf(1)
	}
	return float64(m.TruePositive+m.FalsePositive) / float64(m.TruePositive)
}

// ---------------------------------------------------------------- sweeps

// Point is one threshold on a precision-recall curve.
type Point struct {
	Threshold float64
	Matrix    Matrix
	Precision float64
	Recall    float64
}

// PRCurve sweeps the alerting threshold over the observed scores.
//
// PR, not ROC, and the docstring says why once more because it is the thing
// most likely to be "improved" by someone adding an AUC-ROC: under a 1% base
// rate, ROC's false-positive-rate axis has a denominator of ~99% of all
// periods, so moving from 3 false alarms to 30 barely budges the curve while
// tripling the operator's irritation. PR puts that change on the precision
// axis where it belongs.
func PRCurve(outcomes []Outcome) []Point {
	thresholds := map[float64]bool{}
	for _, o := range outcomes {
		thresholds[o.Score] = true
	}
	var ts []float64
	for t := range thresholds {
		ts = append(ts, t)
	}
	sort.Float64s(ts)
	var out []Point
	for _, t := range ts {
		var m Matrix
		for _, o := range outcomes {
			alert := o.Score >= t
			switch {
			case alert && o.Mattered:
				m.TruePositive++
			case alert && !o.Mattered:
				m.FalsePositive++
			case !alert && o.Mattered:
				m.FalseNegative++
			default:
				m.TrueNegative++
			}
		}
		out = append(out, Point{Threshold: t, Matrix: m,
			Precision: m.Precision(), Recall: m.Recall()})
	}
	return out
}

// AveragePrecision is the area under the PR curve by the step rule.
//
// Deliberately NOT trapezoidal: linear interpolation between PR points is
// known to be optimistic, because precision does not vary linearly between
// thresholds. The step rule is the standard conservative choice.
func AveragePrecision(points []Point) float64 {
	// Collapse ties in recall, keeping the BEST precision at each recall level.
	//
	// The naive version -- sort by recall and step-sum -- scored a perfect
	// ranker 0.75, because several thresholds share recall 1.0 and whichever
	// landed last supplied the precision for the whole delta. Multiple
	// thresholds reaching the same recall is the normal case, not an edge
	// case, so the collapse is required rather than defensive.
	best := map[float64]float64{}
	for _, p := range points {
		if math.IsNaN(p.Precision) || math.IsNaN(p.Recall) {
			continue
		}
		if cur, seen := best[p.Recall]; !seen || p.Precision > cur {
			best[p.Recall] = p.Precision
		}
	}
	var recalls []float64
	for r := range best {
		recalls = append(recalls, r)
	}
	sort.Float64s(recalls)

	// Step rule, deliberately NOT trapezoidal: linear interpolation between PR
	// points is known to be optimistic, because precision does not vary
	// linearly between thresholds.
	var ap, prev float64
	for _, r := range recalls {
		ap += (r - prev) * best[r]
		prev = r
	}
	return ap
}

// BestThreshold picks the threshold minimising expected cost.
func BestThreshold(outcomes []Outcome, c Costs) (Point, error) {
	points := PRCurve(outcomes)
	if len(points) == 0 {
		return Point{}, fmt.Errorf("signal: no outcomes to sweep")
	}
	best := Point{}
	bestCost := math.Inf(1)
	found := false
	for _, p := range points {
		cost, err := p.Matrix.ExpectedCostPerPeriod(c)
		if err != nil {
			return Point{}, err
		}
		if cost < bestCost {
			bestCost, best, found = cost, p, true
		}
	}
	if !found {
		return Point{}, fmt.Errorf("signal: no threshold evaluated")
	}
	return best, nil
}

// ---------------------------------------------------------------- reporting

// Report is the whole picture, including the misleading numbers labelled as
// misleading.
type Report struct {
	Matrix        Matrix
	BaseRate      float64
	Precision     float64
	Recall        float64
	Specificity   float64
	MCC           float64
	F1            float64
	F2            float64
	Informedness  float64
	Accuracy      float64
	AlertRate     float64
	NNA           float64
	ExpectedCost  float64
	CostsProvided bool
	// Caveats names the reasons this report may not mean what it appears to.
	Caveats []string
}

// MinPositives is the fewest labelled positives below which the report refuses
// to draw conclusions.
//
// On a 1% base rate, ten positives means roughly a thousand observed periods,
// which at four runs a day is most of a year. So early reports WILL be
// underpowered, and saying so is the whole point: a confident precision figure
// computed from two events is the "one run is an anecdote" mistake wearing a
// lab coat.
const MinPositives = 10

func Summarize(outcomes []Outcome, c *Costs) Report {
	m := Confusion(outcomes)
	r := Report{
		Matrix: m, BaseRate: m.BaseRate(),
		Precision: m.Precision(), Recall: m.Recall(),
		Specificity: m.Specificity(), MCC: m.MCC(),
		F1: m.FBeta(1), F2: m.FBeta(2),
		Informedness: m.Informedness(), Accuracy: m.Accuracy(),
		AlertRate: m.AlertsPerPeriod(), NNA: m.NumberNeededToAlert(),
	}
	if c != nil {
		if cost, err := m.ExpectedCostPerPeriod(*c); err == nil {
			r.ExpectedCost, r.CostsProvided = cost, true
		}
	}
	positives := m.TruePositive + m.FalseNegative
	if positives < MinPositives {
		r.Caveats = append(r.Caveats, fmt.Sprintf(
			"only %d labelled positives (want >= %d): every rate here is underpowered "+
				"and should not drive a threshold change", positives, MinPositives))
	}
	if m.TruePositive+m.FalsePositive == 0 {
		r.Caveats = append(r.Caveats,
			"the ghost never alerted in this window, so precision is undefined, not perfect")
	}
	if positives == 0 {
		r.Caveats = append(r.Caveats,
			"nothing mattered in this window, so recall is undefined, not zero")
	}
	if !math.IsNaN(r.Accuracy) && r.BaseRate < 0.05 {
		r.Caveats = append(r.Caveats, fmt.Sprintf(
			"base rate is %.1f%%, so accuracy of %.3f is misleading: always-silent "+
				"would score %.3f", r.BaseRate*100, r.Accuracy, 1-r.BaseRate))
	}
	if !r.CostsProvided {
		r.Caveats = append(r.Caveats,
			"no cost matrix given, so precision and recall cannot be traded off; "+
				"someone must decide what a missed problem is worth")
	}
	return r
}
