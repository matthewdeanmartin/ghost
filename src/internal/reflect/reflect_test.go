package reflect

import (
	"strings"
	"testing"
)

func TestFitKeepsCharterAndToday(t *testing.T) {
	p := Past{Self: "my charter", Recent: []string{"latest diary", strings.Repeat("old ", 100)}, Ledger: []string{"ledger"}}
	facts := Facts{Lines: []string{"current observation"}}
	count := func(s string) (int, error) { return len(strings.Fields(s)) + 50, nil }
	prompt, err := Fit(p, facts, 110, count)
	if err != nil || !strings.Contains(prompt, p.Self) || !strings.Contains(prompt, "current observation") || !strings.Contains(prompt, "latest diary") || !strings.Contains(prompt, "outside this waking") || strings.Contains(prompt, "old old") {
		t.Fatalf("fit: %v, %q", err, prompt)
	}
	if _, err := Fit(p, facts, 10, count); err == nil {
		t.Fatal("oversized required context accepted")
	}
}

func TestValidateQuotingVersusCopying(t *testing.T) {
	obs := "disk C: has 8.1% free, below the 10% warning level, and has been falling for a week"
	charter := "You're the ghost of this machine, and this is your quiet moment after a look around the place tonight."
	ctx := charter + "\nobservations:\n  " + obs + "\n"
	today := []string{obs}
	note := "Disk is the one to watch."

	quoted := Result{Note: note, Diary: "Tonight I noted that " + obs +
		". I think the browser cache is the likeliest culprit, and next time I wake I want to see whether it keeps sliding at the same pace or levels off."}
	if err := quoted.Validate(ctx, today); err != nil {
		t.Errorf("a quote inside a longer thought was refused: %v", err)
	}
	copied := Result{Note: note, Diary: obs + ", noted."}
	if err := copied.Validate(ctx, today); err == nil {
		t.Error("a diary that is mostly a copied observation was accepted")
	}
	self := Result{Note: note, Diary: "As I wrote: " + charter}
	if err := self.Validate(ctx, today); err == nil {
		t.Error("a diary copying the charter was accepted")
	}
}
