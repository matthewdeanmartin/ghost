package photos

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAlbumReplay(t *testing.T) {
	output := os.Getenv("GHOST_ALBUM_REPLAY")
	if output == "" {
		t.Skip("album replay disabled")
	}
	const endpoint = "http://127.0.0.1:18931"
	l := Library{HTTP: &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	ctx := context.Background()
	if err := l.checkModel(ctx, endpoint, "granite-4.1-3b-q3_k_s.gguf", false); err != nil {
		t.Fatal(err)
	}
	input := os.Getenv("GHOST_REPLAY_INPUT")
	if input == "" {
		input = "qwen-albums"
	}
	if input != "qwen-albums" && input != "qwen-local" && input != "smol-local" {
		t.Fatal("unknown replay input")
	}
	src, err := os.Open(filepath.Join("../../../models/photobench/results", input+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	in := json.NewDecoder(src)
	dst, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer dst.Close()
	byName := map[string]photoCase{}
	for _, c := range cases(t) {
		byName[c.File] = c
	}
	for range len(byName) {
		var r observation
		if e := in.Decode(&r); e != nil || byName[r.File].File == "" || r.Caption == "" {
			t.Fatal("missing frozen caption", e)
		}
		c := byName[r.File]
		delete(byName, r.File)
		r.Suggestion = ""
		r.ReviewMS = 0
		start := time.Now()
		r.Folder, err = l.chooseAlbum(ctx, endpoint, r.Caption)
		if err != nil {
			t.Fatal(err)
		}
		r.FolderMS = time.Since(start).Milliseconds()
		c.Folders = c.Album
		c.score(&r)
		if e := json.NewEncoder(dst).Encode(r); e != nil {
			t.Fatal(e)
		}
	}
}
