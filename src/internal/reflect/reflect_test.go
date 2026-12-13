package reflect

import (
	"strings"
	"testing"
)

func TestFitKeepsCharterAndToday(t *testing.T) {
	p := Past{Self: "my charter", Recent: []string{strings.Repeat("old ", 100), "latest diary"}, Ledger: []string{"ledger"}}
	facts := Facts{Lines: []string{"current observation"}}
	count := func(s string) (int, error) { return len(strings.Fields(s)) + 50, nil }
	prompt, err := Fit(p, facts, 200, count)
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
	transformed := Result{Note: note, Diary: charter + " My next check will be the disk."}
	if err := transformed.Validate(ctx, today); err != nil {
		t.Fatalf("substantial quotation with a new thought: %v", err)
	}
	copied := Result{Note: note, Diary: obs + ", noted."}
	if err := copied.Validate(ctx, today); err == nil {
		t.Error("a diary that is mostly a copied observation was accepted")
	}
	self := Result{Note: note, Diary: "Echo: " + charter}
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
	long := Result{Note: strings.Repeat("long ", 150), Diary: strings.Repeat("thought ", 140)}
	if err := long.Validate("", nil); err != nil {
		t.Fatal(err)
	}
	long.Note = strings.Repeat("context ", 20)
	if err := long.Validate(long.Note, nil); err != nil || long.Note != "" {
		t.Fatal("echoed note cost the diary")
	}

}

// S24: two wakings in a row share everything up to the end of the first's
// diary, so the second reads only its new tail fresh. Newest first, the new
// entry landed right after the digest and broke the prefix there.
func TestNextWakingExtendsThePrefix(t *testing.T) {
	one := Past{Self: "my charter", Digest: "what I know", Recent: []string{"monday", "tuesday"},
		Ledger: []string{"run 2"}, Notes: []Note{{ID: 1, When: "2026-12-08", Body: "check C:"}}}
	two := one
	two.Recent = append(append([]string{}, one.Recent...), "wednesday")
	two.Ledger = []string{"run 3", "run 2"}
	a := Prompt(one, Facts{Lines: []string{"today one"}})
	b := Prompt(two, Facts{Lines: []string{"today two"}})
	diaryEnd := strings.Index(a, "- tuesday\n") + len("- tuesday\n")
	if !strings.HasPrefix(b, a[:diaryEnd]) {
		t.Fatalf("the second waking does not extend the first's prefix:\n%s\n----\n%s", a[:diaryEnd], b)
	}
}

// S24: Granite 4.1 writes its labels in Markdown, sometimes alone on their
// line, and copies the diary's own header into its entry. Each of these was
// refused before; MiniCPM's plain one-liners must read as they always did.
func TestParseReadsMarkdownLabels(t *testing.T) {
	cases := []struct{ name, in, note, diary string }{
		{"plain", "note: Disk is fine.\ndiary: A quiet night.", "Disk is fine.", "A quiet night."},
		{"plain with stray lines after", "note: Disk is fine.\ndiary: A quiet night.\nThat is all.", "Disk is fine.", "A quiet night."},
		{"bold, text below", "**note:**  \nDisk is fine.\n\n**diary:**  \nA quiet night.", "Disk is fine.", "A quiet night."},
		{"bold, inline", "**Note**: Disk is fine.\n**Diary:** A quiet night.", "Disk is fine.", "A quiet night."},
		{"heading", "### Note:\nDisk is fine.\n### Diary:\nA quiet night.", "Disk is fine.", "A quiet night."},
		{"copied header", "note: Disk is fine.\ndiary: 2026-12-10 01:45Z Ghost (some-model, t=0.00): A quiet night.", "Disk is fine.", "A quiet night."},
		{"copied header with a dash", "note: Disk is fine.\ndiary: 2026-12-09 16:08Z – Ghost (some-model, t=0.00): A quiet night.", "Disk is fine.", "A quiet night."},
		{"copied stamp only", "note: Disk is fine.\ndiary: 2026-12-09 16:07:24Z A quiet night.", "Disk is fine.", "A quiet night."},
	}
	for _, c := range cases {
		r, err := Parse(c.in)
		if err != nil || r.Note != c.note || r.Diary != c.diary {
			t.Errorf("%s: got note %q diary %q err %v", c.name, r.Note, r.Diary, err)
		}
	}
	if _, err := Parse("**note:** fine\n**diary:**\n2026-12-10 01:45Z Ghost (m):"); err == nil {
		t.Error("a diary that was only a copied header was accepted")
	}
}

// S24: the reckoning reads Markdown labels too, without keeping the marks.
func TestParseReckoningReadsMarkdownLabels(t *testing.T) {
	for _, in := range []string{
		"note: A steady week.\ndigest: C: fills in bursts.",
		"**note:** A steady week.\n\n**digest:**\nC: fills in bursts.",
		"**Note**: A steady week.\n### Digest:\nC: fills in bursts.",
	} {
		r, err := ParseReckoning(in)
		if err != nil || r.Note != "A steady week." || r.Digest != "C: fills in bursts." {
			t.Errorf("%q: got %+v, %v", in, r, err)
		}
	}
	r, _ := ParseReckoning("**charter:** I keep short letters.\nnote: n\ndigest: d")
	if r.Charter != "I keep short letters." {
		t.Errorf("bold charter line: got %q", r.Charter)
	}
}
