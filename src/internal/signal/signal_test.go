package signal

import (
	"math"
	"testing"
)

// Build outcomes at a realistic 1% base rate.
func synth(periods int, baseRate float64, recall, fpRate float64) []Outcome {
	var out []Outcome
	positives := int(float64(periods) * baseRate)
	for i := 0; i < periods; i++ {
		mattered := i < positives
		var alerted bool
		if mattered {
			alerted = float64(i) < float64(positives)*recall
		} else {
			alerted = float64(i-positives) < float64(periods-positives)*fpRate
		}
		out = append(out, Outcome{Alerted: alerted, Mattered: mattered})
	}
	return out
}

// THE POINT OF THE WHOLE PACKAGE: a ghost that never alerts scores 99%
// accurate on a 1% base rate, and must be judged useless anyway.
func TestSilentGhostScoresWellOnAccuracyAndZeroOnMCC(t *testing.T) {
	out := synth(1000, 0.01, 0.0, 0.0) // never alerts
	m := Confusion(out)
	if acc := m.Accuracy(); acc < 0.98 {
		t.Fatalf("expected accuracy to flatter the silent ghost, got %.3f", acc)
	}
	if mcc := m.MCC(); mcc != 0 {
		t.Errorf("a silent ghost must score 0 MCC, got %v", mcc)
	}
	if r := m.Recall(); r != 0 {
		t.Errorf("recall should be 0 (it missed real positives), got %v", r)
	}
	// And the report must SAY the accuracy is misleading.
	rep := Summarize(out, nil)
	var warned bool
	for _, c := range rep.Caveats {
		if contains(c, "misleading") {
			warned = true
		}
	}
	if !warned {
		t.Errorf("the report must flag accuracy as misleading at a %.1f%% base rate; caveats: %v",
			rep.BaseRate*100, rep.Caveats)
	}
}

// Precision is UNDEFINED, not perfect, when nothing was alerted. No
// measurement is not a measurement of zero (or of one).
func TestNoAlertsMeansUndefinedPrecision(t *testing.T) {
	m := Matrix{TrueNegative: 100}
	if p := m.Precision(); !math.IsNaN(p) {
		t.Errorf("precision with no alerts must be NaN, got %v", p)
	}
	if r := m.Recall(); !math.IsNaN(r) {
		t.Errorf("recall with no positives must be NaN, got %v", r)
	}
	rep := Summarize([]Outcome{{Alerted: false, Mattered: false}}, nil)
	var said bool
	for _, c := range rep.Caveats {
		if contains(c, "undefined, not perfect") {
			said = true
		}
	}
	if !said {
		t.Errorf("must say precision is undefined rather than perfect: %v", rep.Caveats)
	}
}

func TestConfusionArithmetic(t *testing.T) {
	out := []Outcome{
		{Alerted: true, Mattered: true},   // TP
		{Alerted: true, Mattered: false},  // FP
		{Alerted: true, Mattered: false},  // FP
		{Alerted: false, Mattered: true},  // FN
		{Alerted: false, Mattered: false}, // TN
	}
	m := Confusion(out)
	if m.TruePositive != 1 || m.FalsePositive != 2 || m.FalseNegative != 1 || m.TrueNegative != 1 {
		t.Fatalf("got %+v", m)
	}
	if p := m.Precision(); math.Abs(p-1.0/3.0) > 1e-9 {
		t.Errorf("precision = %v, want 1/3", p)
	}
	if r := m.Recall(); math.Abs(r-0.5) > 1e-9 {
		t.Errorf("recall = %v, want 0.5", r)
	}
	if n := m.NumberNeededToAlert(); math.Abs(n-3) > 1e-9 {
		t.Errorf("NNA = %v, want 3 (three letters per real problem)", n)
	}
}

// F-beta must actually move recall's weight.
func TestFBetaWeighting(t *testing.T) {
	// High recall, low precision: beta=2 should score better than beta=0.5.
	m := Matrix{TruePositive: 9, FalsePositive: 90, FalseNegative: 1, TrueNegative: 900}
	f2, fhalf := m.FBeta(2), m.FBeta(0.5)
	if !(f2 > fhalf) {
		t.Errorf("with high recall and low precision, F2 (%.4f) should exceed F0.5 (%.4f)", f2, fhalf)
	}
	// And the reverse case.
	m2 := Matrix{TruePositive: 9, FalsePositive: 1, FalseNegative: 90, TrueNegative: 900}
	if !(m2.FBeta(0.5) > m2.FBeta(2)) {
		t.Error("with high precision and low recall, F0.5 should exceed F2")
	}
}

