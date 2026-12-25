package ghost

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// noteGhost is a live (not replayed) ghost whose model answers the
// reflection with reply. The prompts it was sent are returned in *asked.
func noteGhost(t *testing.T, reply string, asked *[]string, subsequent ...string) (Ghost, *store.Store) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"fake-weights"}]}`)
		case "/slots":
			fmt.Fprint(w, `[{"is_processing":false}]`)
		case "/props":
			fmt.Fprint(w, `{"default_generation_settings":{"n_ctx":8192}}`)
		case "/v1/chat/completions/input_tokens":
			fmt.Fprint(w, `{"input_tokens":320}`)
		case "/v1/chat/completions":
			var req struct{ Messages []struct{ Content string } }
			json.NewDecoder(r.Body).Decode(&req)
			*asked = append(*asked, req.Messages[len(req.Messages)-1].Content)
			if len(*asked) > 1 && len(subsequent) > 0 {
				reply, subsequent = subsequent[0], subsequent[1:]
			}
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": reply}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	cfg := config.Default()
	cfg.Model.BaseURL = server.URL
	cfg.Reflection.Style = "full" // the charter-and-diary reflection; page_test.go covers the daily page
	cfg.StateDir = t.TempDir()
	cfg.Recipient = "operator@localhost"
	if err := os.WriteFile(cfg.BuddhaPath(), []byte("# Who I am\nA test ghost.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	quiet := fixed{"battery", sensor.Reading{Severity: "info", Payload: sensor.BatteryPayload{HasBattery: true, OnAC: true, PercentLeft: 90}}}
	return Ghost{Cfg: cfg, Store: st, Source: fixedSource{quiet}, Log: t.Logf, AllTiers: true,
		Model: model.New(server.URL, cfg.Model.Name, cfg.Model.MaxTokens, 0, time.Minute),
		Mail:  mail.New(cfg.MaildirPath()), Diary: &diary.Diary{Path: cfg.DiaryPath()}}, st
}

func TestNotesToSelfAreShownKeptAndPutAway(t *testing.T) {
	ctx := context.Background()
	var asked []string
	// #1 the ghost puts away; #2 was shown too often, and Go does.
	g, st := noteGhost(t, "note: All calm.\ndiary: A quiet evening.\nto self: Check whether the disk keeps falling.\ndone: #1 the disk recovered\ndone: #2 too late\ndone: #99 never existed", &asked)
	a, _ := st.AddNoteToSelf(ctx, store.NoteToSelf{Body: "watch the disk"})
	b, _ := st.AddNoteToSelf(ctx, store.NoteToSelf{Body: "an old worry"})
	for range noteMaxShown {
		st.MarkNotesRead(ctx, []int64{b})
	}
	if _, err := g.Run(ctx, "manual"); err != nil {
		t.Fatal(err)
	}
	var reflection string
	for _, p := range asked {
		if strings.Contains(p, "# Today") {
			reflection = p
		}
	}
	if !strings.Contains(reflection, fmt.Sprintf("- #%d (", a)) || !strings.Contains(reflection, "watch the disk") {
		t.Errorf("the open note was not shown:\n%s", reflection)
	}
	if strings.Contains(reflection, "an old worry") {
		t.Error("a note Go retired was still shown")
	}
	all, _ := st.NotesToSelf(ctx, true, 0)
	if len(all) != 3 {
		t.Fatalf("notes: %+v", all)
	}
	if all[0].DeletedWhy != "ghost: the disk recovered" || all[0].ReadCount != 1 {
		t.Errorf("#1: %+v", all[0])
	}
	if !strings.HasPrefix(all[1].DeletedWhy, "go: shown 5 times") {
		t.Errorf("#2: %+v", all[1])
	}
	if n := all[2]; n.Body != "Check whether the disk keeps falling." || n.WrittenBy != "fake-weights" || n.WakingID == 0 || n.RunID == "" || n.DeletedAt != "" {
		t.Errorf("new note: %+v", n)
	}
}

func TestOldNotesAreRetiredByGo(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "", &asked)
	st.AddNoteToSelf(ctx, store.NoteToSelf{Body: "from last week"})
	open, err := g.retireNotes(ctx, time.Now().Add(noteMaxAge+time.Hour))
	if err != nil || len(open) != 0 {
		t.Fatalf("open %+v, %v", open, err)
	}
	all, _ := st.NotesToSelf(ctx, true, 0)
	if len(all) != 1 || !strings.HasPrefix(all[0].DeletedWhy, "go: older than 7 days") {
		t.Errorf("%+v", all)
	}
}

// A replay is not the ghost's life: it neither reads its notes nor applies
// an approved change to its charter.
func TestAReplayLeavesNotesAndCharterAlone(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "note: n\ndiary: d\nto self: from a replay", &asked)
	id, _ := st.AddNoteToSelf(ctx, store.NoteToSelf{Body: "a live note"})
	out, err := g.Run(ctx, "manual")
	if err != nil {
		t.Fatal(err)
	}
	// A charter proposal, approved, waiting for the next wake-up.
	if _, err := g.proposeCharter(ctx, out.RunID, mustRead(t, g.Cfg.BuddhaPath()), "Learned in a test."); err != nil {
		t.Fatal(err)
	}
	ps, _ := st.Proposals(ctx, true, 0)
	st.Decide(ctx, ps[0].ID, "approved", "", store.RationaleHash(ps[0].Action, ps[0].Params, ps[0].Rationale))
	before := mustRead(t, g.Cfg.BuddhaPath())
	notesBefore, _ := st.NotesToSelf(ctx, true, 0)

	g.Simulated.Name = "replay"
	asked = nil
	if _, err := g.Run(ctx, "sim"); err != nil {
		t.Fatal(err)
	}
	for _, p := range asked {
		if strings.Contains(p, "a live note") {
			t.Error("a replay was shown the live ghost's note")
		}
	}
	if mustRead(t, g.Cfg.BuddhaPath()) != before {
		t.Error("a replay applied a charter change")
	}
	notesAfter, _ := st.NotesToSelf(ctx, true, 0)
	if len(notesAfter) != len(notesBefore) || notesAfter[0].ID != id || notesAfter[0].ReadCount != notesBefore[0].ReadCount {
		t.Errorf("a replay touched the notes: before %+v after %+v", notesBefore, notesAfter)
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
