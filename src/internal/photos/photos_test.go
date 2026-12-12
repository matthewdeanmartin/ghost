package photos

import (
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A second scan after a local move must hit Immich's checksum check, retain
// exactly one copy and keep every byte of the local original.
func TestImportCopiesAndSurvivesRename(t *testing.T) {
	root := t.TempDir()
	data := []byte("sample bytes")
	sum := sha1.Sum(data)
	hash := base64.StdEncoding.EncodeToString(sum[:])
	uploads := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "test" {
			t.Error("missing key")
		}
		switch r.URL.Path {
		case "/api/server/media-types":
			fmt.Fprint(w, `{"image":[".jpg"]}`)
		case "/api/assets/bulk-upload-check":
			var body struct {
				Assets []struct{ ID, Checksum string }
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Assets) != 1 {
				t.Error("bad check")
				return
			}
			a := body.Assets[0]
			if a.Checksum != hash {
				t.Error("bad checksum")
			}
			action := "accept"
			if uploads != 0 {
				action = "reject"
			}
			asset := ""
			if uploads != 0 {
				asset = "id"
			}
			json.NewEncoder(w).Encode(map[string]any{"results": []map[string]string{{"id": a.ID, "action": action, "reason": "duplicate", "assetId": asset}}})
		case "/api/assets":
			f, h, err := r.FormFile("assetData")
			if err != nil {
				t.Error(err)
				return
			}
			defer f.Close()
			b, err := io.ReadAll(f)
			if err != nil || string(b) != string(data) || h.Filename != "original.jpg" {
				t.Error("wrong upload")
			}
			uploads++
			fmt.Fprint(w, `{"id":"id","status":"created"}`)
		case "/api/tags":
			fmt.Fprint(w, `[{"id":"tag-id"}]`)
		case "/api/tags/assets":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected API %s", r.URL.Path)
		}
	}))
	defer server.Close()
	l, err := Open(root, t.TempDir(), server.URL, "test")
	if err != nil {
		t.Fatal(err)
	}
	defer l.DB.Close()
	file := filepath.Join(root, "original.jpg")
	if err = os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "notes.pdf"), []byte("leave alone"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := l.DB.Exec("INSERT INTO photo(hash,category,tags) VALUES(?,?,?)", fmt.Sprintf("%x", sum), "nature", `["river"]`); err != nil {
		t.Fatal(err)
	}
	if s, err := l.Import(context.Background(), false); err != nil || s.Created != 1 || s.Tagged != 0 {
		t.Fatal(s, err)
	}
	dst := filepath.Join(root, "old", "renamed.jpg")
	if err = os.Mkdir(filepath.Dir(dst), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(file, dst); err != nil {
		t.Fatal(err)
	}
	if s, err := l.Import(context.Background(), true); err != nil || s.Existing != 1 || uploads != 1 || s.Tagged != 1 {
		t.Fatal(s, err, uploads)
	}
	if b, err := os.ReadFile(dst); err != nil || string(b) != string(data) {
		t.Fatal("lost original", err)
	}
}

func TestClassificationStaysInVocabulary(t *testing.T) {
	for _, answer := range []string{"../outside|tag", "people|../bad", "food|a,b,c,d", "food|nice,not valid"} {
		if _, _, err := parseClass(answer); err == nil {
			t.Errorf("accepted %q", answer)
		}
	}
	c, tags, err := parseClass("food|coffee,drink,coffee")
	if err != nil || c != "food" || len(tags) != 2 {
		t.Fatal(c, tags, err)
	}
}

// Use cached decisions and fixture HTTP responses so the real move and its
// undo run without a model, on a disposable Pictures tree.
func TestPhotoMoveAndUndo(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows no-replace move")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/props" {
			fmt.Fprint(w, `{"model_path":"granite.gguf","modalities":{"vision":false}}`)
			return
		}
		fmt.Fprint(w, `{"image":[".jpg"]}`)
	}))
	defer srv.Close()
	l, err := Open(t.TempDir(), t.TempDir(), srv.URL, "test")
	if err != nil {
		t.Fatal(err)
	}
	defer l.DB.Close()
	orig := http.DefaultTransport
	l.HTTP.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		r.URL.Host = strings.TrimPrefix(srv.URL, "http://")
		return orig.RoundTrip(r)
	})
	src := filepath.Join(l.Root, "cup.jpg")
	if err = os.WriteFile(src, []byte("cup"), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := l.inspect(src)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = l.DB.Exec("INSERT INTO photo(hash,caption,category) VALUES(?,'caption','food')", p.Hash); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if s, e := l.Curate(ctx, 10, true); e != nil || s.Planned != 1 || s.Moved != 0 {
		t.Fatal(s, e)
	}
	companion := src + ".xmp"
	if err = os.WriteFile(companion, []byte("sidecar"), 0600); err != nil {
		t.Fatal(err)
	}
	if s, e := l.Curate(ctx, 10, false); e != nil || s.Kept != 1 || s.Moved != 0 {
		t.Fatal(s, e)
	}
	if err = os.Remove(companion); err != nil {
		t.Fatal(err)
	}
	s, e := l.Curate(ctx, 10, false)
	if e != nil || s.Moved != 1 {
		t.Fatal(s, e)
	}
	dest := filepath.Join(l.Root, "Curated", "Food", "cup.jpg")
	if err = os.WriteFile(src, []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, e = l.Undo(ctx, s.Batch); e == nil {
		t.Fatal("overwrote occupied original")
	}
	if err = os.Remove(src); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(dest, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, e = l.Undo(ctx, s.Batch); e == nil {
		t.Fatal("undo moved changed content")
	}
	if err = os.WriteFile(dest, []byte("cup"), 0600); err != nil {
		t.Fatal(err)
	}
	if n, e := l.Undo(ctx, s.Batch); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	if s, e := l.Curate(ctx, 10, false); e != nil || s.Moved != 0 {
		t.Fatal("repeated undone move", s, e)
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
