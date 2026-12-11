package store

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "ghost.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestSchemaIsIdempotent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ghost.db")
	for i := 0; i < 3; i++ {
		s, err := Open(p)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		s.Close()
	}
}

func TestSpineRoundTrip(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	if err := s.StartRun(ctx, "r1", "manual"); err != nil {
		t.Fatal(err)
	}
	rid, err := s.InsertReading(ctx, Reading{
		RunID: "r1", Sensor: "disk", TakenAt: time.Now(), OK: true,
		Payload: `{"volumes":[{"mount":"C:","free_pct":11.2}]}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InsertFinding(ctx, Finding{
		RunID: "r1", ReadingID: rid, Severity: "warning", Sensor: "disk",
		Body: "C: is low.", Model: "test", OutTok: 20,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InsertLetter(ctx, Letter{
		RunID: "r1", MessageID: "m1@ghost.localhost", Subject: "[ghost] warning - disk",
		Path: "x",
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.EndRun(ctx, "r1", "ok", ""); err != nil {
		t.Fatal(err)
	}
	st, err := s.Stats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Runs != 1 || st.Readings != 1 || st.Findings != 1 || st.Letters != 1 {
		t.Fatalf("stats = %+v", st)
	}
	if !st.HaveLastRun {
		t.Error("no last successful run recorded")
	}
}

// A UNIQUE message_id is what makes a crash mid-run safe: a retry cannot
// double-send a letter the operator already has.
func TestDuplicateLetterIsRejected(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	s.StartRun(ctx, "r1", "manual")
	l := Letter{RunID: "r1", MessageID: "same@ghost.localhost", Subject: "s", Path: "p"}
	if _, err := s.InsertLetter(ctx, l); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InsertLetter(ctx, l); err == nil {
		t.Fatal("second insert of the same message_id must fail")
	}
}

// The severity CHECK mirrors the grammar's enum. If the two drift, the insert
// must fail loudly rather than store junk.
func TestBadSeverityRejected(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	s.StartRun(ctx, "r1", "manual")
	if _, err := s.InsertFinding(ctx, Finding{
		RunID: "r1", Severity: "urgent", Sensor: "disk", Body: "x", Model: "t",
	}); err == nil {
		t.Fatal(`severity "urgent" must be rejected by the CHECK constraint`)
	}
}

// The observation record is append-only, enforced by triggers so that a
// careless refactor in the admin site cannot rewrite history.
func TestObservationRecordIsAppendOnly(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	s.StartRun(ctx, "r1", "manual")
	rid, _ := s.InsertReading(ctx, Reading{RunID: "r1", Sensor: "disk",
		TakenAt: time.Now(), OK: true, Payload: "{}"})
	fid, _ := s.InsertFinding(ctx, Finding{RunID: "r1", ReadingID: rid,
		Severity: "info", Sensor: "disk", Body: "fine", Model: "t"})
	s.InsertLetter(ctx, Letter{RunID: "r1", MessageID: "m@g", Subject: "s", Path: "p"})

	cases := []struct{ name, sql string }{
		{"update reading", `UPDATE reading SET payload='{"tampered":1}' WHERE id=?`},
		{"delete reading", `DELETE FROM reading WHERE id=?`},
		{"update finding", `UPDATE finding SET body='something else' WHERE id=?`},
		{"delete finding", `DELETE FROM finding WHERE id=?`},
	}
	for _, c := range cases {
		id := rid
		if strings.Contains(c.name, "finding") {
			id = fid
		}
		if _, err := s.db.ExecContext(ctx, c.sql, id); err == nil {
			t.Errorf("%s must be blocked by a trigger", c.name)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE letter SET subject='x'`); err == nil {
		t.Error("update letter must be blocked")
	}
	// But a run MUST be updatable exactly once: it is opened before the work
	// and closed after it.
	if err := s.EndRun(ctx, "r1", "ok", ""); err != nil {
		t.Errorf("EndRun must still work: %v", err)
	}
}

// Simulated runs must never pollute the trend baseline (S4).
func TestLastCompletedRunIgnoresSim(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	s.StartRun(ctx, "sim1", "sim")
	s.EndRun(ctx, "sim1", "ok", "fixture")
	if _, ok, _ := s.LastCompletedRun(ctx, "current"); ok {
		t.Fatal("a sim run must not count as the last real observation")
	}
	s.StartRun(ctx, "real1", "schedule")
	s.EndRun(ctx, "real1", "ok", "")
	if _, ok, _ := s.LastCompletedRun(ctx, "current"); !ok {
		t.Fatal("a real run should count")
	}
}

// A killed process must leave the run visible as incomplete, not vanished.
func TestCrashedRunIsVisible(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	s.StartRun(ctx, "r1", "schedule") // no EndRun: simulates a kill
	var n int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM run WHERE outcome IS NULL`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("incomplete runs = %d, want 1", n)
	}
	if _, ok, _ := s.LastCompletedRun(ctx, "other"); ok {
		t.Error("an incomplete run must not count as successful")
	}
}

// disk_usage stores a reading every run, but only some contain a scan.
func TestLatestSpaceScansRetainsEachDrivesBaseline(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	if raw, err := s.LatestSpaceScans(ctx); err != nil || string(raw) != `{"scans":[]}` {
		t.Fatalf("empty store: %s, %v", raw, err)
	}
	if err := s.StartRun(ctx, "r1", "schedule"); err != nil {
		t.Fatal(err)
	}
	base := time.Now().UTC()
	for i, p := range []string{`{"scans":[{"mount":"C:","report":"old"}]}`, `{"scans":[{"mount":"E:"}]}`, `{"scans":[{"mount":"C:","report":"new"}]}`, `{"notes":["nothing to scan"]}`} {
		if _, err := s.InsertReading(ctx, Reading{RunID: "r1", Sensor: "disk_usage", OK: true,
			TakenAt: base.Add(time.Duration(i) * time.Minute), Payload: p}); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := s.LatestSpaceScans(ctx)
	if err != nil || string(raw) != `{"scans":[{"mount":"C:","report":"new"},{"mount":"E:"}]}` {
		t.Errorf("got %s, %v; want the latest scan of each drive", raw, err)
	}
}
