package store

import (
	"context"
	"path/filepath"
	"testing"
)

// THE BUG THIS TEST EXISTS FOR.
//
// Both this query and `ghost doctor` required outcome='ok'. Every real run on
// this machine is 'partial', because the two Docker sensors fail whenever the
// daemon is off -- which is its normal state. So after a dozen good runs the
// ghost reported "last successful run: never", and the observation-gap line was
// silently absent from every letter.
//
// Docker being switched off is an environment fact, not a ghost failure.
// "Delivered" is the criterion that matters: the letter went out.
func TestLastCompletedRunCountsPartialRuns(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()

	if err := st.StartRun(ctx, "r1", "manual"); err != nil {
		t.Fatal(err)
	}
	if err := st.EndRun(ctx, "r1", "partial", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.LastCompletedRun(ctx, "other"); err != nil || !ok {
		t.Fatalf("a delivered-but-partial run must count: ok=%v err=%v", ok, err)
	}
}

// A run that could not deliver is 'failed' and must NOT count. Otherwise the
// gap line would claim coverage for a period whose letter never arrived.
func TestLastCompletedRunIgnoresFailedRuns(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()

	if err := st.StartRun(ctx, "r1", "manual"); err != nil {
		t.Fatal(err)
	}
	if err := st.EndRun(ctx, "r1", "failed", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := st.LastCompletedRun(ctx, "other"); ok {
		t.Error("a run that never delivered must not count as observed coverage")
	}
}

// A replay is not an observation, so it cannot supply coverage either.
func TestLastCompletedRunIgnoresSimulatedRuns(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()

	if err := st.StartRun(ctx, "r1", "sim"); err != nil {
		t.Fatal(err)
	}
	if err := st.EndRun(ctx, "r1", "ok", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := st.LastCompletedRun(ctx, "other"); ok {
		t.Error("a simulated run must never count as real observation")
	}
}
