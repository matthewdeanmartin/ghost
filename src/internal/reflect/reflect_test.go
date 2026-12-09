package reflect

import (
	"strings"
	"testing"
)

func TestFitKeepsCharterAndToday(t *testing.T) {
	p := Past{Self: "my charter", Recent: []string{"latest diary", strings.Repeat("old ", 100)}, Ledger: []string{"ledger"}}
	facts := Facts{Lines: []string{"current observation"}}
	count := func(s string) (int, error) { return len(strings.Fields(s)) + 50, nil }
	prompt, err := Fit(p, facts, 135, count)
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

func TestNotesToSelfInAndOut(t *testing.T) {
	without := Prompt(Past{Self: "me"}, Facts{})
	if strings.Contains(without, HeadNotes) || strings.Contains(without, "done: #") || !strings.Contains(without, `"to self:"`) {
		t.Errorf("no notes: the section and the done line should be absent, to self offered:\n%s", without)
	}
	with := Prompt(Past{Self: "me", Notes: []Note{{ID: 7, When: "2026-12-09", Body: "check C:\nagain"}}}, Facts{})
	if !strings.Contains(with, HeadNotes+"\n\n- #7 (2026-12-09) check C: again\n") || !strings.Contains(with, `"done: #"`) {
		t.Errorf("notes section:\n%s", with)
	}
	if strings.Index(with, HeadNotes) > strings.Index(with, HeadToday) {
		t.Error("notes after today")
	}
	r, err := Parse("note: n\ndiary: d\nto self: look at C: tomorrow\ndone: #7 C: recovered\ndone: 9\ndone: soon")
	if err != nil {
		t.Fatal(err)
	}
	if r.ToSelf != "look at C: tomorrow" || len(r.Done) != 2 || r.Done[0] != (Done{7, "C: recovered"}) || r.Done[1] != (Done{9, "(no reason given)"}) {
		t.Errorf("parsed %+v", r)
	}
	long := Result{Note: "n", Diary: "d", ToSelf: strings.Repeat("x", MaxToSelf+1)}
	if long.Validate("", nil) == nil {
		t.Error("an overlong note to self was accepted")
	}
}
