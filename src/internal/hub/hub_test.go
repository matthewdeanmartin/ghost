package hub

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	if c, err := Load(dir); c != nil || err != nil {
		t.Fatal(c, err)
	}
	for text, ok := range map[string]bool{
		`{"url":"https://hub.example","machine":"attic","key":"k"}`:   true,
		`{"url":"http://hub.example","machine":"attic","key":"k"}`:    false,
		`{"url":"https://a:b@127.0.0.1","machine":"m","key":"k"}`:     false,
		`{"url":"https://hub.example","machine":"attic"}`:             false,
		`{"url":"http://127.0.0.1:8787","machine":"attic","key":"k"}`: true,
	} {
		if err := os.WriteFile(filepath.Join(dir, File), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if c, err := Load(dir); (err == nil) != ok || ok && c.Agent != "Dot" {
			t.Error(text, c, err)
		}
	}
}

func TestSendLeavesKeysAtHomeAndFollowsNoRedirect(t *testing.T) {
	var got string
	elsewhere := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("followed a redirect") }))
	defer elsewhere.Close()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)
		http.Redirect(w, r, elsewhere.URL, http.StatusTemporaryRedirect)
	}))
	defer s.Close()
	c := Config{URL: s.URL, Machine: "attic", Key: "k"}
	_, err := c.Send(context.Background(), "abc", "a test", &Profile{Facts: []Fact{{Value: "password=hunter2"}}}, store.Unsent{Cases: []store.HouseCase{{ID: 1, Summary: "started with password=hunter2 " + strings.Repeat("x", 9000), Evidence: []string{"token: abcdef"}}}})
	if err == nil || strings.Contains(err.Error(), s.URL) {
		t.Fatal(err)
	}
	if strings.Contains(got, "hunter2") || strings.Contains(got, "abcdef") || len(got) > 4000 {
		t.Fatal(got)
	}
}
