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
//  2. Mutations require same-origin JSON POSTs with a custom header.
//
//  3. Only an explicit human chat or picker request can select a model profile.
//     Approving a proposal records an approval; running it is a
//     separate concern owned by the ghost, which re-checks the allowlist.
//     Approval is not execution -- see CONTRIBUTING.md.
package web

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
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

	observationOnly bool
	mux             *http.ServeMux
	shellC          shellCache
	slotC           slotCache
	chat            chatWorker
	backups         backupWorker

	// Serve describes how the site is served (for the tasks page).
	Serve   ServeInfo
	harness harnessBox

	// samePeer, when set, is required of every connection: it reports
	// whether the process at the other end runs as the same Windows user as
	// this server. Set by Listen from Options; nil in unit tests, which drive
	// the handler directly and have no socket.
	samePeer func(local, remote net.Addr) error
	proxy    *Proxy
}

// Options are how the site is served. The bind host is not among them.
type Options struct {
	Port int
	// CertFile and KeyFile, both set, serve HTTPS (mkcert; see
	// spec/HISTORY.md, S13). Both empty serves HTTP.
	CertFile, KeyFile string
	// SameUser refuses any connection whose client process is not running as
	// the user who runs the ghost. See internal/winauth for what that does
	// and does not protect against.
	SameUser        bool
	ObservationOnly bool
	// Proxy admits a reverse proxy on this computer. See Proxy.
	Proxy *Proxy
}

// Proxy is a reverse proxy running under an account of its own. It is how a
// headless installation is reached from the home network: the proxy holds the
// LAN socket and the certificate, and this site stays on loopback.
//
// The password is checked HERE, not only at the proxy, so a proxy configured
// without one serves nobody. It is long and generated, which is why a plain
// SHA-256 is enough to keep.
type Proxy struct {
	Check func(local, remote net.Addr) error // the peer is the proxy's account
	Hash  [32]byte                           // SHA-256 of the site password
	Host  string                             // the one name it may be asked for
}

func (p *Proxy) admits(r *http.Request) bool {
	_, password, ok := r.BasicAuth()
	sum := sha256.Sum256([]byte(password))
	return ok && strings.EqualFold(r.Host, p.Host) && subtle.ConstantTimeCompare(sum[:], p.Hash[:]) == 1
}

type peerKey struct{}

// peerVerdict wraps the check's result: a bare nil error on a context is
// indistinguishable from no verdict at all.
type peerVerdict struct {
	err     error
	proxied bool // the proxy, so the request must carry the password
}

