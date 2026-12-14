package ghost

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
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
	g.visitGarden(ctx, ok)
	if err = db.SetFeatureEnabled(ctx, "garden", true); err != nil {
		t.Fatal(err)
	}
	g.visitGarden(ctx, ok)
	busy = false
	g.visitGarden(ctx, Outcome{Status: "partial"})
	g.visitGarden(ctx, Outcome{Status: "ok", Letters: 1})
	g.Scheduled = false
	g.visitGarden(ctx, ok)
	g.Scheduled = true
	if calls != 0 {
		t.Fatal("unexpected model call")
	}
	g.visitGarden(ctx, ok)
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
