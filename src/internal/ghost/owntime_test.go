package ghost

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestGuessLineIsItsOwnRecord(t *testing.T) {
	b := bodilies[0]
	list := []store.Guess{{Metric: b.metric, Choice: "more", Was: 50, AskedAt: "2031-02-04T00:00:00Z"}, // still open
		{Metric: b.metric, Choice: "less", Was: 40, Became: 38, Outcome: "right", AskedAt: "2031-02-03T00:00:00Z"},
		{Metric: "commit", Choice: "more", Was: 9, Became: 8, Outcome: "wrong", AskedAt: "2031-02-02T00:00:00Z"},
		{Metric: b.metric, Choice: "more", Was: 1, Became: 2, Outcome: "right", AskedAt: "2030-01-01T00:00:00Z"}} // an earlier ghost's
	want := "\nYour guesses about this, newest first: you said less than 40 and it became 38.\nYou have been right about 1 of your 2 guesses so far."
	if got := guessLine(list, b, "2031-01-01T00:00:00Z"); got != want {
		t.Errorf("%q", got)
	}
}

func TestGuessIsAskedOnceAndSettledLater(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "less", &asked)
	g.Cfg.Realm, g.Scheduled, g.AllTiers = config.RealmProd, true, false
	g.currentRun = "r"
	if err := st.StartRun(ctx, "r", "schedule"); err != nil {
		t.Fatal(err)
	}
	read := func(at time.Time, free string) {
		t.Helper()
		if _, err := st.InsertReading(ctx, store.Reading{RunID: "r", Sensor: "disk", TakenAt: at, OK: true, Payload: `{"volumes":[{"mount":"Q:","free_gb":` + free + `}]}`}); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	read(now.AddDate(0, 0, -1), "41.5")
	read(now, "40")
	g.plan.Now = now
	g.playGuess(ctx)
	g.playGuess(ctx)
	list, err := st.Guesses(ctx, 5)
	if err != nil || len(list) != 1 || len(asked) != 1 || list[0].Choice != "less" || list[0].Was != 40 || list[0].Outcome != "" {
		t.Fatalf("%+v %v %q", list, err, asked)
	}
	if !strings.Contains(asked[0], "On earlier days, oldest first: 41.5.") || !strings.Contains(asked[0], "more or less") {
		t.Fatal(asked[0])
	}
	// The same day cannot answer its own question.
	g.settleGuesses(ctx)
	if list, _ = st.Guesses(ctx, 1); list[0].Outcome != "" {
		t.Fatal("settled on the day it was asked")
	}
	yesterday := list[0]
	if err := st.SettleGuess(ctx, yesterday.ID, 38, "2031-01-01", judged(yesterday, 38)); err != nil {
		t.Fatal(err)
	}
	if st.SettleGuess(ctx, yesterday.ID, 50, "2031-01-02", "wrong") == nil {
		t.Fatal("a settled guess changed")
	}
	list, _ = st.Guesses(ctx, 1)
	if list[0].Outcome != "right" || judged(yesterday, 40) != "same" || judged(yesterday, 40.1) != "wrong" {
		t.Fatal(list)
	}
	if got := guessed(list[0]); got != "you found out about a guess. You had guessed there would be less free space on the main disk than 40 GB. It turned out to be 38 GB, so you were right" {
		t.Fatal(got)
	}
	if got := store.GuessRecord(list); got != "1 right of 1. Always giving the luckier single answer would have scored 1." {
		t.Fatal(got)
	}
}
