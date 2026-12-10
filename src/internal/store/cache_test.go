package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// S22: what the prompt cache did is kept per attempt and read back.
func TestUtteranceKeepsCacheCounts(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.StartRun(ctx, "r1", "sim"); err != nil {
		t.Fatal(err)
	}
	id, err := st.BeginWaking(ctx, Waking{RunID: "r1", Sensor: "disk", Started: time.Now(), Prompt: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddUtterance(ctx, Utterance{WakingID: id, Attempt: 1, Raw: "x", Accepted: true,
		PromptTok: 1100, CacheTok: 1000, FreshTok: 100}); err != nil {
		t.Fatal(err)
	}
	_, us, err := st.Waking(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(us) != 1 || us[0].CacheTok != 1000 || us[0].FreshTok != 100 {
		t.Fatalf("got %+v", us)
	}
}

// S25: the cache is summed by kind of waking; attempts with no accounting
// (an older server, or before S22) are left out rather than counted as 0%.
func TestCacheStatsByKind(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.StartRun(ctx, "r1", "sim"); err != nil {
		t.Fatal(err)
	}
	for _, u := range []struct {
		sensor      string
		cache, gone int
		ms          float64
	}{{"reflection", 1300, 700, 15000}, {"reflection", 2000, 1, 30}, {"disk", 3, 400, 9000}, {"smart", 0, 0, 0}} {
		id, err := st.BeginWaking(ctx, Waking{RunID: "r1", Sensor: u.sensor, Started: time.Now(), Prompt: "p"})
		if err != nil {
			t.Fatal(err)
		}
		if err := st.AddUtterance(ctx, Utterance{WakingID: id, Attempt: 1, CacheTok: u.cache, FreshTok: u.gone, PromptMs: u.ms}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := st.CacheStats(ctx, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	want := []CacheStat{{"perception", 1, 3, 400, 9000}, {"reflection", 2, 3300, 701, 15030}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
