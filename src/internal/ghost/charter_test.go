package ghost

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestCharterChangesOnlyByApproval(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "note: A week.\ndiary: d\ncharter: I watch C: in autumn.\ndigest: C: fills in autumn.", &asked)
	out, err := g.Run(ctx, "manual")
	if err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(g.Cfg.BuddhaPath())
	if _, err := g.Reckon(ctx, out.RunID); err != nil {
		t.Fatal(err)
	}
	ps, _ := st.Proposals(ctx, true, 0)
	if len(ps) != 1 || ps[0].Action != "amend_charter" || !strings.Contains(ps[0].Rationale, "+ - I watch C: in autumn.") {
		t.Fatalf("proposals: %+v", ps)
	}
	// Proposed is not approved: a wake-up changes nothing.
	if _, err := g.Run(ctx, "manual"); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile(g.Cfg.BuddhaPath()); string(now) != string(before) {
		t.Fatal("the charter changed without approval")
	}
	p := ps[0]
	if err := st.Decide(ctx, p.ID, "approved", "", store.RationaleHash(p.Action, p.Params, p.Rationale)); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Run(ctx, "manual"); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(g.Cfg.BuddhaPath())
	if !strings.HasSuffix(string(after), "## What I have learned\n\n- I watch C: in autumn.\n") || !strings.HasPrefix(string(after), string(before[:len(before)-1])) {
		t.Errorf("charter after approval:\n%s", after)
	}
	if todo, _ := st.ApprovedToDo(ctx, "amend_charter"); len(todo) != 0 {
		t.Error("applied, but still to do: it would be applied again")
	}

	// A second request, approved, but the operator edited the charter by
	// hand meanwhile: their text wins.
	if _, err := g.Reckon(ctx, out.RunID); err != nil {
		t.Fatal(err)
	}
	ps, _ = st.Proposals(ctx, true, 0)
	p = ps[0]
	st.Decide(ctx, p.ID, "approved", "", store.RationaleHash(p.Action, p.Params, p.Rationale))
	hand := string(after) + "\nA line the operator wrote.\n"
	os.WriteFile(g.Cfg.BuddhaPath(), []byte(hand), 0o600)
	if _, err := g.Run(ctx, "manual"); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile(g.Cfg.BuddhaPath()); string(now) != hand {
		t.Errorf("a hand edit was overwritten:\n%s", now)
	}
	if todo, _ := st.ApprovedToDo(ctx, "amend_charter"); len(todo) != 0 {
		t.Error("the refusal was not recorded")
	}
}
