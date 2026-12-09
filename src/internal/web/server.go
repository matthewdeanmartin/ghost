// Package web serves the admin site: what the ghost is up to, and the
// approvals the operator owes it.
//
// THREE PROPERTIES THIS PACKAGE MUST KEEP, each with a test in server_test.go:
//
//  1. It binds 127.0.0.1 ONLY. Never 0.0.0.0, never a LAN address, never
//     configurable to one. The operator uses hotel Wi-Fi; a monitoring console
//     reachable from the hotel network is a gift to whoever else is on it.
//     boundary_test.go greps the whole repo for "0.0.0.0" as well.
//
//  2. The WRITE SURFACE IS THREE ENDPOINTS: decide, undecide, label. Nothing
//     else mutates. Everything else is a SELECT.
//
//  3. It never executes anything. No exec.Command in this package, no action
//     dispatch. Approving a proposal records an approval; running it is a
//     separate concern owned by the ghost, which re-checks the allowlist.
//     Approval is not execution -- see CONTRIBUTING.md.
package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// Loopback is not configurable, by design. See property 1.
const Loopback = "127.0.0.1"

type Server struct {
	Store *store.Store
	Cfg   *config.Config
	Log   func(string, ...any)

	tpl    *template.Template
	mux    *http.ServeMux
	shellC shellCache

	// Serve describes how the site is served (for the tasks page).
	Serve   ServeInfo
	harness harnessBox

	// samePeer, when set, is required of every connection: it reports
	// whether the process at the other end runs as the same Windows user as
	// this server. Set by Listen from Options; nil in unit tests, which drive
	// the handler directly and have no socket.
	samePeer func(local, remote net.Addr) error
}

// Options are how the site is served. The bind host is not among them.
type Options struct {
	Port int
	// CertFile and KeyFile, both set, serve HTTPS (mkcert; see
	// spec/sprints/S13-the-ghost-moves-in.md). Both empty serves HTTP.
	CertFile, KeyFile string
	// SameUser refuses any connection whose client process is not running as
	// the user who runs the ghost. See internal/winauth for what that does
	// and does not protect against.
	SameUser bool
}

type peerKey struct{}

// peerVerdict wraps the check's result: a bare nil error on a context is
// indistinguishable from no verdict at all.
type peerVerdict struct{ err error }

func New(st *store.Store, cfg *config.Config, log func(string, ...any)) (*Server, error) {
	s := &Server{Store: st, Cfg: cfg, Log: log}
	t, err := template.New("").Funcs(tplFuncs()).Parse(pages)
	if err != nil {
		return nil, err
	}
	s.tpl = t
	s.routes()
	return s, nil
}

func (s *Server) logf(f string, a ...any) {
	if s.Log != nil {
		s.Log(f, a...)
	}
}

// Addr builds the listen address. Host is hardcoded; only the port varies.
func Addr(port int) string {
	if port <= 0 {
		port = 8787
	}
	return net.JoinHostPort(Loopback, strconv.Itoa(port))
}

func (s *Server) Handler() http.Handler { return s.mux }

