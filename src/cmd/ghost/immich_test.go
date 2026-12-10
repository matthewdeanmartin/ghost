package main

import (
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestImmichRunBudget(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		expiry time.Duration
		want   time.Duration
	}{
		{-time.Hour, 10 * time.Minute}, {time.Hour, 30 * time.Minute},
	} {
		p := store.Proposal{ExpiresAt: now.Add(tc.expiry).Format(time.RFC3339)}
		if got := immichRunBudget(10*time.Minute, []store.Proposal{p}, now); got != tc.want {
			t.Fatalf("budget %s, want %s", got, tc.want)
		}
	}
	if got := immichRunBudget(10*time.Minute, nil, now); got != 10*time.Minute {
		t.Fatalf("ordinary wake-up budget %s", got)
	}
}
