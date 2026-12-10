package store

import (
	"context"
	"testing"
	"time"
)

func TestDayNotesAreAppendOnly(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	run := startTestRun(t, s)
	if err := s.AddDayNote(ctx, DayNote{RunID: run, Body: " "}); err == nil {
		t.Error("an empty note was kept")
	}
	s.AddDayNote(ctx, DayNote{RunID: run, Body: "first", Model: "m", Voice: "v"})
	s.AddDayNote(ctx, DayNote{RunID: run, Body: "second", Model: "m", Voice: "v"})
	ns, err := s.DayNotes(ctx, 1)
	if err != nil || len(ns) != 1 || ns[0].Body != "second" {
		t.Fatalf("%+v %v", ns, err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE day_note SET body='x'"); err == nil {
		t.Error("day_note accepted an update")
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM day_note"); err == nil {
		t.Error("day_note accepted a delete")
	}
}

func TestMovesByRun(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	run := startTestRun(t, s)
	s.RecordMove(ctx, run, `a\x.msi`, `a\Installers\x.msi`, 0)
	s.RecordMove(ctx, run, `a\y.zip`, `a\Archives\y.zip`, 0)
	ms, _ := s.MovesToUndo(ctx, run)
	s.RecordMove(ctx, run, ms[0].To, ms[0].From, ms[0].ID)
	got, err := s.MovesByRun(ctx, time.Now().Add(-time.Hour).UTC().Format(timeFmt), 10)
	if err != nil || len(got) != 1 || got[0].Moved != 2 || got[0].Undone != 1 || got[0].RunID != run {
		t.Fatalf("%+v %v", got, err)
	}
	if got, _ := s.MovesByRun(ctx, time.Now().Add(time.Hour).UTC().Format(timeFmt), 10); len(got) != 0 {
		t.Errorf("moves from before since: %+v", got)
	}
}

func startTestRun(t *testing.T, s *Store) string {
	t.Helper()
	if err := s.StartRun(context.Background(), "r1", "manual"); err != nil {
		t.Fatal(err)
	}
	return "r1"
}
