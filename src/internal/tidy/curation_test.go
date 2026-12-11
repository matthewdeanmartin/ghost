package tidy

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/curate"
)

func TestCurationRechecksContentsAtApproval(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "Downloads")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "survey.txt")
	old := time.Now().Add(-48 * time.Hour)
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(src, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(src, old, old); err != nil {
			t.Fatal(err)
		}
	}
	write("terns")
	_, refs, err := Gather(ctx, root, "Downloads", "", "", "", time.Hour, 5, nil)
	if err != nil {
		t.Fatal(err)
	}
	group := curate.Group{Folder: "Field day", Members: []curate.Member{{File: "survey.txt"}}}
	manifest, err := Manifest(ctx, root, "Downloads", group, refs)
	if err != nil {
		t.Fatal(err)
	}
	write("gulls")
	out, err := FileApproved(ctx, root, "Downloads", manifest, time.Hour, 5, nil, nil)
	if err != nil || len(out) != 1 || out[0].Done {
		t.Fatalf("changed file: %+v %v", out, err)
	}
	if got, err := os.ReadFile(src); err != nil || string(got) != "gulls" {
		t.Fatal("source lost")
	}
	if _, err := os.Stat(filepath.Join(root, group.Folder)); !os.IsNotExist(err) {
		t.Fatal("created a folder for a stale approval")
	}
	group.Folder = "../Outside"
	if _, err := Manifest(ctx, root, "Downloads", group, refs); err == nil {
		t.Fatal("accepted a path as a folder name")
	}
}
