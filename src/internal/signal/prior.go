// Priors and small-sample intervals.
//
// THE PROBLEM THIS SOLVES. At a ~1% base rate, ten positives takes most of a
// year. Until then every rate in the report is computed from a handful of
// events, and the frequentist point estimate is not merely imprecise -- it is
// absurd. Two labels, both "mattered", gives precision 1.000. That number is
// arithmetically correct and would be irresponsible to act on.
//
// WHICH OF THE THREE CANDIDATE TOOLS APPLY:
//
//	Bayesian, with weakly informative priors -- YES, this is the right tool.
//	A rate with a Beta prior degrades gracefully: at n=0 the posterior IS the
//	prior (an honest statement of belief), and each label moves it. It also
//	lets engineering knowledge in, which is the real point: "a disk under 5%
//	free is usually worth knowing" is not a guess, it is domain knowledge that
//	predates any label on this machine.
//
//	Nonparametric interval estimates -- YES, as the frequentist cross-check.
//	The Wilson score interval and the Clopper-Pearson/Jeffreys interval behave
//	sanely at tiny n where the normal approximation (p +/- 1.96*sqrt(p(1-p)/n))
//	produces intervals that extend past 0 or 1, or collapse to zero width when
//	p is 0 or 1. The rule of three gives a usable bound from zero events.
//
//	Fuzzy logic -- NO, and this is a considered refusal rather than an
//	oversight. Fuzzy membership would give graded truth ("the disk is somewhat
//	full", mu=0.6), but mu=0.6 is not a probability, carries no sample size,
//	and cannot be checked against outcomes -- there is nothing to calibrate.
//	Worse, it reintroduces exactly the judgement we removed from the model: a
//	graded membership has to be defuzzified into a decision, and that
//	threshold is the same arbitrary cut we started with, now harder to audit.
//	The stance ladder already does crisp discretisation that Go owns and a
//	human can read. Fuzziness belongs in the CONFIDENCE, which is what the
//	Bayesian interval expresses honestly.
package signal

import (
	"fmt"
	"math"
	"sort"
)

// Beta is a Beta(alpha, beta) distribution over a rate.
//
// Used as a conjugate prior for a binomial rate: observing s successes and f
// failures updates Beta(a,b) to Beta(a+s, b+f). That one line is why Bayesian
// is the right choice here -- no sampler, no MCMC, just addition.
type Beta struct{ Alpha, Beta float64 }

// PseudoCount is how many observations the prior is worth.
//
// Reported alongside every prior so the operator can see how much real data it
// takes to overrule a guess. A prior worth 4 observations is overruled by 10
// labels; a prior worth 400 would quietly dominate forever, which would be
// smuggling an assumption in as a measurement.
func (b Beta) PseudoCount() float64 { return b.Alpha + b.Beta }

func (b Beta) Mean() float64 {
	if b.Alpha+b.Beta == 0 {
		return math.NaN()
	}
	return b.Alpha / (b.Alpha + b.Beta)
}

// Update applies observed successes and failures.
func (b Beta) Update(successes, failures int) Beta {
	return Beta{b.Alpha + float64(successes), b.Beta + float64(failures)}
}

// CredibleInterval returns the central (1-2*tail) interval, e.g. tail=0.025
// for 95%. Computed by inverting the regularised incomplete beta function
// numerically -- bisection, because this runs once per report and clarity
// beats speed.
func (b Beta) CredibleInterval(tail float64) (lo, hi float64) {
	if b.Alpha <= 0 || b.Beta <= 0 {
		return math.NaN(), math.NaN()
	}
	return betaQuantile(b.Alpha, b.Beta, tail), betaQuantile(b.Alpha, b.Beta, 1-tail)
}

