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
