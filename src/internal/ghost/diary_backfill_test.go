package ghost

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diary"
)

func TestDiaryBackfillAfterMissedDay(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, `{"diary":"I had only the site heartbeat to remember that day by."}`, &asked)
	// Older installations can have a Go fallback. The following date only has
	// an ineligible site heartbeat. Both deserve a retrospective.
	today := time.Now().Local()
	yesterday := today.AddDate(0, 0, -1)
	old := today.AddDate(0, 0, -2)
	if err := g.Diary.Append(diary.Entry{At: old, Body: "Go record: scan complete."}); err != nil {
		t.Fatal(err)
	}
	if err := st.Pulse(ctx, yesterday, false); err != nil {
		t.Fatal(err)
	}
	if err := g.Diary.Append(diary.Entry{At: today, Body: "Ghost (test): Today's entry."}); err != nil {
		t.Fatal(err)
	}
	g.currentRun = "test"
	if err := st.StartRun(ctx, g.currentRun, "schedule"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := g.backfillDiary(ctx, today); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := g.Diary.Read()
	if err != nil || len(entries) != 4 || len(asked) != 2 {
		t.Fatalf("entries %d calls %d error %v", len(entries), len(asked), err)
	}
	if !entries[0].At.Local().Equal(today.Truncate(time.Minute)) || !strings.Contains(asked[1], yesterday.Format("2006-01-02")) || strings.Contains(asked[1], "Today's entry") {
		t.Fatal("incorrect day or evidence")
	}
}

func TestWholeLocalDayPoweredOff(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 3, 8, 0, 0, 0, 0, loc)
	shutdown, boot := powerEvent{ID: 13}, powerEvent{ID: 12}
	shutdown.Created.At = day.Add(-time.Minute)
	boot.Created.At = day.AddDate(0, 0, 1)
	if awake, off := dayPower([]powerEvent{shutdown, boot}, day); awake || !off {
		t.Fatal("missed spring-forward day off")
	}
	if _, off := dayPower([]powerEvent{shutdown}, day); off {
		t.Fatal("unconfirmed outage")
	}
	boot.Created.At = boot.Created.At.Add(-time.Minute)
	if awake, off := dayPower([]powerEvent{shutdown, boot}, day); !awake || off {
		t.Fatal("missed late boot")
	}
}
