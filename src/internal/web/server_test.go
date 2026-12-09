package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func newTestServer(t *testing.T) (*Server, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	cfg := config.Default()
	s, err := New(st, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	return s, st
}

// PROPERTY 1: loopback only, and not configurable otherwise.
func TestAddrIsAlwaysLoopback(t *testing.T) {
	for _, port := range []int{0, 8787, 65535} {
		got := Addr(port)
		if !strings.HasPrefix(got, "127.0.0.1:") {
			t.Errorf("Addr(%d) = %q; must bind loopback only", port, got)
		}
	}
}

func TestNonLoopbackRequestIsRefused(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest("GET", "/api/health", nil)
	req.RemoteAddr = "192.168.1.50:51000" // a laptop on the hotel wifi
	w := httptest.NewRecorder()
	s.secure(s.mux).ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Errorf("status %d, want 403: a non-loopback caller must be refused even if a proxy forwards it", w.Code)
	}
}

func TestLoopbackRequestIsAllowed(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest("GET", "/api/health", nil)
	req.RemoteAddr = "127.0.0.1:51000"
	w := httptest.NewRecorder()
	s.secure(s.mux).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status %d, want 200", w.Code)
	}
}

// PROPERTY 2: the write surface is exactly three endpoints, all POST-only.
func TestWriteEndpointsRefuseGET(t *testing.T) {
	s, _ := newTestServer(t)
	for _, path := range []string{"/api/decide", "/api/undecide", "/api/label"} {
		req := httptest.NewRequest("GET", path, nil)
		req.RemoteAddr = "127.0.0.1:1"
		w := httptest.NewRecorder()
		s.secure(s.mux).ServeHTTP(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("GET %s = %d, want 405: a write must not be reachable by a link or a prefetch",
				path, w.Code)
		}
	}
}

func TestReadEndpointsRefusePOST(t *testing.T) {
	s, _ := newTestServer(t)
	for _, path := range []string{"/api/health", "/api/runs", "/api/findings", "/api/proposals"} {
		req := httptest.NewRequest("POST", path, nil)
		req.RemoteAddr = "127.0.0.1:1"
		w := httptest.NewRecorder()
		s.secure(s.mux).ServeHTTP(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s = %d, want 405", path, w.Code)
		}
	}
}

