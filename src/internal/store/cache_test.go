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
