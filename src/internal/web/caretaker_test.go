package web

import (
	"context"
	"testing"
	"time"
)

func TestChangesAndCaretakerPages(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	now := time.Now().UTC()
	if err := st.StartRun(ctx, "r1", "schedule"); err != nil {
		t.Fatal(err)
	}
	reading(t, st, "r1", "disk", now.AddDate(0, 0, -10), `{"volumes":[{"mount":"Q:","free_gb":90}]}`)
	reading(t, st, "r1", "disk", now.AddDate(0, 0, -2), `{"volumes":[{"mount":"Q:","free_gb":70}]}`)
	reading(t, st, "r1", "disk", now, `{"volumes":[{"mount":"Q:","free_gb":61}]}`)
	// A replay is fiction and never part of the record.
	if err := st.StartRun(ctx, "replay", "sim"); err != nil {
		t.Fatal(err)
	}
	reading(t, st, "replay", "disk", now, `{"volumes":[{"mount":"Q:","free_gb":1}]}`)
	for days, want := range map[string]string{
		"1": "Q: lost 9.0 GB of free space, from 70.0 GB to 61.0 GB.", "7": "Q: lost 29.0 GB of free space, from 90.0 GB to 61.0 GB.",
		"300": "Q: lost 29.0 GB of free space, from 90.0 GB to 61.0 GB.", "junk": "Q: lost 29.0 GB of free space, from 90.0 GB to 61.0 GB.",
	} {
		var p ChangesPage
		if code := getJSON(t, s, "/api/v1/observe/changes?days="+days, &p); code != 200 || len(p.Changes) != 1 || p.Changes[0].Text != want {
			t.Errorf("%s: %d %+v", days, code, p)
		}
	}
	// A gauge first read later than the chosen day is compared with its own start,
	// and an update to the version already installed is no news.
	reading(t, st, "r1", "winget_outdated", now.AddDate(0, 0, -3), `{"packages":[{"id":"a","name":"Aye","installed":"1","available":"2"}]}`)
	reading(t, st, "r1", "winget_outdated", now, `{"packages":[{"id":"a","name":"Aye","installed":"1","available":"2"},{"id":"b","name":"Bee","installed":"4","available":"4"},{"id":"c","name":"Sea","installed":"1","available":"3"}]}`)
	var late ChangesPage
	getJSON(t, s, "/api/v1/observe/changes?days=7", &late)
	if len(late.Changes) != 2 || late.Changes[1].Text != "Update available for Sea: 1 to 3." || late.Changes[1].From != now.AddDate(0, 0, -3).Format(time.RFC3339) {
		t.Errorf("%+v", late.Changes)
	}
	s.Cfg.StateDir = t.TempDir() // the page writes the first charter
	var c CaretakerPage
	if code := getJSON(t, s, "/api/v1/ghost/caretaker", &c); code != 200 || c.Hired || c.Yearly != 5 || c.Charter == "" || c.Visits == nil {
		t.Fatalf("%d %+v", code, c)
	}
}
