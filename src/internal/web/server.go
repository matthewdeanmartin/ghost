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
}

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
func (s *Server) Listen(ctx context.Context, port int) error {
	addr := Addr(port)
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
	}
	go func() {
		<-ctx.Done()
		sh, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(sh)
	}()
	s.logf("admin site on http://%s (loopback only)", addr)
	err = srv.Serve(ln)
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
		// No external resources are referenced, so the CSP can be absolute:
		// nothing loads from anywhere. That also means no CDN charting library
		// -- the charts are inline SVG.
		w.Header().Set("Content-Security-Policy",
			"default-src 'none'; style-src 'unsafe-inline'; img-src data:; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) routes() {
	m := http.NewServeMux()

	// ---- pages
	m.HandleFunc("/", s.page(s.handleIndex))
	m.HandleFunc("/runs", s.page(s.handleRuns))
	m.HandleFunc("/findings", s.page(s.handleFindings))
	m.HandleFunc("/approvals", s.page(s.handleApprovals))
	m.HandleFunc("/sensors", s.page(s.handleSensors))
	// /wakings is deliberately a separate list from /runs: most runs contain
	// no conversation at all, and the gap between the two counts is the
	// calm-day gate being visible rather than merely documented.
	m.HandleFunc("/wakings", s.page(s.handleWakings))
	m.HandleFunc("/waking/", s.page(s.handleWaking))
	// The ghost itself, rather than the machine. Read-only, every one of them:
	// /mail in particular must never write, because Thunderbird reads the same
	// Maildir and two writers to one spool is how a Maildir gets corrupted.
	m.HandleFunc("/buddha", s.page(s.handleBuddha))
	m.HandleFunc("/diary", s.page(s.handleDiary))
	m.HandleFunc("/mail", s.page(s.handleMail))
	m.HandleFunc("/memory", s.page(s.handleMemory))

	// ---- read API
	m.HandleFunc("/api/health", s.jsonGet(s.apiHealth))
	m.HandleFunc("/api/runs", s.jsonGet(s.apiRuns))
	m.HandleFunc("/api/findings", s.jsonGet(s.apiFindings))
	m.HandleFunc("/api/sensors", s.jsonGet(s.apiSensors))
	m.HandleFunc("/api/proposals", s.jsonGet(s.apiProposals))
	m.HandleFunc("/api/series", s.jsonGet(s.apiSeries))

	// ---- THE ENTIRE WRITE SURFACE. Three endpoints, all POST.
	m.HandleFunc("/api/decide", s.postOnly(s.apiDecide))
	m.HandleFunc("/api/undecide", s.postOnly(s.apiUndecide))
	m.HandleFunc("/api/label", s.postOnly(s.apiLabel))

	s.mux = m
}

// postOnly refuses anything but POST, so a write can never be triggered by a
// link, a prefetch, or a browser restoring tabs.
func (s *Server) postOnly(h func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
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
			http.Error(w, err.Error(), http.StatusBadRequest)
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
