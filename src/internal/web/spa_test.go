package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func fakeUI() fstest.MapFS {
	return fstest.MapFS{
		"index.html":  {Data: []byte(`<!doctype html><app-root></app-root><script src="main-ABC.js"></script>`)},
		"main-ABC.js": {Data: []byte(`console.log(1)`)},
		"favicon.ico": {Data: []byte{0}},
	}
}

func serveUI(s *Server, ui http.HandlerFunc, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	req.RemoteAddr = "127.0.0.1:1"
	w := httptest.NewRecorder()
	s.secure(ui).ServeHTTP(w, req)
	return w
}

func TestSPAServesAppAndFallsBack(t *testing.T) {
	s, _ := newTestServer(t)
	ui := s.spa(fakeUI())
	for path, want := range map[string]string{
		"/":            "<app-root>",
		"/wakings":     "<app-root>", // a reload on a client route lands in the app
		"/waking/12":   "<app-root>",
		"/main-ABC.js": "console.log",
	} {
		w := serveUI(s, ui, path)
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %q", path, w.Code, w.Body.String())
		}
	}
	if w := serveUI(s, ui, "/main-OLD.js"); w.Code != http.StatusNotFound {
		t.Errorf("a missing asset got %d, want 404 (never index.html served as a script)", w.Code)
	}
	if cc := serveUI(s, ui, "/").Header().Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("index.html Cache-Control %q", cc)
	}
	if cc := serveUI(s, ui, "/main-ABC.js").Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("hashed asset Cache-Control %q", cc)
	}
}

func TestBenchArchive(t *testing.T) {
	s, _ := newTestServer(t)
	f := fakeUI()
	f["bench/index.html"] = &fstest.MapFile{Data: []byte("Lenovo")}
	f["bench/bees.html"] = &fstest.MapFile{Data: []byte("Mini PC")}
	for path, want := range map[string]string{"/bench/": "Lenovo", "/bench/bees.html": "Mini PC"} {
		w := serveUI(s, s.spa(f), path)
		if w.Code != 200 || w.Body.String() != want || w.Header().Get("Cache-Control") != "no-cache" {
			t.Fatalf("archive %s: %d %q %v", path, w.Code, w.Body, w.Header())
		}
	}
}

func TestSPAPlaceholderWhenNotBuilt(t *testing.T) {
	s, _ := newTestServer(t)
	w := serveUI(s, s.spa(nil), "/")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "make build") || !strings.Contains(w.Body.String(), "/api/v1/") {
		t.Errorf("placeholder: %d %s", w.Code, w.Body.String())
	}
}

// The app may run only its own scripts, and HTML may enter the page only
// through Angular's named Trusted Types policies.
func TestCSPRunsOnlyOwnScripts(t *testing.T) {
	s, _ := newTestServer(t)
	csp := get(t, s, "/api/v1/shell", context.Background()).Header().Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'none'", "script-src 'self';", "require-trusted-types-for 'script'",
		"frame-ancestors 'none'", "base-uri 'self'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP lacks %q: %s", want, csp)
		}
	}
	for _, bad := range []string{"unsafe-eval", "script-src 'self' 'unsafe-inline'", "http:", "https:", "*"} {
		if strings.Contains(csp, bad) {
			t.Errorf("CSP has %q: %s", bad, csp)
		}
	}
}

func TestUnknownAPIIsNotTheApp(t *testing.T) {
	s, _ := newTestServer(t)
	if w := get(t, s, "/api/nonsense", context.Background()); w.Code != http.StatusNotFound {
		t.Errorf("/api/nonsense: %d, want 404", w.Code)
	}
}
