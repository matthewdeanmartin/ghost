package store

import (
	"context"
	"testing"
	"time"
)

func TestOverviewUsesCalendarDaysAndRollingWorkSeparately(t *testing.T) {
	st := open(t)
	ctx := context.Background()
	now := time.Now()
	yesterday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Add(-time.Second)
	for _, ts := range []time.Time{yesterday, now} {
		if _, err := st.db.Exec("INSERT INTO run(run_id,started_at,trigger) VALUES(?,?,'manual')", ts.String(), ts.UTC().Format(timeFmt)); err != nil {
			t.Fatal(err)
		}
	}
	counts, err := st.Stats(ctx)
	if err != nil || counts.Runs != 2 || counts.Today.Runs != 1 {
		t.Fatal(counts, err)
	}
	for _, sample := range []struct {
		age time.Duration
		n   int
	}{{25 * time.Hour, 99}, {24 * time.Hour, 2}, {time.Hour, 3}} {
		if _, err := st.db.Exec("INSERT INTO job_activity(job,activity,quantity,at) VALUES('pictures','imported',?,?)", sample.n, now.Add(-sample.age).UTC().Format(timeFmt)); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := st.JobActivity(ctx, now.Add(-24*time.Hour), now)
	if err != nil || len(rows) != 1 || rows[0] != (ActivityCount{"pictures", "imported", 5}) {
		t.Fatal(rows, err)
	}
}

func TestSpacePeakUsesOnlyRecentMeasuredRealDrives(t *testing.T) {
	st := open(t)
	ctx := context.Background()
	now := time.Now()
	for _, sample := range []struct {
		id, trigger string
		hours       int
		payload     string
	}{
		{"recent", "manual", 3, `{"volumes":[{"mount":"Q:","free_gb":88.2}]}`},
		{"new", "schedule", 0, `{"volumes":[{"mount":"Q:","free_gb":68}]}`},
		{"old", "manual", 27, `{"volumes":[{"mount":"Q:","free_gb":999}]}`},
		{"fixture", "sim", 1, `{"volumes":[{"mount":"Q:","free_gb":200}]}`},
	} {
		if err := st.StartRun(ctx, sample.id, sample.trigger); err != nil {
			t.Fatal(err)
		}
		if _, err := st.InsertReading(ctx, Reading{RunID: sample.id, Sensor: "disk", TakenAt: now.Add(-time.Duration(sample.hours) * time.Hour), OK: true, Payload: sample.payload}); err != nil {
			t.Fatal(err)
		}
	}
	peaks, err := st.PeakFreeGB(ctx, now.Add(-24*time.Hour), now)
	if err != nil || len(peaks) != 1 || peaks["Q:"] != 88.2 {
		t.Fatal(peaks, err)
	}
}
