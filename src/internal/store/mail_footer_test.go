package store

import (
	"context"
	"testing"
)

func TestPendingMailFooterTracksThisRun(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	for _, run := range []string{"this", "other"} {
		if err := s.StartRun(ctx, run, "manual"); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want bool) {
		t.Helper()
		v, err := s.HasPendingProposalForRun(ctx, "this")
		if err != nil || v != want {
			t.Fatal(v, err)
		}
	}
	add := func(run, expires string) int64 {
		t.Helper()
		id, err := s.InsertProposal(ctx, Proposal{RunID: run, Kind: "ghost_action", Action: "start_docker", Params: "{}", Rationale: "Restart", ExpiresAt: expires})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	add("other", "")
	add("this", "2000-01-01T00:00:00Z")
	check(false)
	id := add("this", "")
	check(true)
	hash := RationaleHash("start_docker", "{}", "Restart")
	if err := s.Decide(ctx, id, "deferred", "", hash); err != nil {
		t.Fatal(err)
	}
	check(true)
	if err := s.Decide(ctx, id, "approved", "", hash); err != nil {
		t.Fatal(err)
	}
	check(false)
}
