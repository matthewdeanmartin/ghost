package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalCorrespondenceCompatibility(t *testing.T) {
	for _, key := range []string{"GHOST_OWNER", "GHOST_RECIPIENT", "GHOST_DISPLAY_NAME"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want string) {
		t.Helper()
		cfg, err := Load(dir)
		if err != nil || cfg.Recipient != want {
			t.Fatalf("recipient should be %q, config error %v", want, err)
		}
		if got := cfg.RenderCharter("{{DISPLAY_NAME}} uses this laptop."); got != "Alex uses this laptop." {
			t.Fatal(got)
		}
		if cfg.RenderCharter("A letter for {{OWNER_HANDLE}}.") != "A letter for Alex." {
			t.Fatal("unresolved legacy display name")
		}
	}
	write("config.json", `{"recipient":"base@example.invalid","display_name":"Alex"}`)
	write("config.local.json", `{"owner":"legacy@example.invalid"}`)
	check("legacy@example.invalid")
	write("config.local.json", `{"recipient":"","owner":"legacy@example.invalid"}`)
	check("")
	t.Setenv("GHOST_OWNER", "old-env@example.invalid")
	check("old-env@example.invalid")
	t.Setenv("GHOST_RECIPIENT", "new-env@example.invalid")
	check("new-env@example.invalid")
	t.Setenv("GHOST_RECIPIENT", "")
	check("")
}
