package finding

import (
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/runbook"
)

func TestRecoveryRequestIncludesProcedureAndOnlyOfferedChoices(t *testing.T) {
	book, err := runbook.Load("")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range runbook.Workflows {
		e, ok := book.Lookup(w.Sensor, runbook.StanceAct)
		if !ok {
			t.Fatal(w.Sensor)
		}
		offered := map[string]runbook.Response{}
		for _, r := range e.Options() {
			offered[r.ID] = r
		}
		prompt, _ := MailRequest(w.Sensor, "warning", "reader", "measured", offered)
		for _, detail := range []string{w.Problem, w.Guard, w.Repair, w.Verify} {
			if !strings.Contains(prompt, detail) {
				t.Errorf("%s missing %q", w.Sensor, detail)
			}
		}
		d, err := ParseMail("write Service unavailable\npropose "+w.Action, w.Sensor, "warning", offered)
		if err != nil || d.Action != w.Action {
			t.Fatalf("%s: %+v %v", w.Sensor, d, err)
		}
	}
}
