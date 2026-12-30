package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestLinuxLocalDiary(t *testing.T) {
	var calls, syncs atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/sync":
			if r.Header.Get("Authorization") != "Bearer fake" {
				t.Error("wrong machine key")
			}
			var body struct{ Cases []struct{ Key string } }
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Cases) != 1 || body.Cases[0].Key != "linux_disk/linux_resource" {
				t.Errorf("expected a disk case, got %+v, %v", body, err)
			}
			syncs.Add(1)
			fmt.Fprint(w, "{}")
		case "/props":
			fmt.Fprint(w, `{"default_generation_settings":{"n_ctx":5120}}`)
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"test-model.gguf"}]}`)
		case "/v1/chat/completions/input_tokens":
			fmt.Fprint(w, `{"input_tokens":400}`)
		case "/v1/chat/completions":
			calls.Add(1)
			var body struct {
				Messages []struct{ Content string }
				Grammar  string
			}
			if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Messages) != 2 || body.Grammar == "" {
				t.Error("missing messages or grammar")
			}
			reply := "I watered the poppy, and I wonder how the morning will look."
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": reply}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	prod := filepath.Join(dir, "state")
	newCfg := func() *config.Config {
		c := config.Default()
		c.Machine.Profile = "local"
		c.Thresholds.DiskWarnFreeGB = 1e12
		c.Model.BaseURL = server.URL
		c.StateDir, c.ProdStateDir, c.Realm = prod, prod, config.RealmProd
		return c
	}
	run := func(c *config.Config, want int, args ...string) {
		t.Helper()
		code, err := linuxCommand(context.Background(), c, args)
		if code != want {
			t.Fatalf("%v got %d, %v", args, code, err)
		}
	}
	bad := newCfg()
	bad.Model.BaseURL = "http://127.0.0.1.invalid:18800"
	run(bad, exitConfig, "run", "--once")
	canary := newCfg()
	canary.UseCanary()
	run(canary, exitConfig, "run", "--prod", "--opportunity")
	run(newCfg(), exitConfig, "run", "--prod")
	run(newCfg(), exitConfig, "serve")
	run(newCfg(), handOn, "hub", "sync")
	run(canary, exitConfig, "hub", "sync")
	// The page is about something that happened to the ghost, so give it something.
	water := func(c *config.Config, about string) {
		t.Helper()
		st, err := store.Open(c.DBPath())
		if err != nil {
			t.Fatal(err)
		}
		defer st.Close()
		if err := st.AddMoments(context.Background(), life.Moment{Day: time.Now().Format(time.DateOnly), Kind: life.Water, About: about, Text: "you watered the " + about}); err != nil {
			t.Fatal(err)
		}
	}
	for _, realm := range []string{"canary", "prod"} {
		c := newCfg()
		if realm == "canary" {
			c.UseCanary()
		}
		if err := os.MkdirAll(c.StateDir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(c.BuddhaPath(), []byte("You are {{AVATAR}}."), 0600); err != nil {
			t.Fatal(err)
		}
		if realm == "prod" {
			data := fmt.Sprintf(`{"url":%q,"key":"fake","machine":"test"}`, server.URL)
			if err := os.WriteFile(filepath.Join(c.StateDir, "hub.json"), []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		water(c, "poppy")
		before := calls.Load()
		run(newCfg(), exitOK, "run", "--"+realm, "--opportunity")
		if calls.Load() == before {
			t.Fatal("no page was asked for")
		}
		written := calls.Load()
		run(newCfg(), exitOK, "run", "--"+realm, "--opportunity")
		if calls.Load() != written {
			t.Fatal("duplicate reflection", calls.Load())
		}
		entries, err := (diary.Diary{Path: c.DiaryPath()}).Read()
		if err != nil || len(entries) != 1 || !strings.HasPrefix(entries[0].Body, "Ghost (test-model,") {
			t.Fatal("missing attributed entry", err)
		}
		if realm == "canary" {
			if _, err := os.Stat(prod); !os.IsNotExist(err) {
				t.Fatal("canary touched production")
			}
		}
	}
	// Nothing new happened: that is a quiet day, not a failure, and nobody is asked.
	before := calls.Load()
	run(newCfg(), exitOK, "run", "--once")
	if calls.Load() != before {
		t.Fatal("asked for a page about a quiet day")
	}
	if syncs.Load() != 1 {
		t.Fatalf("only the enrolled production waking should sync, got %d calls", syncs.Load())
	}
	water(canary, "fern")
	server.Close()
	run(newCfg(), exitPartial, "run", "--once")
	entries, err := (diary.Diary{Path: canary.DiaryPath()}).Read()
	if err != nil || len(entries) != 3 || !strings.HasPrefix(entries[0].Body, "Go record:") {
		t.Fatal("missing attributed fallback", err)
	}
}
