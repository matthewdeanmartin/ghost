package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/signal"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// cmdSignal reports whether the ghost's alerting is worth receiving.
//
// Distinct from ghostbench, which measures whether a MODEL can read a document.
// This measures whether the GHOST's alerts deserve an interruption. A good
// model wired to a bad threshold produces beautifully worded noise and
// ghostbench would score it 9/10 throughout.
func cmdSignal(ctx context.Context, cfg *config.Config) int {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: ghost signal <report|label>")
		return exitConfig
	}
	switch os.Args[2] {
	case "report":
		return signalReport(ctx, cfg)
	case "label":
		return signalLabel(ctx, cfg)
	default:
		fmt.Fprintf(os.Stderr, "unknown: %q\n", os.Args[2])
		return exitConfig
	}
}

func signalReport(ctx context.Context, cfg *config.Config) int {
	fs := flag.NewFlagSet("signal report", flag.ExitOnError)
	days := fs.Int("days", 90, "window in days")
	fs.Parse(os.Args[3:])

	st, err := store.Open(cfg.DBPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	defer st.Close()

	rows, nOperator, nInferred, err := st.LabelledOutcomes(ctx, *days)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	outcomes := make([]signal.Outcome, 0, len(rows))
	for _, r := range rows {
		outcomes = append(outcomes, signal.Outcome{
			Alerted: r.Alerted, Mattered: r.Mattered, Sensor: r.Sensor, RunID: r.RunID,
		})
	}

	var costs *signal.Costs
	if cfg.Signal.CostOfMissedProblem > 0 && cfg.Signal.CostOfFalseAlarm > 0 {
		costs = &signal.Costs{
			FalseNegative: cfg.Signal.CostOfMissedProblem,
			FalsePositive: cfg.Signal.CostOfFalseAlarm,
		}
	}
	rep := signal.Summarize(outcomes, costs)
	m := rep.Matrix

	fmt.Printf("signal quality, last %d days\n\n", *days)
	fmt.Printf("  periods            %d\n", m.Total())
	fmt.Printf("  labels             %d by the operator, %d inferred", nOperator, nInferred)
	if nInferred > 0 {
		// Never pooled: an automatically-derived label must not be mistaken for
		// a human judgement when statistics are computed.
		fmt.Printf("  (reported separately, never pooled)")
	}
	fmt.Println()
	fmt.Printf("  base rate          %s   (how often anything actually mattered)\n", pct(rep.BaseRate))
	fmt.Println()
	fmt.Println("  confusion matrix")
	fmt.Printf("    alerted, mattered      %4d   true positive\n", m.TruePositive)
	fmt.Printf("    alerted, did not       %4d   FALSE ALARM -- this is alert fatigue\n", m.FalsePositive)
	fmt.Printf("    silent, mattered       %4d   MISSED -- this is the dangerous cell\n", m.FalseNegative)
	fmt.Printf("    silent, did not        %4d   the 99%%\n", m.TrueNegative)
	fmt.Println()
	fmt.Println("  the metrics that survive an imbalanced base rate")
	fmt.Printf("    precision          %s   of the alerts sent, how many mattered\n", num(rep.Precision))
	fmt.Printf("    recall             %s   of what mattered, how much was caught\n", num(rep.Recall))
	fmt.Printf("    MCC                %s   one honest number; 0 = no better than chance\n", num(rep.MCC))
	fmt.Printf("    F2                 %s   recall weighted twice precision\n", num(rep.F2))
	fmt.Printf("    informedness       %s   recall + specificity - 1\n", num(rep.Informedness))
	fmt.Println()
	fmt.Println("  what the operator actually feels")
	fmt.Printf("    alerts per run     %s\n", num(rep.AlertRate))
	if !math.IsInf(rep.NNA, 0) {
		fmt.Printf("    letters per real problem  %.1f\n", rep.NNA)
	} else {
		fmt.Printf("    letters per real problem  (no true positives yet)\n")
	}
	if rep.CostsProvided {
		fmt.Printf("    expected cost/run  %.2f   (miss=%.0f, false alarm=%.0f)\n",
			rep.ExpectedCost, cfg.Signal.CostOfMissedProblem, cfg.Signal.CostOfFalseAlarm)
	}
	fmt.Println()
	// Accuracy is printed ONLY beside its own refutation.
	fmt.Println("  the misleading one, shown so it cannot mislead")
	fmt.Printf("    accuracy           %s\n", num(rep.Accuracy))
	fmt.Printf("    a ghost that NEVER ALERTS scores %s on that same metric\n",
		num(1-rep.BaseRate))
	// PRIORS, AND WHETHER THE DATA HAS MOVED THEM YET.
	//
	// This section is the answer to "what do we do while real data is scarce".
	// Each line shows a stated belief, the labels gathered against it, and a
	// credible interval -- so a guess is visibly a guess until it stops being
	// one. The frequentist Wilson interval sits beside it as a cross-check:
	// when the two disagree the prior is doing the work, and that is worth
	// seeing rather than hiding behind a single number.
	fmt.Println("  priors, and whether labels have moved them")
	for _, pr := range signal.AllPriors() {
		var mattered, total int
		for _, o := range outcomes {
			if o.Sensor == pr.Sensor {
				total++
				if o.Mattered {
					mattered++
				}
			}
		}
		post := signal.Posterior(pr.Prior, mattered, total)
		side := "above"
		if pr.Below {
			side = "below"
		}
		fmt.Printf("    %s %s %s %g\n", pr.Sensor, pr.Field, side, pr.At)
		fmt.Printf("      %s\n", post.Describe())
		fmt.Printf("      why: %s\n", pr.Why)
	}
	fmt.Println()

	// THE HONEST ANSWER TO "HAS THE GHOST EVER MISSED ANYTHING".
	//
	// Zero misses is not a miss rate of zero. The rule of three turns "never
	// happened in n periods" into a bound, which is the only defensible thing
	// to say from an absence of events.
	if m.FalseNegative == 0 && m.Total() > 0 {
		b := signal.RuleOfThree(m.Total())
		fmt.Printf("  no misses recorded in %d periods -- but that bounds the miss\n", m.Total())
		fmt.Printf("    rate at about %.1f%% (rule of three), not at zero\n", b*100)
		fmt.Println()
	}
	if len(rep.Caveats) > 0 {
		fmt.Println()
		fmt.Println("  CAVEATS")
		for _, c := range rep.Caveats {
			fmt.Printf("    - %s\n", c)
		}
	}
	if m.Total() == 0 {
		fmt.Println()
		fmt.Println("  Nothing to measure yet. Label some findings:")
		fmt.Println("    ghost signal label <finding-id> <yes|no> [note]")
	}
	return exitOK
}

func num(f float64) string {
	if math.IsNaN(f) {
		// "undefined", never 0.00 or 1.00. No measurement is not a measurement
		// of zero -- the same discipline as void detection.
		return "undefined"
	}
	return fmt.Sprintf("%8.3f", f)
}

func pct(f float64) string {
	if math.IsNaN(f) {
		return "undefined"
	}
	return fmt.Sprintf("%7.2f%%", f*100)
}

func signalLabel(ctx context.Context, cfg *config.Config) int {
	if len(os.Args) < 5 {
		fmt.Fprintln(os.Stderr,
			"usage: ghost signal label <finding-id> <yes|no> [note]\n"+
				"  yes = this was worth telling me\n"+
				"  no  = this was noise")
		return exitConfig
	}
	var id int64
	if _, err := fmt.Sscanf(os.Args[3], "%d", &id); err != nil {
		fmt.Fprintf(os.Stderr, "bad finding id %q\n", os.Args[3])
		return exitConfig
	}
	var mattered bool
	switch os.Args[4] {
	case "yes", "y", "1":
		mattered = true
	case "no", "n", "0":
		mattered = false
	default:
		fmt.Fprintf(os.Stderr, "say yes or no, not %q\n", os.Args[4])
		return exitConfig
	}
	note := ""
	if len(os.Args) > 5 {
		note = os.Args[5]
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	defer st.Close()
	if err := st.InsertLabel(ctx, id, mattered, note); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	fmt.Printf("labelled finding %d: mattered=%t\n", id, mattered)
	return exitOK
}
