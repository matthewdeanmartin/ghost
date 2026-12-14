package photos

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestGroundedLabel(t *testing.T) {
	for _, s := range []string{"horsemute", "horse ride", "horse/field", "orse", "A Horse", "horse in field"} {
		if groundedLabel(s, "A horse in a field.") != "" {
			t.Fatal(s)
		}
	}
	if groundedLabel("running shoes", "Running in red shoes.") != "running shoes" {
		t.Fatal("lost grounded subject")
	}
}

func TestLocalReviewAndExplicitFiling(t *testing.T) {
	ctx := context.Background()
	l, err := Open(t.TempDir(), t.TempDir(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	defer l.DB.Close()
	data, err := os.ReadFile("../../../models/photobench/fixtures/mock1.png")
	if err != nil {
		t.Fatal(err)
	}
	write := func(p string, b []byte) {
		t.Helper()
		if err := os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	src := filepath.Join(l.Root, "private-name.png")
	write(src, data)
	write(filepath.Join(l.Root, "pair.png"), data)
	write(filepath.Join(l.Root, "pair.xmp"), nil)
	sub := filepath.Join(l.Root, "Existing")
	if err = os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(sub, "inside.png"), data)
	calls := 0
	l.HTTP.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("x-api-key") != "" {
			t.Fatal("leaked key")
		}
		var response string
		switch r.URL.String() {
		case VisionURL + "/props":
			response = `{"model_path":"Qwen3VL-2B-Instruct-Q4_K_M.gguf","modalities":{"vision":true}}`
		case GraniteURL + "/props":
			response = `{"model_path":"granite-4.1-3b-Q3_K_S.gguf","modalities":{"vision":false}}`
		case VisionURL + "/v1/chat/completions":
			calls++
			b, e := io.ReadAll(r.Body)
			if e != nil || bytes.Contains(b, []byte("private-name")) || !bytes.Contains(b, []byte("data:image/jpeg;base64,")) {
				t.Fatal("bad or identifying image request")
			}
			value := "A message in a chat window"

			response = fmt.Sprintf(`{"choices":[{"message":{"content":%q},"finish_reason":"stop"}]}`, value)
		case GraniteURL + "/v1/chat/completions":
			calls++
			response = `{"choices":[{"message":{"content":"A"},"finish_reason":"stop"}]}`
		default:
			t.Fatalf("unexpected request %s", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response))}, nil
	})
	var rows []Review
	emit := func(r Review) error { rows = append(rows, r); return nil }
	if err = l.ReviewLocal(ctx, "smol", 10, emit); err == nil {
		t.Fatal("accepted wrong weights")
	}
	for range 2 {
		if err = l.ReviewLocal(ctx, "qwen", 10, emit); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 2 || len(rows) != 1 || rows[0].Album != "screenshots" {
		t.Fatal(calls, rows)
	}
	id := rows[0].ID
	rows = nil
	if err = l.Reviews(ctx, 10, emit); err != nil || len(rows) != 1 || rows[0].ID != id {
		t.Fatal(rows, err)
	}
	var n int
	if e := l.DB.QueryRow("SELECT (SELECT count(*) FROM photo)+(SELECT count(*) FROM move)+(SELECT count(*) FROM published_tags)").Scan(&n); e != nil || n != 0 {
		t.Fatal(n, e)
	}
	for _, bad := range []string{"", "keep", "../../escape", "suggested", "objects"} {
		if _, e := l.FileReviewed(ctx, id, bad); e == nil {
			t.Fatal(bad)
		}
	}
	write(src, []byte("changed"))
	if _, err = l.FileReviewed(ctx, id, "memes"); err == nil {
		t.Fatal("changed photo accepted")
	}
	write(src, data)
	write(src+".xmp", nil)
	if _, err = l.FileReviewed(ctx, id, "memes"); err == nil {
		t.Fatal("new companion ignored")
	}
	if err = os.Remove(src + ".xmp"); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		// Operator can override the proposal. Undo must include the explicit album.
		batch, e := l.FileReviewed(ctx, id, "Memes")
		if e != nil {
			t.Fatal(e)
		}
		if b, e := os.ReadFile(filepath.Join(l.Root, "Curated", "Memes", filepath.Base(src))); e != nil || !bytes.Equal(b, data) {
			t.Fatal(e)
		}
		if count, e := l.Undo(ctx, batch); e != nil || count != 1 {
			t.Fatal(count, e)
		}
		if _, e := l.FileReviewed(ctx, id, "memes"); e == nil {
			t.Fatal("reapplied undone move")
		}
	}
	if b, e := os.ReadFile(src); e != nil || !bytes.Equal(b, data) {
		t.Fatal("lost original")
	}
}

func TestPreviewDoesNotPublishAndTruncationFails(t *testing.T) {
	l, e := Open(t.TempDir(), t.TempDir(), "", "")
	if e != nil {
		t.Fatal(e)
	}
	defer l.DB.Close()
	ctx := context.Background()
	if _, e = l.DB.Exec("INSERT INTO photo(hash,caption) VALUES('abc','cat')"); e != nil {
		t.Fatal(e)
	}
	finish := "stop"
	l.HTTP.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": "animals|cat"}, "finish_reason": finish}}})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b))}, nil
	})
	if cat, e := l.classify(ctx, file{Hash: "abc"}, true); e != nil || cat != "animals" {
		t.Fatal(cat, e)
	}
	finish = "length"
	if _, e = l.classify(ctx, file{Hash: "abc"}, false); e == nil {
		t.Fatal("accepted truncated reply")
	}
	var cat, tags string
	if e = l.DB.QueryRow("SELECT category,tags FROM photo WHERE hash='abc'").Scan(&cat, &tags); e != nil || cat != "" || tags != "[]" {
		t.Fatal(cat, tags, e)
	}
}
