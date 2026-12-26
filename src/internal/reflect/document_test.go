package reflect

import (
	"strings"
	"testing"
)

func TestStructuredReflectionKeepsProseAndBoundsMemoryActions(t *testing.T) {
	raw := `{"note":"A: recovered!","diary":"It said \"OK\".","to_self":"Check again.","done":[{"id":12,"why":"Verified."}]}`
	d, err := Parse(raw)
	if err != nil || d.Note != "A: recovered!" || d.Diary != `It said "OK".` || len(d.Done) != 1 || d.Done[0].ID != 12 {
		t.Fatal(d, err)
	}
	for _, bad := range []string{`{"note":"x"}`, `{"note":"x","diary":"day"} extra`} {
		if _, err := Parse(bad); err == nil {
			t.Fatal(bad)
		}
	}
	if strings.Contains(DocumentGrammar(nil), "item ::=") || !strings.Contains(DocumentGrammar([]Note{{ID: 12}}), `id ::= "12"`) {
		t.Fatal("the grammar offered unseen reminders")
	}
}

func TestOlderLabelVariantsKeepTheWordsIntact(t *testing.T) {
	d, err := Parse("**NOTE FOR CORRESPONDENT:**\nDrive A: recovered!\n\n**Diary Entry (Ghost):**\nI'll keep its name, A:, as written.")
	if err != nil || d.Note != "Drive A: recovered!" || d.Diary != "I'll keep its name, A:, as written." {
		t.Fatal(d, err)
	}
}

func TestStructuredReckoningCarriesItsOptionalAmendment(t *testing.T) {
	r, err := ParseReckoning(`{"note":"Space recovered.","digest":"The archive finished.","charter":"I check the verification result."}`)
	if err != nil || r.Digest != "The archive finished." || r.Charter != "I check the verification result." {
		t.Fatal(r, err)
	}
	if _, err := ParseReckoning(`{"note":"Space recovered."}`); err == nil {
		t.Fatal("missing digest")
	}
}

func TestShortGenerationReservesSpaceForBothParagraphs(t *testing.T) {
	g := BudgetedDocumentGrammar([]Note{{ID: 7}}, 96)
	for _, part := range []string{"char{1,64}", "char{1,96}", "char{1,48}", `id ::= "7"`} {
		if !strings.Contains(g, part) {
			t.Fatal(g)
		}
	}
}

// A hosted model copies the "#1" it was shown. It used to cost the whole reply.
func TestReminderNumbersComeInSeveralForms(t *testing.T) {
	for id, want := range map[string]int64{`1`: 1, `"1"`: 1, `"#1"`: 1, `"the first"`: 0, `null`: 0} {
		r, err := Parse(`{"note":"n","diary":"d","done":[{"id":` + id + `,"why":"over"}]}`)
		if err != nil || len(r.Done) != 1 || r.Done[0].ID != want || r.Done[0].Why != "over" {
			t.Fatal(id, r, err)
		}
	}
}

// A line break is folded. It used to cost the whole reply.
func TestLineBreaksAreFolded(t *testing.T) {
	r, err := Parse(`{"note":"Two\n\nparts.","diary":"day\n- one\n- two","to_self":"look\nagain"}`)
	if err != nil || r.Note != "Two parts." || r.Diary != "day - one - two" || r.ToSelf != "look again" {
		t.Fatal(r, err)
	}
}