// betaQuantile inverts the Beta CDF by bisection.
func betaQuantile(a, bb, p float64) float64 {
	if p <= 0 {
		return 0
	}
	if p >= 1 {
		return 1
	}
	lo, hi := 0.0, 1.0
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		if betaCDF(a, bb, mid) < p {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

// betaCDF is the regularised incomplete beta function I_x(a,b), by continued
// fraction (Lentz). Standard Numerical-Recipes shape.
func betaCDF(a, b, x float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	lbeta := lgamma(a+b) - lgamma(a) - lgamma(b)
	front := math.Exp(lbeta + a*math.Log(x) + b*math.Log(1-x))
	// The continued fraction converges fast for x < (a+1)/(a+b+2); otherwise
	// use the symmetry I_x(a,b) = 1 - I_{1-x}(b,a).
	if x > (a+1)/(a+b+2) {
		return 1 - betaCDF(b, a, 1-x)
	}
	const tiny = 1e-30
	f, c, d := 1.0, 1.0, 0.0
	for i := 0; i <= 300; i++ {
		m := i / 2
		var num float64
		switch {
		case i == 0:
			num = 1.0
		case i%2 == 0:
			fm := float64(m)
			num = (fm * (b - fm) * x) / ((a + 2*fm - 1) * (a + 2*fm))
		default:
			fm := float64(m)
			num = -((a + fm) * (a + b + fm) * x) / ((a + 2*fm) * (a + 2*fm + 1))
		}
		d = 1 + num*d
		if math.Abs(d) < tiny {
			d = tiny
		}
		d = 1 / d
		c = 1 + num/c
		if math.Abs(c) < tiny {
			c = tiny
		}
		f *= c * d
		if math.Abs(1-c*d) < 1e-12 {
			break
		}
	}
	return front * (f - 1) / a
}

func lgamma(x float64) float64 { v, _ := math.Lgamma(x); return v }

// WilsonInterval is the frequentist cross-check: a nonparametric score
// interval that stays inside [0,1] and has sane width at small n.
//
// Reported next to the Bayesian interval precisely because they disagree in an
// informative way. When the two differ a lot, the answer is being driven by
// the prior rather than the data, and the report should say so rather than
// present one number as though the choice did not matter.
func WilsonInterval(successes, n int, z float64) (lo, hi float64) {
	if n == 0 {
		return math.NaN(), math.NaN()
	}
	p := float64(successes) / float64(n)
	fn := float64(n)
	den := 1 + z*z/fn
	centre := (p + z*z/(2*fn)) / den
	half := (z / den) * math.Sqrt(p*(1-p)/fn+z*z/(4*fn*fn))
	return math.Max(0, centre-half), math.Min(1, centre+half)
}

// RuleOfThree bounds a rate after observing ZERO events in n trials.
//
// With no failures in n trials, the 95% upper bound on the failure rate is
// about 3/n. This is the honest answer to "the ghost has never missed
// anything" -- after 40 quiet periods the miss rate could still be 7%, which
// is a long way from the zero the raw count suggests.
func RuleOfThree(n int) float64 {
	if n <= 0 {
		return math.NaN()
	}
	return 3.0 / float64(n)
}

// ---------------------------------------------------------------- threshold priors

// ThresholdPrior is engineering knowledge about one threshold, written down as
// a distribution so data can argue with it.
//
// WHY THIS IS LEGITIMATE AND NOT CHEATING. "A disk under 5% free usually
// matters; a disk under 15% usually does not" is not an opinion extracted from
// this machine's labels -- it is knowledge about disks that predates the
// ghost. Refusing to use it, and instead reporting "precision undefined" for a
// year, discards information for the sake of a purity that helps nobody.
//
// The discipline that keeps it honest:
//   - every prior states its PseudoCount, so you can see what overrules it
//   - PseudoCount is deliberately small (a handful), so ~10 real labels win
//   - the report prints prior and posterior side by side, so a number that has
//     not moved is visibly still a guess
type ThresholdPrior struct {
	Sensor string
	Field  string
	// At is the threshold value; Below says which side is the alarming one.
	At    float64
	Below bool
	// Prior over P(this period actually mattered | threshold crossed).
	Prior Beta
	Why   string
}

// Priors are weakly informative, and each Why is the argument for the number.
//
// These are MINE, not the operator's, and they are deliberately weak. If one
// looks wrong, it probably is: change it, and say why in the Why field.
var thresholdPriors = []ThresholdPrior{
	{
		Sensor: "disk", Field: "free_pct", At: 5, Below: true,
		// Beta(3,1): mean 0.75, worth 4 observations.
		Prior: Beta{3, 1},
		Why: "under 5% free, Windows update and hibernation start failing and " +
			"a write can fail outright; usually worth knowing, so the mass sits high",
	},
	{
		Sensor: "disk", Field: "free_pct", At: 15, Below: true,
		// Beta(1,5): mean 0.17, worth 6 observations.
		Prior: Beta{1, 5},
		Why: "15% free on a laptop is comfortable for weeks; a warning here is " +
			"usually noise, which is why the default threshold is the suspect one",
	},
	{
		Sensor: "memory", Field: "used_pct", At: 90, Below: false,
		Prior: Beta{1, 3},
		Why: "sustained high memory is normal with a browser open; it matters " +
			"only if it coincides with swapping, which this sensor cannot see",
	},
	{
		Sensor: "uptime", Field: "reboot_pending", At: 1, Below: false,
		Prior: Beta{1, 4},
		Why: "a pending reboot is real but rarely urgent, and repeating it is " +
			"the nagging failure mode; low prior, raise it only if a missed " +
			"reboot ever actually costs something",
	},
	{
		Sensor: "winget_outdated", Field: "count", At: 20, Below: false,
		Prior: Beta{1, 9},
		Why: "a long upgrade list is the steady state on this machine, not an " +
			"event; near-zero prior, and the labels so far agree",
	},
}

// PriorFor returns the prior for a sensor threshold, if one is written down.
func PriorFor(sensor, field string) (ThresholdPrior, bool) {
	for _, p := range thresholdPriors {
		if p.Sensor == sensor && p.Field == field {
			return p, true
		}
	}
	return ThresholdPrior{}, false
}

// AllPriors returns the priors, sensor-ordered, for the report.
func AllPriors() []ThresholdPrior {
	out := append([]ThresholdPrior(nil), thresholdPriors...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Sensor != out[j].Sensor {
			return out[i].Sensor < out[j].Sensor
		}
		return out[i].At < out[j].At
	})
	return out
}

// PosteriorRate combines a prior with observed labels.
type PosteriorRate struct {
	Prior     Beta
	Posterior Beta
	N         int
	Mattered  int
	// CredLo/CredHi is the 95% credible interval of the POSTERIOR.
	CredLo, CredHi float64
	// WilsonLo/WilsonHi is the frequentist interval from the data ALONE, so
	// the two can be compared.
	WilsonLo, WilsonHi float64
	// PriorDominates is true when the prior still carries most of the weight.
	PriorDominates bool
}

// Posterior updates a prior with labelled outcomes for one sensor.
func Posterior(prior Beta, mattered, total int) PosteriorRate {
	didNot := total - mattered
	post := prior.Update(mattered, didNot)
	lo, hi := post.CredibleInterval(0.025)
	wlo, whi := WilsonInterval(mattered, total, 1.96)
	return PosteriorRate{
		Prior: prior, Posterior: post, N: total, Mattered: mattered,
		CredLo: lo, CredHi: hi, WilsonLo: wlo, WilsonHi: whi,
		PriorDominates: float64(total) < prior.PseudoCount(),
	}
}

// Describe renders the comparison in words, because the point of all this is
// that the operator can tell a guess from a measurement.
func (p PosteriorRate) Describe() string {
	if p.N == 0 {
		return fmt.Sprintf(
			"no labels yet, so this is the PRIOR ONLY: %.0f%% (worth %.0f observations) -- a stated belief, not a measurement",
			p.Prior.Mean()*100, p.Prior.PseudoCount())
	}
	s := fmt.Sprintf("%d of %d mattered; posterior %.0f%% [%.0f%%-%.0f%%]",
		p.Mattered, p.N, p.Posterior.Mean()*100, p.CredLo*100, p.CredHi*100)
	if !math.IsNaN(p.WilsonLo) {
		s += fmt.Sprintf("; data alone (Wilson) [%.0f%%-%.0f%%]", p.WilsonLo*100, p.WilsonHi*100)
	}
	if p.PriorDominates {
		s += fmt.Sprintf("; THE PRIOR STILL DOMINATES (%d %s vs %.0f pseudo-observations)",
			p.N, plural(p.N, "label"), p.Prior.PseudoCount())
	}
	return s
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}