// Listen binds loopback and serves until ctx is done.
func (s *Server) Listen(ctx context.Context, o Options) error {
	addr := Addr(o.Port)
	if o.SameUser {
		chk, err := sameUserCheck()
		if err != nil {
			return fmt.Errorf("same-user check unavailable, refusing to serve without it: %w", err)
		}
		s.samePeer = chk
	}
	// net.Listen on an explicit 127.0.0.1 cannot accidentally become a wildcard
	// bind the way ":8787" would.
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           s.secure(s.mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		// The peer is looked up ONCE per connection, right after accept, while
		// the TCP table certainly holds it. The verdict rides on the context.
		ConnContext: func(c context.Context, conn net.Conn) context.Context {
			if s.samePeer == nil {
				return c
			}
			return context.WithValue(c, peerKey{}, peerVerdict{s.samePeer(conn.LocalAddr(), conn.RemoteAddr())})
		},
	}
	go func() {
		<-ctx.Done()
		sh, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(sh)
	}()
	if o.CertFile != "" || o.KeyFile != "" {
		s.logf("admin site on https://%s (loopback only, same user: %t)", addr, o.SameUser)
		err = srv.ServeTLS(ln, o.CertFile, o.KeyFile)
	} else {
		s.logf("admin site on http://%s (loopback only, same user: %t)", addr, o.SameUser)
		err = srv.Serve(ln)
	}
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// secure rejects non-loopback callers and sets conservative headers.
//
// The listener already binds loopback, so this is belt and braces -- but it
// also catches a reverse proxy someone adds later "to make it reachable from
// my phone", which is exactly the change that must fail loudly.
func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
			http.Error(w, "loopback only", http.StatusForbidden)
			s.logf("REFUSED non-loopback request from %s", r.RemoteAddr)
			return
		}
		if s.samePeer != nil {
			// Fail closed: no verdict on the context is a refusal too.
			pv, ok := r.Context().Value(peerKey{}).(peerVerdict)
			v := pv.err
			if !ok {
				v = errors.New("no peer verdict for this connection")
			}
			if v != nil {
				http.Error(w, "this site answers only the Windows user who runs the ghost", http.StatusForbidden)
				s.logf("REFUSED request from %s: %v", r.RemoteAddr, v)
				return
			}
		}
		// No external resources are referenced, so the CSP can be absolute:
		// nothing loads from anywhere. That also means no CDN charting library
		// -- the charts are inline SVG.
		w.Header().Set("Content-Security-Policy", CSP)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) routes() {
	m := http.NewServeMux()

	// ---- the Angular UI (S16): everything not matched below.
	m.HandleFunc("/", s.spa(uiFS()))

	// ---- the classic server-rendered pages, retiring page by page as the
	// Angular UI reaches parity (S16, strangler). Same handlers as before,
	// under /classic/.
	m.HandleFunc("/classic/", s.page(s.handleIndex))
	m.HandleFunc("/classic/runs", s.page(s.handleRuns))
	m.HandleFunc("/classic/findings", s.page(s.handleFindings))
	m.HandleFunc("/classic/approvals", s.page(s.handleApprovals))
	m.HandleFunc("/classic/sensors", s.page(s.handleSensors))
	// /wakings is deliberately a separate list from /runs: most runs contain
	// no conversation at all, and the gap between the two counts is the
	// calm-day gate being visible rather than merely documented.
	m.HandleFunc("/classic/wakings", s.page(s.handleWakings))
	m.HandleFunc("/classic/waking/", s.page(s.handleWaking))
	m.HandleFunc("/classic/run/", s.page(s.handleRun))
	// The ghost itself, rather than the machine. Read-only, every one of them:
	// /mail in particular must never write, because Thunderbird reads the same
	// Maildir and two writers to one spool is how a Maildir gets corrupted.
	m.HandleFunc("/classic/buddha", s.page(s.handleBuddha))
	m.HandleFunc("/classic/diary", s.page(s.handleDiary))
	m.HandleFunc("/classic/memory", s.page(s.handleMemory))
	m.HandleFunc("/classic/mail", s.page(s.handleMail))
	// The ghost's own service: its tasks, logs, database and this site.
	m.HandleFunc("/classic/tasks", s.page(s.handleTasks))

	// An unknown API path is a 404, never the app's index.html.
	m.HandleFunc("/api/", http.NotFound)

	// ---- read API
	m.HandleFunc("/api/health", s.jsonGet(s.apiHealth))
	m.HandleFunc("/api/runs", s.jsonGet(s.apiRuns))
	m.HandleFunc("/api/findings", s.jsonGet(s.apiFindings))
	m.HandleFunc("/api/sensors", s.jsonGet(s.apiSensors))
	m.HandleFunc("/api/proposals", s.jsonGet(s.apiProposals))
	m.HandleFunc("/api/series", s.jsonGet(s.apiSeries))

	// ---- THE ENTIRE WRITE SURFACE. Three endpoints, all POST.
	// Each takes a form (classic pages) or JSON (the Angular UI, S16).
	m.HandleFunc("/api/decide", s.postOnly(s.apiDecide, DecideRequest{}))
	m.HandleFunc("/api/undecide", s.postOnly(s.apiUndecide, UndecideRequest{}))
	m.HandleFunc("/api/label", s.postOnly(s.apiLabel, LabelRequest{}))

	// ---- typed read API for the Angular UI (S16). GET only, every one.
	for path, h := range map[string]func(*http.Request) (any, error){
		"/api/v1/shell":     s.v1Shell,
		"/api/v1/overview":  s.v1Overview,
		"/api/v1/runs":      s.v1Runs,
		"/api/v1/runs/":     s.v1Run,
		"/api/v1/findings":  s.v1Findings,
		"/api/v1/approvals": s.v1Approvals,
		"/api/v1/sensors":   s.v1Sensors,
		"/api/v1/wakings":   s.v1Wakings,
		"/api/v1/wakings/":  s.v1Waking,
		"/api/v1/self":      s.v1Self,
		"/api/v1/diary":     s.v1Diary,
		"/api/v1/mail":      s.v1Mail,
		"/api/v1/memory":    s.v1Memory,
		"/api/v1/tasks":     s.v1Tasks,
	} {
		m.HandleFunc(path, s.jsonGet(h))
	}

	s.mux = m
}