// THE RATIONALE HASH GUARD. The operator must not be able to approve prose
// they did not read.
func TestApprovalWithStaleRationaleIs409(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	if err := st.StartRun(ctx, "r1", "manual"); err != nil {
		t.Fatal(err)
	}
	id, err := st.InsertProposal(ctx, store.Proposal{
		RunID: "r1", Kind: "ghost_action", Action: "empty_recycle_bin",
		Params: "{}", Rationale: "the bin holds 3.1 GB",
	})
	if err != nil {
		t.Fatal(err)
	}

	post := func(hash string) int {
		form := url.Values{"id": {itoa(id)}, "decision": {"approved"}, "rationale_hash": {hash}}
		req := httptest.NewRequest("POST", "/api/decide", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.RemoteAddr = "127.0.0.1:1"
		w := httptest.NewRecorder()
		s.secure(s.mux).ServeHTTP(w, req)
		return w.Code
	}

	if code := post("deadbeef"); code != http.StatusConflict {
		t.Errorf("stale hash gave %d, want 409 -- approving unread text must be refused", code)
	}
	good := store.RationaleHash("empty_recycle_bin", "{}", "the bin holds 3.1 GB")
	if code := post(good); code != http.StatusSeeOther {
		t.Errorf("correct hash gave %d, want 303", code)
	}
}

// A hash covering only the prose would let params change underneath an
// approval: "empty the recycle bin" must not silently become
// "empty the recycle bin on E:".
func TestHashCoversActionAndParamsNotJustProse(t *testing.T) {
	base := store.RationaleHash("empty_recycle_bin", `{"drive":"C:"}`, "same prose")
	if store.RationaleHash("empty_recycle_bin", `{"drive":"E:"}`, "same prose") == base {
		t.Error("params are not covered by the hash")
	}
	if store.RationaleHash("uninstall_application", `{"drive":"C:"}`, "same prose") == base {
		t.Error("action is not covered by the hash")
	}
}

// Length-prefixing matters: ("ab","c") and ("a","bc") must not collide.
func TestHashIsUnambiguous(t *testing.T) {
	if store.RationaleHash("ab", "c", "") == store.RationaleHash("a", "bc", "") {
		t.Error("hash inputs are ambiguous; concatenation without length prefixes")
	}
}

// Deciding is append-only: a change of mind adds a row, never overwrites.
func TestDecisionsAreAppendOnly(t *testing.T) {
	_, st := newTestServer(t)
	ctx := context.Background()
	st.StartRun(ctx, "r1", "manual")
	id, _ := st.InsertProposal(ctx, store.Proposal{
		RunID: "r1", Kind: "ghost_action", Action: "empty_recycle_bin",
		Params: "{}", Rationale: "why",
	})
	h := store.RationaleHash("empty_recycle_bin", "{}", "why")
	for _, d := range []string{"approved", "deferred", "rejected"} {
		if err := st.Decide(ctx, id, d, "", h); err != nil {
			t.Fatalf("%s: %v", d, err)
		}
	}
	ps, err := st.Proposals(ctx, false, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 1 {
		t.Fatalf("got %d proposals, want 1", len(ps))
	}
	// The LATEST decision wins for display, but all three rows survive.
	if ps[0].Decision != "rejected" {
		t.Errorf("latest decision = %q, want rejected", ps[0].Decision)
	}
}

// A redirect target from a form field is caller-controlled. "//evil.example"
// is a valid protocol-relative URL that a naive prefix check lets through.
func TestRedirectTargetCannotLeaveTheSite(t *testing.T) {
	bad := []string{"//evil.example", "https://evil.example", "http://x", "", "evil"}
	for _, b := range bad {
		if isLocalPath(b) {
			t.Errorf("isLocalPath(%q) = true; that leaves the site", b)
		}
	}
	for _, g := range []string{"/", "/findings", "/approvals?state=all"} {
		if !isLocalPath(g) {
			t.Errorf("isLocalPath(%q) = false; that is a local path", g)
		}
	}
}

// PROPERTY 3: a charting field cannot be supplied by the caller.
func TestSeriesFieldMustBeAllowlisted(t *testing.T) {
	_, st := newTestServer(t)
	ctx := context.Background()
	if _, err := st.Series(ctx, "disk", "$.anything", 30); err == nil {
		t.Error("an arbitrary JSON path was accepted; that is path injection")
	}
	if _, err := st.Series(ctx, "made_up_sensor", "free_pct", 30); err == nil {
		t.Error("an unknown sensor was accepted")
	}
	if _, err := st.Series(ctx, "disk", "free_pct", 30); err != nil {
		t.Errorf("an allowlisted field was refused: %v", err)
	}
}

// A page on another site must not be able to make the operator's browser
// approve something. The connection would pass the same-user check.
func TestCrossSiteWriteIsRefused(t *testing.T) {
	s, _ := newTestServer(t)
	post := func(set func(*http.Request)) int {
		req := httptest.NewRequest("POST", "/api/label", strings.NewReader("finding_id=1&mattered=yes"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.RemoteAddr = "127.0.0.1:51000"
		req.Host = "ghost.local"
		set(req)
		w := httptest.NewRecorder()
		s.secure(s.mux).ServeHTTP(w, req)
		return w.Code
	}
	for name, set := range map[string]func(*http.Request){
		"fetch metadata": func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") },
		"same-site sub":  func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") },
		"foreign origin": func(r *http.Request) { r.Header.Set("Origin", "https://evil.example.invalid") },
		"null origin":    func(r *http.Request) { r.Header.Set("Origin", "null") },
	} {
		if code := post(set); code != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403", name, code)
		}
	}
	// The site's own forms, and non-browser clients, are not refused as cross-site.
	for name, set := range map[string]func(*http.Request){
		"own form": func(r *http.Request) {
			r.Header.Set("Sec-Fetch-Site", "same-origin")
			r.Header.Set("Origin", "https://ghost.local")
		},
		"curl": func(r *http.Request) {},
	} {
		if code := post(set); code == http.StatusForbidden {
			t.Errorf("%s: refused as cross-site", name)
		}
	}
}
