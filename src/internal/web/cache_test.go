package web

import (
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

// S25: "saved" prices cached tokens at the same kind's measured reading
// speed, and claims nothing when nothing was read fresh to measure it by.
func TestCacheRowsPriceTheCacheAtTheMeasuredRate(t *testing.T) {
	rows := cacheRows([]store.CacheStat{
		{Kind: "reflection", Attempts: 2, Cached: 2600, Fresh: 700, FreshMs: 15400}, // 22 ms a token
		{Kind: "reckoning", Attempts: 1, Cached: 900, Fresh: 0, FreshMs: 0},
	})
	if r := rows[0]; r.SharePct != 78 || r.SavedS != 57.2 {
		t.Errorf("reflection: %+v, want 78%% and 57.2 s", r)
	}
	if r := rows[1]; r.SharePct != 100 || r.SavedS != 0 {
		t.Errorf("reckoning: %+v, want 100%% and no claim", r)
	}
}
