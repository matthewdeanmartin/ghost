package vault

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func discard(_ member, r io.Reader) error { _, e := io.Copy(io.Discard, r); return e }
func TestArchive(t *testing.T) {
	dir := t.TempDir()
	if d := os.Getenv("GHOST_FIXTURE_ARCHIVE"); d != "" {
		dir = d
	}
	file := filepath.Join(dir, "fiction.7z")
	idx := index{Version: 1, Repo: randomID(), ID: randomID(), Kind: "Files", When: "2026-01-01T00:00:00.000000000Z"}
	open := func(s string) (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(bytes.Repeat([]byte(s), 8193))), nil
	}
	for _, s := range []string{"Desktop/日本語.txt", "Documents/fiction.txt"} {
		if e := idx.add(s, int64(len(s)*8193), open); e != nil {
			t.Fatal(e)
		}
	}
	var b bytes.Buffer
	const pass = "fixture-pass-été"
	if e := idx.write(&b, pass, open); e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(b.Bytes(), []byte("fiction")) || bytes.Contains(b.Bytes(), wide("fiction")) {
		t.Fatal("plaintext")
	}
	if e := create(file, b.Bytes()); e != nil {
		t.Fatal(e)
	}
	if _, e := readArchive(file, pass, discard); e != nil {
		t.Fatal(e)
	}
	if _, e := readArchive(file, "wrong", discard); e == nil {
		t.Fatal("accepted wrong password")
	}
	short := filepath.Join(t.TempDir(), "short.7z")
	must(t, create(short, b.Bytes()[:b.Len()-1]))
	if _, e := readArchive(short, pass, discard); e == nil {
		t.Fatal("accepted truncated archive")
	}
	b.Bytes()[indexSize+33] ^= 1
	bad := filepath.Join(t.TempDir(), "bad.7z")
	if e := create(bad, b.Bytes()); e != nil {
		t.Fatal(e)
	}
	if _, e := readArchive(bad, pass, discard); e == nil {
		t.Fatal("accepted tampering")
	}
}
