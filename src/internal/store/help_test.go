package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestHelpSpend(t *testing.T) {
	s, e := Open(filepath.Join(t.TempDir(), "test.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	ctx := context.Background()
	now := time.Date(2030, 3, 1, 1, 0, 0, 0, time.FixedZone("local", -5*3600))
	for _, age := range []int{30, 29, 1, 0} {
		id, err := s.ReserveHelp(ctx, "run", now.AddDate(0, 0, -age).Format(time.DateOnly), "review")
		if err != nil || id == 0 {
			t.Fatal(err)
		}
		if age == 0 {
			continue
		}
		cost := 0.125
		state := "done"
		if age == 1 {
			state = "failed"
		}
		if err = s.FinishHelp(ctx, id, state, "test", &cost); err != nil {
			t.Fatal(err)
		}
	}
	u, e := s.HelpUsage(ctx, now)
	if e != nil || u.Attempts != 3 || u.Decisions != 1 || u.Unpriced != 1 || u.Cost != 0.25 || !u.UsedToday {
		t.Fatal(u, e)
	}
}
