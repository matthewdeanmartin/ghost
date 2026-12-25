package ghost

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

const testCharter = "# Who I am\nI am the quiet keeper of this fictional teapot and all its days.\n"

// lowDisk is a ruled finding, so there is a letter and something to write about.
func lowDisk(free float64) fixed {
	severity := "warning"
	if free < 5 {
		severity = "critical"
	}
	return fixed{"disk", sensor.Reading{Severity: severity, Interesting: true,
		Payload: sensor.DiskPayload{Volumes: []sensor.Volume{{Mount: "Q:", TotalGB: 500, FreeGB: free, UsedGB: 500 - free, UsedPct: 98, FreePct: 2}}}}}
}

func pageGhost(t *testing.T, page string, asked *[]string) (Ghost, *store.Store) {
	t.Helper()
	g, st := noteGhost(t, page, asked)
	g.Cfg.Reflection.Style = "page"
	if err := os.WriteFile(g.Cfg.BuddhaPath(), []byte(testCharter), 0o600); err != nil {
		t.Fatal(err)
	}
	g.Source = fixedSource{lowDisk(12)}
	// Two days ago there was more room, so something has happened since.
	then := time.Now().AddDate(0, 0, -2)
	if err := st.StartRun(context.Background(), "before", "schedule"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.InsertReading(context.Background(), store.Reading{RunID: "before", Sensor: "disk", OK: true, TakenAt: then,
		Payload: `{"volumes":[{"mount":"Q:","total_gb":500,"free_gb":40}]}`}); err != nil {
		t.Fatal(err)
	}
	if err := st.AddMoments(context.Background(), life.Moment{Day: time.Now().Format(time.DateOnly), Kind: life.Water, About: "poppy", Text: "you watered the poppy"}); err != nil {
		t.Fatal(err)
	}
	return g, st
}

// A ghost with only disk figures to write about is not asked.
func TestNoPageWithoutALife(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := pageGhost(t, "The disk is nearly out of room.", &asked)
	if err := st.BeginLife(ctx, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Run(ctx, "manual"); err != nil || len(asked) != 0 {
		t.Fatal(asked, err)
	}
}

func TestPageIsAboutTodayAndNotTheGhost(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := pageGhost(t, "The disk is nearly out of room, and I keep listening for it to settle.", &asked)
	old := "I sat with the kettle light and thought about winter."
	if err := g.Diary.Append(diary.Entry{At: time.Now().AddDate(0, 0, -1), Body: "Ghost (fake, t=0.00): " + old}); err != nil {
		t.Fatal(err)
	}
	out, err := g.Run(ctx, "manual")
	if err != nil || out.Letters != 1 {
		t.Fatalf("%+v %v", out, err)
	}
	ws, err := st.Wakings(ctx, 1)
	if err != nil || len(ws) != 1 || ws[0].Sensor != "reflection" {
		t.Fatal(ws, err)
	}
	for _, leak := range []string{"kettle light", "thought about winter"} {
		if strings.Contains(ws[0].Prompt, leak) {
			t.Errorf("the page prompt shows the ghost its own words: %q in\n%s", leak, ws[0].Prompt)
		}
	}
	if !strings.Contains(ws[0].Prompt, "What happened:") || !strings.Contains(ws[0].Prompt, "you watered the poppy") || strings.Contains(ws[0].Prompt, "Q:") {
		t.Errorf("today is missing from the prompt:\n%s", ws[0].Prompt)
	}
	entries, err := g.Diary.Read()
	if err != nil || len(entries) != 2 || !strings.HasPrefix(entries[0].Body, "Ghost (fake-weights") {
		t.Fatal(entries, err)
	}
}

// The words are the ghost's, and Go's note about a figure goes beside them.
func TestLooseFigureStandsWithANote(t *testing.T) {
	var asked []string
	page := "I gave the poppy 90 drinks today and it looked pleased with me."
	g, _ := pageGhost(t, page, &asked)
	if _, err := g.Run(context.Background(), "manual"); err != nil {
		t.Fatal(err)
	}
	entries, err := g.Diary.Read()
	if err != nil || len(entries) != 1 || !strings.HasSuffix(entries[0].Body, page+"\nGo could not find this in the day's record: 90.") {
		t.Fatal(entries, err)
	}
}

// Yesterday's page sent again is refused, and the day falls back to a Go record.
func TestRepeatedPageIsRefused(t *testing.T) {
	var asked []string
	page := "I watered the poppy this morning and sat a while with the small green shoots, wondering which of them would open first."
	g, _ := pageGhost(t, page, &asked)
	if err := g.Diary.Append(diary.Entry{At: time.Now().AddDate(0, 0, -1), Body: "Ghost (fake, t=0.00): " + page}); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Run(context.Background(), "manual"); err != nil {
		t.Fatal(err)
	}
	entries, err := g.Diary.Read()
	if err != nil || len(entries) != 2 || !strings.HasPrefix(entries[0].Body, "Go record:") {
		t.Fatal(entries, err)
	}
}

// A day off is an answer. It is recorded, and nobody asks again that day.
func TestDayOff(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := pageGhost(t, "leave today blank", &asked)
	g.AllTiers = false
	for i := range 2 {
		if _, err := g.Run(ctx, "schedule"); err != nil {
			t.Fatal(i, err)
		}
	}
	entries, err := g.Diary.Read()
	if err != nil || len(entries) != 1 || !strings.Contains(entries[0].Body, "chose not to write") || len(asked) != 1 {
		t.Fatal(entries, asked, err)
	}
	if n, err := st.JobCount(ctx, "reflection", "fallback", time.Now().Format(time.DateOnly)); err != nil || n != 0 {
		t.Fatal("a day off was counted as a failure", n, err)
	}
}

func TestOnePageADay(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, _ := pageGhost(t, "The disk is nearly out of room, and I keep listening for it to settle.", &asked)
	g.AllTiers = false
	for i := range 3 {
		if _, err := g.Run(ctx, "schedule"); err != nil {
			t.Fatal(i, err)
		}
	}
	entries, err := g.Diary.Read()
	if err != nil || len(entries) != 1 || len(asked) != 3 { // write or not, what to hope for, one page
		t.Fatal(len(entries), len(asked), err)
	}
}

// The worst finding is what the letter is called, whoever found it.
func TestSubjectNamesTheWorstFinding(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := pageGhost(t, "The disk is nearly out of room, and I keep listening for it to settle.", &asked)
	if _, err := g.Run(ctx, "manual"); err != nil {
		t.Fatal(err)
	}
	ls, err := st.RecentLetters(ctx, 1)
	if err != nil || len(ls) != 1 || !strings.Contains(ls[0].Subject, "warning - disk") || strings.Contains(ls[0].Subject, "Q:") {
		t.Fatal(ls, err)
	}
	named := []matter{{sensor: "uptime", severity: finding.SevInfo}, {sensor: "disk", severity: finding.SevCritical}, {sensor: "disk", severity: finding.SevWarning},
		{sensor: "battery", severity: finding.SevWarning}, {sensor: "smart", severity: finding.SevInfo}}
	if got := strings.Join(subjectNames(finding.SevCritical, named, false), ", "); got != "disk, uptime, battery, 1 more" {
		t.Fatal(got)
	}
}

func TestBackupOutOfTimeSaysSo(t *testing.T) {
	g := backupGhost(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := g.backupSelf(ctx, "")
	if err == nil || strings.Contains(err.Error(), "not a git repository") || !strings.Contains(err.Error(), "ran out of time") {
		t.Fatal(err)
	}
}

// A page that fails is tried again on later wakings, and leaves one Go line.
func TestFailedPageGetsAnotherWaking(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := pageGhost(t, "}", &asked)
	g.AllTiers = false
	for i := range pageTries + 1 {
		if _, err := g.Run(ctx, "schedule"); err != nil {
			t.Fatal(i, err)
		}
	}
	tries, err := st.JobCount(ctx, "reflection", "fallback", time.Now().Format(time.DateOnly))
	if err != nil || tries != pageTries {
		t.Fatal(tries, err)
	}
	if entries, err := g.Diary.Read(); err != nil || len(entries) != 1 {
		t.Fatal(len(entries), err)
	}
}

// Nothing to write about in the morning does not settle the evening.
func TestQuietMorningLeavesTheEveningOpen(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := pageGhost(t, "I gave the poppy a drink today and it looked pleased with me.", &asked)
	g.AllTiers = false
	if err := st.BeginLife(ctx, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Run(ctx, "schedule"); err != nil {
		t.Fatal(err)
	}
	g.quietPage = false
	if err := st.AddMoments(ctx, life.Moment{Day: time.Now().Format(time.DateOnly), Kind: life.Water, About: "poppy", Text: "you watered the poppy"}); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Run(ctx, "schedule"); err != nil {
		t.Fatal(err)
	}
	entries, err := g.Diary.Read()
	if err != nil || len(entries) != 2 || !strings.HasPrefix(entries[0].Body, "Ghost (") {
		t.Fatal(entries, err)
	}
}