func New(st *store.Store, cfg *config.Config, log func(string, ...any)) (*Server, error) {
	s := &Server{Store: st, Cfg: cfg, Log: log}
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

// SameUserCheck is the per-connection same-user check, for the post office
// (S46), which answers the same people the site does.
func SameUserCheck() (func(local, remote net.Addr) error, error) { return sameUserCheck() }

// Listen binds loopback and serves until ctx is done.
func (s *Server) Listen(ctx context.Context, o Options) error {
	s.backups.ctx = ctx
	addr := Addr(o.Port)
	if o.ObservationOnly && !o.SameUser {
		return errors.New("observation requires a checked peer")
	}
	if o.Proxy != nil && (!o.SameUser || o.Proxy.Check == nil || o.Proxy.Host == "" || o.Proxy.Hash == [32]byte{}) {
		return errors.New("a proxy needs a checked peer, a host name and a password")
	}
	s.proxy = o.Proxy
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
	var handler http.Handler = s.mux
	if o.ObservationOnly {
		s.observationOnly = true
		handler = observationHandler(handler)
	} else if err := s.Store.InterruptChats(ctx); err != nil {
		ln.Close()
		return err
	}
	srv := &http.Server{
		Handler:           s.secure(handler),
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
			v := peerVerdict{err: s.samePeer(conn.LocalAddr(), conn.RemoteAddr())}
			if v.err != nil && s.proxy != nil && s.proxy.Check(conn.LocalAddr(), conn.RemoteAddr()) == nil {
				v = peerVerdict{proxied: true}
			}
			return context.WithValue(c, peerKey{}, v)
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
				http.Error(w, "this site answers only the user who runs the ghost", http.StatusForbidden)
				s.logf("REFUSED request from %s: %v", r.RemoteAddr, v)
				return
			}
			if pv.proxied && (s.proxy == nil || !s.proxy.admits(r)) {
				w.Header().Set("WWW-Authenticate", `Basic realm="ghost", charset="UTF-8"`)
				http.Error(w, "password needed", http.StatusUnauthorized)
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

// Observation sites expose local evidence only. Keep this independent of UI flags.
func observationHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "read only", http.StatusMethodNotAllowed)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			switch r.URL.Path {
			case "/api/v1/capabilities", "/api/v1/self", "/api/v1/memory", "/api/v1/wakings",
				"/api/v1/harness/model", "/api/v1/harness/storage", "/api/v1/diary", "/api/v1/shell",
				"/api/v1/overview", "/api/v1/sensors", "/api/v1/runs", "/api/v1/findings":
			default:
				if !strings.HasPrefix(r.URL.Path, "/api/v1/sensors/linux_") &&
					!strings.HasPrefix(r.URL.Path, "/api/v1/runs/") &&
					!strings.HasPrefix(r.URL.Path, "/api/v1/wakings/") {
					http.NotFound(w, r)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) routes() {
	m := http.NewServeMux()

	// ---- the Angular UI (S16): everything not matched below. The
	// server-rendered pages it replaced (templates.go) are gone.
	m.HandleFunc("/", s.spa(uiFS()))

	// An unknown API path is a 404, never the app's index.html.
	m.HandleFunc("/api/", http.NotFound)

	// ---- THE ENTIRE WRITE SURFACE. All POST, all JSON
	// with the X-Ghost-Write header (S16).
	m.HandleFunc("/api/decide", s.postOnly(s.apiDecide, DecideRequest{}))
	m.HandleFunc("/api/undecide", s.postOnly(s.apiUndecide, UndecideRequest{}))
	m.HandleFunc("/api/v1/suggestions/decline", s.postOnly(s.apiDecline, DeclineRequest{}))
	m.HandleFunc("/api/v1/chat/events", s.chatEvents)
	m.HandleFunc("/api/v1/chat/send", s.postOnly(s.sendChat, ChatRequest{}))
	m.HandleFunc("/api/v1/chat/read", s.postOnly(s.markChatRead, ChatRead{}))
	m.HandleFunc("/api/v1/memory/pin", s.postOnly(s.apiPin, PinRequest{}))
	m.HandleFunc("/api/v1/ghost/garden/set", s.postOnly(s.apiGarden, GardenRequest{}))
	m.HandleFunc("/api/v1/ghost/caretaker/set", s.postOnly(s.saveCaretaker, CaretakerRequest{}))
	m.HandleFunc("/api/v1/caretaker/memory/set", s.postOnly(s.saveCaretakerMemory, CaretakerMemoryRequest{}))
	m.HandleFunc("/api/v1/harness/backup", s.postOnly(s.apiBackup, BackupRequest{}))
	m.HandleFunc("/api/v1/harness/switch", s.postOnly(s.apiSwitchModel, SwitchRequest{}))
	m.HandleFunc("/api/v1/settings/cloud/set", s.postOnly(s.saveCloud, CloudRequest{}))
	m.HandleFunc("/api/v1/settings/set", s.postOnly(s.apiSetFeature, FeatureRequest{}))
	m.HandleFunc("/api/v1/runbooks/request", s.postOnly(s.requestRunbook, RunbookRequest{}))
	m.HandleFunc("/api/label", s.postOnly(s.apiLabel, LabelRequest{}))

	// ---- the read API (S16): typed, versioned, GET only, every one.
	for path, h := range map[string]func(*http.Request) (any, error){
		"/api/v1/suggestions":    s.v1Suggestions,
		"/api/v1/shell":          s.v1Shell,
		"/api/v1/overview":       s.v1Overview,
		"/api/v1/runs":           s.v1Runs,
		"/api/v1/runs/":          s.v1Run,
		"/api/v1/findings":       s.v1Findings,
		"/api/v1/approvals":      s.v1Approvals,
		"/api/v1/sensors":        s.v1Sensors,
		"/api/v1/wakings":        s.v1Wakings,
		"/api/v1/wakings/":       s.v1Waking,
		"/api/v1/self":           s.v1Self,
		"/api/v1/diary":          s.v1Diary,
		"/api/v1/mail":           s.v1Mail,
		"/api/v1/memory":         s.v1Memory,
		"/api/v1/tasks":          s.v1Tasks,
		"/api/v1/settings":       s.v1Settings,
		"/api/v1/settings/cloud": s.v1Cloud,
		"/api/v1/capabilities":   s.v1Capabilities,
		"/api/v1/runbooks":       s.v1Runbooks,

		"/api/v1/sensors/":        s.v1Sensor,
		"/api/v1/files/drives":    s.v1Drives,
		"/api/v1/files/desktop":   s.v1Desktop,
		"/api/v1/files/downloads": s.v1Downloads,
		"/api/v1/chat/recorded":   s.recordedChats,
		"/api/v1/chat":            s.v1Chat,
		"/api/v1/chat/thread":     s.v1ChatThread,
		"/api/v1/chat/notice":     s.v1ChatNotice,
		"/api/v1/books":           s.v1Books,
		"/api/v1/docker":          s.v1Docker,
		"/api/v1/ghost/garden":    s.v1Garden,
		"/api/v1/ghost/caretaker": s.v1Caretaker,
		"/api/v1/cases":           s.v1Cases,
		"/api/v1/observe/changes": s.v1Changes,
		"/api/v1/hive":            s.v1Hive,
		"/api/v1/harness/hosted":  s.v1Hosted,
		"/api/v1/harness/backups": s.v1Backups,
		"/api/v1/harness/picker":  s.v1Picker,
		"/api/v1/harness/model":   s.v1HarnessModel,
		"/api/v1/harness/storage": s.v1HarnessStorage,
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
		// JSON only. The HTML forms that posted here went with the classic
		// pages, and a form is exactly what a cross-site page can send.
		if !isJSON(r) {
			http.Error(w, "writes are JSON", http.StatusUnsupportedMediaType)
			s.logf("write refused (415): %s %s", r.URL.Path, r.Header.Get("Content-Type"))
			return
		}
		if err := jsonToForm(r, req); err != nil {
			if _, sensitive := req.(CloudRequest); sensitive {
				err = errors.New("invalid cloud settings request")
			}
			http.Error(w, err.Error(), http.StatusBadRequest)
			s.logf("write refused (400): %v", err)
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
