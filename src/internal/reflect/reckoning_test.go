package reflect

import (
	"strings"
	"testing"
)

func TestParseReckoning(t *testing.T) {
	r, err := ParseReckoning("note: A quiet week, C: kept sliding.\ndigest: C: loses about a gigabyte a day.\nThe battery holds.")
	if err != nil || r.Note != "A quiet week, C: kept sliding." || !strings.Contains(r.Digest, "battery holds") {
		t.Fatalf("%+v %v", r, err)
	}
	for _, bad := range []string{"digest: only", "note: only", "digest: x\nnote: y", "note:\ndigest: x"} {
		if _, err := ParseReckoning(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestReckoningValidate(t *testing.T) {
	entry := "Ghost (m, t=0.00): disk C: fell from 12% to 8% free over two days, which is faster than last week"
	charter := "You're the ghost of this machine. You talk about it in the first person, plainly and briefly."
	ctx := charter + "\n- " + entry + "\n"
	entries := []string{entry}
	ok := Reckoning{Note: "A week of a shrinking C: drive.",
		Digest: "C: is the thing to watch: the diary says it " + "fell from 12% to 8% free over two days, which is faster than last week" +
			", and I suspect the browser cache, because it grew alongside it every time I looked this week."}
	if err := ok.Validate(ctx, entries); err != nil {
		t.Errorf("a digest quoting an entry inside its own thought was refused: %v", err)
	}
	pasted := Reckoning{Note: "Week.", Digest: entry}
	if err := pasted.Validate(ctx, entries); err == nil {
		t.Error("a digest that is one pasted entry was accepted")
	}
	self := Reckoning{Note: "Week.", Digest: "Reminder: " + charter}
	if err := self.Validate(ctx, entries); err == nil {
		t.Error("a digest copying the charter was accepted")
	}
	if !strings.Contains(ReckoningPrompt("me", "", nil, Week{}), "first reckoning") {
		t.Error("first reckoning not marked")
	}
}

func TestReckoningMayAskToAmendTheCharter(t *testing.T) {
	r, err := ParseReckoning("note: A week.\ncharter: I keep an eye on C: in autumn.\ndigest: C: fills.\nIt recovers.")
	if err != nil {
		t.Fatal(err)
	}
	if r.Charter != "I keep an eye on C: in autumn." || r.Digest != "C: fills.\nIt recovers." || r.Note != "A week." {
		t.Errorf("%+v", r)
	}
	// After the digest, it is still taken out of it.
	r, _ = ParseReckoning("note: A week.\ndigest: C: fills.\ncharter: later line")
	if r.Charter != "later line" || strings.Contains(r.Digest, "charter") {
		t.Errorf("%+v", r)
	}
	if !strings.Contains(ReckoningPrompt("me", "", nil, Week{}), `"charter:"`) {
		t.Error("the prompt does not offer the charter line")
	}
	long := Reckoning{Note: "n", Digest: "d", Charter: strings.Repeat("x", MaxCharterLine+1)}
	if long.Validate("", nil) == nil {
		t.Error("an overlong charter line was accepted")
	}
}
