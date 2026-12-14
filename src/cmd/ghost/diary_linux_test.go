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

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/diary"
)

func TestLinuxLocalDiary(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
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
			if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Messages) != 2 || !strings.Contains(body.Messages[1].Content, "Memory available") || body.Grammar == "" {
				t.Error("missing evidence or grammar")
			}
			reply := `{"note":"You had a quiet evening.","diary":"I wonder how the morning will look."}`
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
		for range 2 {
			run(newCfg(), exitOK, "run", "--"+realm, "--opportunity")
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
	if calls.Load() != 2 {
		t.Fatal("duplicate reflection", calls.Load())
	}
	server.Close()
	run(newCfg(), exitPartial, "run", "--once")
	entries, err := (diary.Diary{Path: canary.DiaryPath()}).Read()
	if err != nil || len(entries) != 2 || !strings.HasPrefix(entries[0].Body, "Go record:") {
		t.Fatal("missing attributed fallback", err)
	}
}
