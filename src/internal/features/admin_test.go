package features

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/config"
)

func TestAdminProviders(t *testing.T) {
	c := config.Default()
	c.Machine.Profile = "local"
	c.Immich.Dir = "configured"
	docker := true
	c.Machine.Docker = &docker
	check := func(observe bool, want map[string]bool) {
		t.Helper()
		for _, f := range Admin(c, observe) {
			if v, ok := want[f.ID]; ok && v == f.Enabled {
				delete(want, f.ID)
			}
		}
		if len(want) != 0 {
			t.Fatalf("missing or incorrect flags %v", want)
		}
	}
	check(true, map[string]bool{"writes": false, "model": true, "docker": false, "immich": false, "tasks": false, "chat": false})
	check(false, map[string]bool{"writes": true, "model": true, "docker": true, "immich": true, "tasks": true, "chat": true})
	c.Immich.Dir = ""
	check(false, map[string]bool{"docker": true, "immich": false})
	docker = false
	c.Machine.Profile = "go-only"
	check(false, map[string]bool{"model": false, "chat": false, "docker": false})
}

func TestLocalProviders(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	t.Setenv("APPDATA", home)
	c := config.Default()
	c.Machine.Profile = "local"
	c.Desktop.Dir = home
	enabled := func(id string) bool {
		for _, flag := range Admin(c, false) {
			if flag.ID == id {
				return flag.Enabled
			}
		}
		t.Fatal(id)
		return false
	}
	if enabled("books") || enabled("downloads") || !enabled("desktop") {
		t.Fatal("unexpected providers")
	}
	dir := filepath.Join(home, "Calibre Library")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "metadata.db"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "calibre"), 0700); err != nil {
		t.Fatal(err)
	}
	prefs, _ := json.Marshal(map[string]string{"library_path": other})
	if err := os.WriteFile(filepath.Join(home, "calibre", "global.py.json"), prefs, 0600); err != nil {
		t.Fatal(err)
	}
	if discover(home, home) != dir {
		t.Fatal("missing preferred library should fall back")
	}
	if err := os.WriteFile(filepath.Join(other, "metadata.db"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if discover(home, home) != other {
		t.Fatal("ignored calibre preference")
	}
	if !enabled("books") || enabled("calibre_web") || c.Books.Enabled {
		t.Fatal("library and automation must be independent")
	}
}
