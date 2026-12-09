package signal

import (
	"math"
	"testing"
)

func nearly(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tol {
		t.Errorf("%s = %.6f, want %.6f (+/-%.6f)", what, got, want, tol)
	}
}

// The incomplete beta function is the load-bearing numerical piece, so check
// it against values that can be derived by hand rather than trusting it.
func TestBetaCDFAgainstKnownValues(t *testing.T) {
	// Beta(1,1) is uniform: CDF(x) = x.
	nearly(t, betaCDF(1, 1, 0.25), 0.25, 1e-9, "I_0.25(1,1)")
	nearly(t, betaCDF(1, 1, 0.80), 0.80, 1e-9, "I_0.80(1,1)")
	// Beta(2,1) has CDF x^2.
	nearly(t, betaCDF(2, 1, 0.5), 0.25, 1e-9, "I_0.5(2,1)")
	// Beta(1,2) has CDF 1-(1-x)^2.
	nearly(t, betaCDF(1, 2, 0.5), 0.75, 1e-9, "I_0.5(1,2)")
	// Symmetric case: the median of Beta(5,5) is 0.5.
	nearly(t, betaCDF(5, 5, 0.5), 0.5, 1e-9, "I_0.5(5,5)")
}

func TestBetaQuantileRoundTrips(t *testing.T) {
	for _, ab := range [][2]float64{{1, 1}, {2, 5}, {7, 3}, {0.5, 0.5}, {20, 80}} {
		for _, p := range []float64{0.025, 0.5, 0.975} {
			x := betaQuantile(ab[0], ab[1], p)
			nearly(t, betaCDF(ab[0], ab[1], x), p, 1e-6,
				"roundtrip Beta(%v)")
		}
	}
}

// The uniform prior's 95% interval is [0.025, 0.975] by definition.
func TestCredibleIntervalOfUniform(t *testing.T) {
	lo, hi := Beta{1, 1}.CredibleInterval(0.025)
	nearly(t, lo, 0.025, 1e-6, "uniform lo")
	nearly(t, hi, 0.975, 1e-6, "uniform hi")
}

// THE CASE THE WHOLE FILE EXISTS FOR.
//
// Two labels, both "mattered", gives frequentist precision 1.000 -- correct
// arithmetic and irresponsible to act on. The Bayesian interval must stay wide
// enough to say so.
func TestTwoOutOfTwoIsNotCertainty(t *testing.T) {
	p := Posterior(Beta{1, 1}, 2, 2)
	if p.Posterior.Mean() > 0.80 {
		t.Errorf("posterior mean %.2f from 2 observations is overconfident", p.Posterior.Mean())
	}
	if p.CredLo > 0.4 {
		t.Errorf("credible lower bound %.2f is too high: 2 of 2 does not rule out a coin flip", p.CredLo)
	}
	// And the frequentist point estimate it replaces:
	if got := (Matrix{TruePositive: 2, FalsePositive: 0}).Precision(); got != 1.0 {
		t.Fatalf("sanity: raw precision should be 1.0, got %v", got)
	}
}

// Wilson must not produce a zero-width interval at p=0 or p=1, which is the
// specific way the normal approximation fails and the reason it is not used.
func TestWilsonStaysSaneAtTheExtremes(t *testing.T) {
	lo, hi := WilsonInterval(0, 5, 1.96)
	if lo != 0 {
		t.Errorf("lo = %v, want 0", lo)
	}
	if hi < 0.3 {
		t.Errorf("hi = %.3f; 0 of 5 does not bound the rate below 30%%", hi)
	}
	lo, hi = WilsonInterval(5, 5, 1.96)
	if hi != 1 {
		t.Errorf("hi = %v, want 1", hi)
	}
	if lo > 0.7 {
		t.Errorf("lo = %.3f; 5 of 5 is not proof of near-certainty", lo)
	}
	// Stays inside [0,1] for every small n, which the normal approximation does not.
	for n := 1; n <= 30; n++ {
		for s := 0; s <= n; s++ {
			l, h := WilsonInterval(s, n, 1.96)
			if l < 0 || h > 1 || l > h {
				t.Fatalf("n=%d s=%d gave [%.3f,%.3f]", n, s, l, h)
			}
		}
	}
}

func TestRuleOfThree(t *testing.T) {
	// 40 quiet periods with no miss still permits a 7.5% miss rate.
	nearly(t, RuleOfThree(40), 0.075, 1e-9, "rule of three at n=40")
	if !math.IsNaN(RuleOfThree(0)) {
		t.Error("n=0 must be NaN, not infinity or zero")
	}
}

// A prior must be weak enough that real data overrules it. A prior worth 400
// observations would smuggle an assumption in as a measurement.
func TestPriorsAreWeakEnoughToBeOverruled(t *testing.T) {
	for _, p := range AllPriors() {
		if pc := p.Prior.PseudoCount(); pc > 12 {
			t.Errorf("%s/%s prior is worth %.0f observations; ~10 real labels must be able to overrule it",
				p.Sensor, p.Field, pc)
		}
		if p.Why == "" {
			t.Errorf("%s/%s prior has no stated reason; an unexplained prior is just a magic number",
				p.Sensor, p.Field)
		}
	}
}

func TestDataEventuallyOverrulesThePrior(t *testing.T) {
	// The winget prior says "almost never matters" (Beta{1,9}, mean 10%).
	pr, ok := PriorFor("winget_outdated", "count")
	if !ok {
		t.Fatal("expected a winget prior")
	}
	// Twenty labels all saying it DID matter must drag the posterior up.
	p := Posterior(pr.Prior, 20, 20)
	if p.Posterior.Mean() < 0.6 {
		t.Errorf("posterior %.2f after 20 contrary labels: the prior is too stubborn", p.Posterior.Mean())
	}
	if p.PriorDominates {
		t.Error("20 labels vs 10 pseudo-observations should not be prior-dominated")
	}
}

func TestPriorDominanceIsFlagged(t *testing.T) {
	pr, _ := PriorFor("disk", "free_pct")
	p := Posterior(pr.Prior, 1, 1)
	if !p.PriorDominates {
		t.Error("one label against a multi-observation prior must be flagged as prior-dominated")
	}
	if p.N == 0 {
		t.Fatal("N should be 1")
	}
}

func TestZeroLabelsDescribesItselfAsABelief(t *testing.T) {
	p := Posterior(Beta{1, 5}, 0, 0)
	d := p.Describe()
	for _, want := range []string{"PRIOR ONLY", "not a measurement"} {
		if !contains(d, want) {
			t.Errorf("Describe() = %q; must say it is a belief, not a measurement", d)
		}
	}
}
