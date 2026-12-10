package sensor

import (
	"context"
	"fmt"
	"github.com/matthewdeanmartin/ghost/internal/marker"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestImmichObservation(t *testing.T) {
	for _, tc := range []struct {
		name, ping      string
		status, version int
		delay           bool
		answer          bool
		wantVersion     string
	}{
		{"healthy", `{"res":"pong"}`, 200, 200, false, true, "v3.2.1"}, {"wrong", `{}`, 200, 200, false, false, ""}, {"error", "", 500, 200, false, false, ""}, {"timeout", "", 200, 200, true, false, ""}, {"private version", `{"res":"pong"}`, 200, 401, false, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/server/ping" {
					if tc.delay {
						<-r.Context().Done()
						return
					}
					w.WriteHeader(tc.status)
					fmt.Fprint(w, tc.ping)
				} else {
					w.WriteHeader(tc.version)
					fmt.Fprint(w, `{"major":3,"minor":2,"patch":1}`)
				}
			}))
			defer s.Close()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			p, err := (Immich{URL: s.URL}).observe(ctx, `{"Names":"immich_server","State":"running","Status":"Up (healthy)","Ports":"0.0.0.0:2283->2283/tcp"}
{"Names":"immich_postgres","State":"running","Status":"Up (unhealthy)","Ports":"[::]:2283->2283/tcp"}
{"Names":"immich_redis","State":"exited","Ports":"127.0.0.1:2283->2283/tcp"}`)
			if err != nil || p.Answering != tc.answer || p.Version != tc.wantVersion || len(p.Containers) != 3 {
				t.Fatalf("%+v %v", p, err)
			}
			a, b, c := p.Containers[0], p.Containers[1], p.Containers[2]
			if !a.Exposed || !b.Exposed || c.Exposed || a.Health != "healthy" || b.Health != "unhealthy" || c.State != "exited" {
				t.Fatal(p)
			}
		})
	}
}
func TestImmichReleaseCache(t *testing.T) {
	count := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		if len(r.Header) != 2 || r.UserAgent() != "ghost" || r.Header.Get("Accept") != "application/vnd.github+json" {
			t.Error(r.Header)
		}
		if count > 1 {
			w.WriteHeader(500)
			return
		}
		fmt.Fprint(w, `{"tag_name":"v3.1.0"}`)
	}))
	defer server.Close()
	s := ImmichRelease{t.TempDir(), server.URL}
	ctx := context.Background()
	for range 2 {
		r := s.Read(ctx)
		if !r.OK || r.Payload.(ImmichReleasePayload).Latest != "v3.1.0" {
			t.Fatal(r)
		}
	}
	if count != 1 {
		t.Fatal(count)
	}
	if err := marker.Write(filepath.Join(s.RunDir, "immich_release.json"), map[string]any{"checked_at": time.Now().Add(-25 * time.Hour), "tag": "old"}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		r := s.Read(ctx)
		if !r.OK || r.Payload.(ImmichReleasePayload).Latest != "" {
			t.Fatal(r)
		}
	}
	if count != 2 {
		t.Fatal(count)
	}
}
