package ghost

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/life"
)

// A missed day is recorded by Go. The model is never asked to remember it.
func TestDiaryBackfillAfterMissedDay(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, `{"diary":"I had only the site heartbeat to remember that day by."}`, &asked)
	today := time.Now().Local()
	yesterday := today.AddDate(0, 0, -1)
	for _, e := range []diary.Entry{{At: today.AddDate(0, 0, -2), Body: "Go record: scan complete."}, {At: today, Body: "Ghost (test): Today's entry."}} {
		if err := g.Diary.Append(e); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.Pulse(ctx, yesterday, false); err != nil {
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
	if err != nil || len(entries) != 3 || len(asked) != 0 {
		t.Fatalf("entries %d calls %d error %v", len(entries), len(asked), err)
	}
	if e := entries[1]; e.At.Local().Format(time.DateOnly) != yesterday.Format(time.DateOnly) || !strings.HasPrefix(e.Body, "Go record: backfill. ") {
		t.Fatalf("%+v", e)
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

func TestDaysAwayAreSomethingThatHappened(t *testing.T) {
	for _, tc := range []struct{ off, moments int }{{1, 0}, {3, 1}} {
		ctx := context.Background()
		var asked []string
		g, st := noteGhost(t, "", &asked)
		g.testOff = true
		today := time.Now().Local()
		if err := g.Diary.Append(diary.Entry{At: today.AddDate(0, 0, -tc.off-1), Body: "Go record: scan complete."}); err != nil {
			t.Fatal(err)
		}
		for range 2 { // the second waking has no news of it
			if err := g.backfillDiary(ctx, today); err != nil {
				t.Fatal(err)
			}
		}
		_, fresh, err := st.Moments(ctx)
		if err != nil || len(fresh) != tc.moments {
			t.Fatal(tc.off, fresh, err)
		}
		if tc.moments == 1 && fresh[0] != (life.Moment{ID: fresh[0].ID, Day: today.Format(time.DateOnly), Kind: "away", About: "away", Text: life.Away("", tc.off).Text}) {
			t.Fatal(fresh)
		}
	}
}