// postOnly refuses anything but POST, so a write can never be triggered by a
// link, a prefetch, or a browser restoring tabs.
func (s *Server) postOnly(h func(http.ResponseWriter, *http.Request) error, req any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if why := crossSite(r); why != "" {
			http.Error(w, "cross-site request refused", http.StatusForbidden)
			s.logf("REFUSED cross-site POST %s: %s", r.URL.Path, why)
			return
		}
		if isJSON(r) {
			if err := jsonToForm(r, req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				s.logf("write refused (400): %v", err)
				return
			}
		}
		if err := h(w, r); err != nil {
			code := http.StatusBadRequest
			switch {
			case errors.Is(err, store.ErrStaleRationale):
				// 409, not 400: the request was well formed, the world moved.
				code = http.StatusConflict
			case errors.Is(err, store.ErrExpired):
				code = http.StatusGone
			}
			http.Error(w, err.Error(), code)
			s.logf("write refused (%d): %v", code, err)
		}
	}
}

func (s *Server) jsonGet(h func(*http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "GET only", http.StatusMethodNotAllowed)
			return
		}
		v, err := h(r)
		if err != nil {
			code := http.StatusBadRequest
			if _, nf := err.(errNotFound); nf {
				code = http.StatusNotFound
			}
			http.Error(w, err.Error(), code)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.Encode(v)
	}
}

func (s *Server) page(h func(*http.Request) (string, any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name, data, err := h(r)
		// Every page carries the shell strip. Injected here rather than in
		// each handler so a new page cannot forget it.
		if m, ok := data.(map[string]any); ok && err == nil {
			m["Shell"] = s.shell(r.Context())
			// And the realm banner: a canary page must never be mistaken
			// for production.
			m["Canary"] = s.Cfg != nil && s.Cfg.IsCanary()
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := s.tpl.ExecuteTemplate(w, name, data); err != nil {
			s.logf("template %s: %v", name, err)
		}
	}
}

func qint(r *http.Request, key string, def int) int {
	if v := r.URL.Query().Get(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func formInt64(r *http.Request, key string) (int64, error) {
	v := strings.TrimSpace(r.FormValue(key))
	if v == "" {
		return 0, fmt.Errorf("%s is required", key)
	}
	return strconv.ParseInt(v, 10, 64)
}

// crossSite reports why a write looks like it came from another site, or "".
//
// WHY. The same-user check cannot stop this one: a malicious page open in the
// operator's own browser can submit a form to https://ghost.local/api/decide,
// and the connection then really is the operator's browser. Found
// 2026-12-09 while planning S16; it had been open since S5.
//
// Browsers mark every request with where it came from. Sec-Fetch-Site says it
// outright; Origin, sent on every cross-site POST, names the page. A request
// with neither is not from a browser page (curl, tests), and a page cannot
// strip them, so allowing that case opens nothing.
func crossSite(r *http.Request) string {
	switch site := r.Header.Get("Sec-Fetch-Site"); site {
	case "", "same-origin", "none":
	default:
		return "Sec-Fetch-Site: " + site
	}
	if o := r.Header.Get("Origin"); o != "" {
		u, err := url.Parse(o)
		if err != nil || u.Host != r.Host {
			return "Origin " + o + " is not " + r.Host
		}
	}
	return ""
}

// CSP is sent on every response. Since S16 the site runs JavaScript, but only
// its own: script-src 'self' admits the bundle embedded in ghost.exe and
// nothing else. No inline script, no eval (the build is AOT), no CDN.
//
// Trusted Types make every write of HTML into the page go through a named
// policy. Angular's are "angular" (its sanitizer) and "angular#unsafe-bypass"
// (bypassSecurityTrust*, used ONLY by the conversation-map pipe). Any other
// innerHTML assignment, including one a dependency sneaks in, is refused.
//
// style-src keeps 'unsafe-inline': Angular puts component styles in <style>
// elements. Styles can't run code; scripts are what this policy is for.
const CSP = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; connect-src 'self'; font-src 'self'; form-action 'self'; " +
	"base-uri 'self'; frame-ancestors 'none'; " +
	"require-trusted-types-for 'script'; trusted-types angular angular#unsafe-bypass"
