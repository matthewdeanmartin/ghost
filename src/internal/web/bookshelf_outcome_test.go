package web

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestWakingShowsHistoricalBookOutcome(t *testing.T) {
	s, st := newTestServer(t)
	s.Cfg.UseCanary()
	ctx := context.Background()
	for i, tc := range []struct {
		reply              string
		accepted, delivery bool
		reason, expect     string
	}{
		{"3 | Compelling setting.", true, true, "", "Reading letter delivered to the canary mailbox."},
		{"3 | Compelling setting.", true, false, "", "Letter delivery is unconfirmed."},
		{"quiet", true, false, "", "Ghost chose to skip"},
		{"9 | Compelling setting.", false, false, "book_number", "outside this shortlist"},
		{"", false, false, "void", "no usable text"},
	} {
		run := fmt.Sprintf("run-%d", i)
		if err := st.StartRun(ctx, run, "manual"); err != nil {
			t.Fatal(err)
		}
		id, err := st.BeginWaking(ctx, store.Waking{RunID: run, Sensor: "bookshelf", Started: time.Now(), Prompt: "Read." + store.PromptSeparator + "1. One — A (Publisher)\n   notes\n2. Stars — B (Publisher)\n   notes\n3. Stars — C (Publisher)\n   notes"})
		if err != nil {
			t.Fatal(err)
		}
		if err := st.AddUtterance(ctx, store.Utterance{WakingID: id, Attempt: 1, Accepted: tc.accepted, Reason: tc.reason, Raw: tc.reply}); err != nil {
			t.Fatal(err)
		}
		if err := st.EndWaking(ctx, id, 1); err != nil {
			t.Fatal(err)
		}
		var letter int64
		if tc.delivery {
			letter, err = st.InsertLetter(ctx, store.Letter{RunID: run, MessageID: "book", Subject: "[canary] " + store.BooksSubject, Path: "old"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = st.InsertLetter(ctx, store.Letter{RunID: run, MessageID: "alert", Subject: "daily", Path: "daily"}); err != nil {
				t.Fatal(err)
			}
		}
		var d WakingDetail
		if getJSON(t, s, fmt.Sprintf("/api/v1/wakings/%d", id), &d) != 200 {
			t.Fatal("waking unavailable")
		}
		result := strings.Join(d.Outcome, " ")
		if !strings.Contains(result, tc.expect) || d.ReadingLetterID != letter {
			t.Fatal(result, d.ReadingLetterID)
		}
		if tc.accepted && tc.reply != "quiet" && !strings.Contains(result, "Stars — C") {
			t.Fatal(result)
		}
	}

}

func TestNonHealthWakingOutcomes(t *testing.T) {
	for _, tc := range []struct{ job, raw, want string }{
		{"lab_idea", "null", "skip a lab suggestion"},
		{"curate_downloads", "filing response", "filing response"},
		{"model_gpu", "Assessment: ordinary.\nKeep with waking", "kept the GPU assessment"},
		{"docker_cpu", `{"recall":"prior import"}`, "memory lookup"},
		{"disk", "quiet", "stay quiet"},
	} {
		got := workerOutcome(store.Waking{Sensor: tc.job}, []store.Utterance{{Accepted: true, Raw: tc.raw}})
		if !strings.Contains(strings.Join(got, " "), tc.want) {
			t.Error(got)
		}
	}
}
