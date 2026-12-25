package ghost

import (
	"context"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
)

func TestRecentProse(t *testing.T) {
	h := recentProse([]diary.Entry{
		{Body: "Ghost (test): Backfill for 2026-01-01. A quiet morning."},
		{Body: "Ghost: I counted four readings this morning and watched the backup progress while we waited for the last three files to arrive."},
	})
	for _, s := range []string{"A QUIET morning!", "I counted six readings this morning and watched the backup progress while we waited for the last two files to arrive."} {
		if h.check(s) == nil {
			t.Errorf("missed copy of %q", s)
		}
	}
	if err := h.check("I counted four readings this morning and watched the backup progress until the drive disconnected and the copy failed."); err != nil {
		t.Fatal(err)
	}
}

func TestDiaryRetryWithoutCopiedProse(t *testing.T) {
	var asked []string
	g, st := noteGhost(t, `{"note":"Morning.","diary":"The rain has stopped."}`, &asked,
		`{"note":"Evening.","diary":"The copy finally finished."}`)
	ctx := context.Background()
	g.currentRun = "retry"
	if err := st.StartRun(ctx, g.currentRun, "schedule"); err != nil {
		t.Fatal(err)
	}
	if err := g.Diary.Append(diary.Entry{Body: "Ghost (test): The rain has stopped."}); err != nil {
		t.Fatal(err)
	}
	answer, _, err := g.reflectDay(ctx, *g.Diary, reflect.Facts{}, nil)
	if err != nil || len(asked) != 2 || !strings.Contains(asked[0], "rain has stopped") || strings.Contains(asked[1], "rain has stopped") || answer.Diary != "The copy finally finished." {
		t.Fatalf("retry got %q after %d prompts, %v", answer.Diary, len(asked), err)
	}
}
