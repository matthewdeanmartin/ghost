package features

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/config"
)

// An explicit library stays visible even while the disk is disconnected.
// Discovery only enables inspection, never weekly letters or Docker repairs.
func Library(c *config.Config) string {
	if c.Books.Library != "" {
		return c.Books.Library
	}
	home, _ := os.UserHomeDir()
	return discover(home, os.Getenv("APPDATA"))
}

func discover(home, appdata string) string {
	var prefs struct {
		Path string `json:"library_path"`
	}
	if filepath.IsAbs(appdata) {
		if b, e := os.ReadFile(filepath.Join(appdata, "calibre", "global.py.json")); e == nil {
			_ = json.Unmarshal(b, &prefs)
		}
	}
	for _, dir := range []string{prefs.Path, filepath.Join(home, "Calibre Library")} {
		if !filepath.IsAbs(dir) || strings.HasPrefix(dir, `\\`) || strings.HasPrefix(dir, "//") {
			continue
		}
		if st, e := os.Lstat(filepath.Join(dir, "metadata.db")); e == nil && st.Mode().IsRegular() {
			return dir
		}
	}
	return ""
}

// Admin describes installed providers. These are read-only capabilities,
// separate from operator preferences stored by Set. The platform dispatcher
// selects observation mode independently of the machine profile.
func Admin(c *config.Config, observation bool) []Flag {
	full := !observation
	docker := full && c.HasDocker()
	// A Linux installation has no providers yet for drives, hardware capture,
	// Task Scheduler or a choice of resident model.
	pc := full && !c.Machine.Full
	win := full && runtime.GOOS == "windows" && c.Realm == config.RealmProd
	return []Flag{
		{ID: "writes", Enabled: full},
		{ID: "model", Enabled: c.HasModel()},
		{ID: "chat", Enabled: full && c.HasModel()},
		{ID: "mail", Enabled: full},
		{ID: "automation", Enabled: full},
		{ID: "files", Enabled: pc},
		{ID: "desktop", Enabled: full && c.Desktop.Dir != ""},
		{ID: "downloads", Enabled: full && c.Tidy.Dir != ""},
		{ID: "books", Enabled: full && Library(c) != ""},
		{ID: "calibre_web", Enabled: docker && c.Books.Enabled},
		{ID: "garden", Enabled: full && (c.Realm == config.RealmProd || c.IsCanary()) && c.HasModel()},
		{ID: "backups", Enabled: win},
		{ID: "picker", Enabled: pc && c.HasModel()},
		{ID: "switch_model", Enabled: win && c.SwitchProfile() != ""},
		{ID: "tasks", Enabled: pc},
		{ID: "hardware", Enabled: pc},
		{ID: "docker", Enabled: docker},
		{ID: "immich", Enabled: docker && c.Immich.Dir != ""},
	}
}
