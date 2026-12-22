package ghost

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestGardenQuietWake(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	busy := true
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slots" {
			fmt.Fprintf(w, `[{"is_processing":%t}]`, busy)
			return
		}
		calls++
		fmt.Fprint(w, `{"choices":[{"message":{"content":"move violet"},"finish_reason":"stop"}]}`)
	}))
	defer server.Close()
	g := Ghost{Store: db, Scheduled: true, Cfg: &config.Config{Realm: config.RealmProd}, Model: model.New(server.URL, "test", 192, 0, time.Second), currentRun: "test"}
	g.plan.Now = time.Now()
	if err = db.StartRun(ctx, "test", "schedule"); err != nil {
		t.Fatal(err)
	}
	ok := Outcome{Status: "ok"}
	if err = db.SetFeatureEnabled(ctx, "garden", false); err != nil {
		t.Fatal(err)
	}
	g.visitGarden(ctx, ok)
	if err = db.SetFeatureEnabled(ctx, "garden", true); err != nil {
		t.Fatal(err)
	}
	g.visitGarden(ctx, ok)
	busy = false
	g.visitGarden(ctx, Outcome{Status: "failed"})
	g.Scheduled = false
	g.visitGarden(ctx, ok)
	g.Scheduled = true
	if calls != 0 {
		t.Fatal("unexpected model call")
	}
	// Mail and findings are the machine's business. The garden is still there.
	g.visitGarden(ctx, Outcome{Status: "partial", Letters: 1, Findings: 3})
	g.visitGarden(ctx, ok)
	if calls != 1 {
		t.Fatal(calls)
	}
	reopened, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	state, err := reopened.Garden(ctx)
	if err != nil || state.Count != 1 || state.Pots[1].Sun || state.Pots[1].Stage != 1 {
		t.Fatal(state, err)
	}
	if db.SaveGarden(ctx, state) == nil {
		t.Fatal("duplicate save")
	}
	if err = db.SetFeatureEnabled(ctx, "garden", false); err != nil {
		t.Fatal(err)
	}
	if state.Apply("9999-01-01", "pass") != nil || db.SaveGarden(ctx, state) == nil {
		t.Fatal("late save")
	}
}

func TestGardenAtEndOfRealRun(t *testing.T) {
	for _, realm := range []string{config.RealmProd, config.RealmCanary} {
		t.Run(realm, func(t *testing.T) {
			ctx := context.Background()
			var asked []string
			g, st := noteGhost(t, "pass", &asked)
			g.Cfg.Realm = realm
			g.Scheduled = realm == config.RealmProd
			g.AllTiers = !g.Scheduled
			trigger := "manual"
			if g.Scheduled {
				trigger = "schedule"
			}
			g.Cfg.Reflection.Enabled = false
			if err := st.StartRun(ctx, "before", "manual"); err != nil {
				t.Fatal(err)
			}
			if _, err := st.InsertLetter(ctx, store.Letter{RunID: "before", MessageID: "recent", Path: "recent"}); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				out, err := g.Run(ctx, trigger)
				if err != nil || out.Status != "ok" {
					t.Fatal(out, err)
				}
			}
			state, err := st.Garden(ctx)
			if err != nil || state.Count != 1 || state.Visits[0].Action != "pass" || len(asked) != 1 || !strings.Contains(asked[0], "Today is ") {
				t.Fatal(state, err, asked)
			}
		})
	}
}

func TestGardenRecallAfterBreak(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "note: Calm.\ndiary: Quiet.", &asked)
	state, err := st.Garden(ctx)
	if err != nil {
		t.Fatal(err)
	}
	yesterday := time.Now().AddDate(0, 0, -1).Format(time.DateOnly)
	if err = state.Apply(yesterday, "read"); err != nil {
		t.Fatal(err)
	}
	if err = st.SaveGarden(ctx, state); err != nil {
		t.Fatal(err)
	}
	if _, err = g.Run(ctx, "manual"); err != nil {
		t.Fatal(err)
	}
	for _, p := range asked {
		if strings.Contains(p, "# Today") && strings.Contains(p, "You last visited yesterday") && strings.Contains(p, yesterday) && strings.Contains(p, "one nature card") {
			return
		}
	}
	t.Fatal("missing dated garden pin in reflection")
}
