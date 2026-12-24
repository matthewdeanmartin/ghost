package store

import (
	"context"
	"testing"
	"time"
)

func TestWakeOverdue(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	now := time.Now()
	check := func(what string, after time.Duration, want bool) {
		t.Helper()
		if got, err := s.WakeOverdue(ctx, now.Add(after), 6); err != nil || got != want {
			t.Fatal(what, after, got, err)
		}
	}
	check("never woken", 0, true)
	s.StartRun(ctx, "a", "schedule")
	s.EndRun(ctx, "a", "ok", "")
	s.StartRun(ctx, "by hand", "manual")
	check("an ordinary interval, coalesced", 7*time.Hour, false)
	check("a missed slot", 10*time.Hour, true)
	check("a clock set back", -time.Hour, false)
	s.StartRun(ctx, "b", "schedule")
	check("still running", 20*time.Minute, false)
	check("lid closed halfway", time.Hour, true)
	if err := s.RecoverJobs(ctx); err != nil {
		t.Fatal(err)
	}
	s.StartRun(ctx, "c", "schedule")
	check("cut short twice", time.Hour, false)
	check("cut short twice, much later", 10*time.Hour, true)
}