// MCC must not be fooled by imbalance the way F1 is.
func TestMCCIsNotFooledByImbalance(t *testing.T) {
	// Alerts on nearly everything: catches all positives, floods the operator.
	flood := Matrix{TruePositive: 10, FalsePositive: 900, FalseNegative: 0, TrueNegative: 90}
	if mcc := flood.MCC(); mcc > 0.25 {
		t.Errorf("a flooding ghost should score poorly on MCC, got %.3f", mcc)
	}
	// A genuinely good one.
	good := Matrix{TruePositive: 9, FalsePositive: 3, FalseNegative: 1, TrueNegative: 987}
	if mcc := good.MCC(); mcc < 0.6 {
		t.Errorf("a good ghost should score well on MCC, got %.3f", mcc)
	}
}

// Specificity is the metric that makes bad monitors look good. Prove it, so the
// docstring's claim is tested rather than asserted.
func TestSpecificityFlattersUnderImbalance(t *testing.T) {
	// 30 false alarms a window is a lot to a human; specificity barely notices.
	m := Matrix{TruePositive: 5, FalsePositive: 30, FalseNegative: 5, TrueNegative: 960}
	if s := m.Specificity(); s < 0.95 {
		t.Errorf("specificity should still look great at 30 false alarms, got %.3f", s)
	}
	if p := m.Precision(); p > 0.2 {
		t.Errorf("precision should expose the same situation as bad, got %.3f", p)
	}
}

// There is no defensible default cost, so the zero value must be refused.
func TestCostMatrixIsMandatory(t *testing.T) {
	m := Matrix{TruePositive: 1, FalsePositive: 1, FalseNegative: 1, TrueNegative: 1}
	if _, err := m.ExpectedCostPerPeriod(Costs{}); err == nil {
		t.Fatal("a zero cost matrix must be refused")
	}
	if _, err := m.ExpectedCostPerPeriod(Costs{FalseNegative: 100, FalsePositive: 1}); err != nil {
		t.Fatalf("a valid cost matrix must work: %v", err)
	}
}

func TestExpectedCostArithmetic(t *testing.T) {
	m := Matrix{TruePositive: 0, FalsePositive: 2, FalseNegative: 1, TrueNegative: 7}
	cost, err := m.ExpectedCostPerPeriod(Costs{FalseNegative: 100, FalsePositive: 5})
	if err != nil {
		t.Fatal(err)
	}
	// (1*100 + 2*5) / 10 = 11
	if math.Abs(cost-11) > 1e-9 {
		t.Errorf("cost = %v, want 11", cost)
	}
}

// Threshold choice must follow the cost matrix, not a fixed rule.
func TestBestThresholdFollowsCosts(t *testing.T) {
	outcomes := []Outcome{
		{Score: 0.9, Mattered: true},
		{Score: 0.8, Mattered: true},
		{Score: 0.5, Mattered: false},
		{Score: 0.4, Mattered: false},
		{Score: 0.1, Mattered: false},
		{Score: 0.05, Mattered: false},
	}
	// Missing a problem is catastrophic -> threshold should be low (catch all).
	cheap, err := BestThreshold(outcomes, Costs{FalseNegative: 1000, FalsePositive: 1})
	if err != nil {
		t.Fatal(err)
	}
	// False alarms are what hurt -> threshold should be high.
	strict, err := BestThreshold(outcomes, Costs{FalseNegative: 1, FalsePositive: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if !(cheap.Threshold <= strict.Threshold) {
		t.Errorf("expensive misses should give a lower threshold than expensive false alarms: %v vs %v",
			cheap.Threshold, strict.Threshold)
	}
	if cheap.Recall < 1.0 {
		t.Errorf("with catastrophic misses, recall should be 1.0, got %v", cheap.Recall)
	}
}

func TestPRCurveAndAveragePrecision(t *testing.T) {
	outcomes := []Outcome{
		{Score: 0.9, Mattered: true},
		{Score: 0.7, Mattered: true},
		{Score: 0.6, Mattered: false},
		{Score: 0.2, Mattered: false},
	}
	pts := PRCurve(outcomes)
	if len(pts) == 0 {
		t.Fatal("no points")
	}
	ap := AveragePrecision(pts)
	if ap <= 0 || ap > 1.0001 {
		t.Errorf("average precision out of range: %v", ap)
	}
	// A perfect ranker should score near 1.
	perfect := []Outcome{
		{Score: 1.0, Mattered: true}, {Score: 0.9, Mattered: true},
		{Score: 0.1, Mattered: false}, {Score: 0.0, Mattered: false},
	}
	if got := AveragePrecision(PRCurve(perfect)); got < 0.95 {
		t.Errorf("a perfect ranker should score ~1, got %v", got)
	}
}

// Underpowered windows must refuse to draw conclusions. On a 1% base rate most
// early windows ARE underpowered, and saying so is the point.
func TestUnderpoweredWindowSaysSo(t *testing.T) {
	rep := Summarize([]Outcome{
		{Alerted: true, Mattered: true},
		{Alerted: true, Mattered: false},
	}, &Costs{FalseNegative: 100, FalsePositive: 1})
	var warned bool
	for _, c := range rep.Caveats {
		if contains(c, "underpowered") {
			warned = true
		}
	}
	if !warned {
		t.Errorf("two events must not produce a confident report: %v", rep.Caveats)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
