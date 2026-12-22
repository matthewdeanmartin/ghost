package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/features"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestSettingsPersistAndReachFilesPages(t *testing.T) {
	s, st := newTestServer(t)
	s.Cfg.Desktop.Mode, s.Cfg.Desktop.Dir = "review", filepath.Join(t.TempDir(), "Desktop")
	s.Cfg.Tidy.Enabled, s.Cfg.Tidy.Dir = true, filepath.Join(t.TempDir(), "Downloads")
	get := func(s *Server, path string, target any) {
		t.Helper()
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s = %d: %s", path, w.Code, w.Body)
		}
		if err := json.Unmarshal(w.Body.Bytes(), target); err != nil {
			t.Fatal(err)
		}
	}
	var flags []features.Flag
	get(s, "/api/v1/settings", &flags)
	if len(flags) != 4 || flags[0].Enabled || !flags[1].Enabled || !flags[2].Enabled || flags[3].Enabled {
		t.Fatalf("initial flags: %+v", flags)
	}
	for _, req := range []FeatureRequest{{"desktop", "on"}, {"downloads", "off"}, {"photos", "off"}} {
		if w := postJSON(s, "/api/v1/settings/set", req, true); w.Code != http.StatusOK {
			t.Fatalf("save %+v = %d: %s", req, w.Code, w.Body)
		}
	}
	reopened, err := store.Open(st.Path())
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	other, err := New(reopened, s.Cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	var desktop DesktopPage
	var downloads DownloadsPage
	get(other, "/api/v1/files/desktop", &desktop)
	get(other, "/api/v1/files/downloads", &downloads)
	get(other, "/api/v1/settings", &flags)
	if !desktop.Files.Enabled || desktop.Mode != "review" || downloads.Enabled || !flags[0].Enabled || flags[1].Enabled || flags[2].Enabled {
		t.Fatalf("saved flags: %+v, Desktop mode %s, Downloads enabled %t", flags, desktop.Mode, downloads.Enabled)
	}
}

func TestSettingsWriteGuard(t *testing.T) {
	s, _ := newTestServer(t)
	for _, tc := range []struct {
		id, site, header string
		status           int
	}{
		{"photos", "cross-site", "1", http.StatusForbidden},
		{"photos", "same-origin", "", http.StatusBadRequest},
		{"unknown", "same-origin", "1", http.StatusBadRequest},
		{"desktop", "same-origin", "1", http.StatusBadRequest}, // no configured root
		{"photos", "same-origin", "1", http.StatusOK},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/settings/set", strings.NewReader(`{"id":"`+tc.id+`","state":"off"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(WriteHeader, tc.header)
		req.Header.Set("Sec-Fetch-Site", tc.site)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Errorf("%+v: got %d (%s)", tc, w.Code, w.Body)
		}
	}
}
