package web

// THE ANGULAR UI, embedded (S16). The built app lives in webui/dist, written
// there by `make ui` and compiled into the binary, so the site is still one
// file with no asset path to get wrong at 3am. dist is not in git: a Go-only
// build (an agent, a test) gets a placeholder page instead of a broken one.

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:webui
var webui embed.FS

// uiFS is the built app, or nil when it was not built into this binary.
func uiFS() fs.FS {
	sub, err := fs.Sub(webui, "webui/dist")
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil
	}
	return sub
}

// spa serves the app's files, and index.html for any other path without a
// file extension, so a reload on /wakings/12 lands in the app's router. A
// missing asset (a path WITH an extension) is a 404, never index.html: HTML
// served as a script is a confusing failure.
func (s *Server) spa(ui fs.FS) http.HandlerFunc {
	files := http.FileServerFS(ui)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET")
			http.Error(w, "GET only", http.StatusMethodNotAllowed)
			return
		}
		if ui == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.Write([]byte(placeholder))
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		// The benchmark archive shares its directory URL with the Pages demo.
		if r.URL.Path == "/bench/" {
			name = "bench/index.html"
		}
		if fi, err := fs.Stat(ui, name); err == nil && !fi.IsDir() && name != "index.html" {
			if strings.HasPrefix(name, "bench/") {
				// Reports have stable links across releases, unlike hashed bundles.
				w.Header().Set("Cache-Control", "no-cache")
			} else {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		if path.Ext(name) != "" {
			http.NotFound(w, r)
			return
		}
		// index.html is never cached: it is what points at the current hashes.
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, ui, "index.html")
	}
}

const placeholder = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>ghost - UI not built</title></head>
<body style="font:15px/1.5 system-ui,sans-serif;max-width:640px;margin:40px auto;padding:0 20px">
<h1 style="font-size:20px">The UI was not built into this ghost.exe</h1>
<p>Build it with <code>make build</code> (or <code>make ui</code>, then <code>go build</code>).</p>
<p>The JSON API is unaffected: <a href="/api/v1/overview">/api/v1/overview</a>.</p>
</body></html>`
