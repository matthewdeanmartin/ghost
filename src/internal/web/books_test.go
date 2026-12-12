package web

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestBooksPageReadsConfiguredLibraryAndDeliveredLetter(t *testing.T) {
	s, st := newTestServer(t)
	s.Cfg.StateDir = t.TempDir()
	s.Cfg.Books.Library = filepath.Join(s.Cfg.StateDir, "My Library")
	if err := os.Mkdir(s.Cfg.Books.Library, 0700); err != nil {
		t.Fatal(err)
	}
	view := func() BooksPage {
		t.Helper()
		var p BooksPage
		if getJSON(t, s, "/api/v1/books", &p) != 200 {
			t.Fatal("books unavailable")
		}
		return p
	}
	if got := view(); got.LibraryStatus != "missing" {
		t.Fatal(got)
	}
	path := filepath.Join(s.Cfg.Books.Library, "metadata.db")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("page created a library")
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("CREATE TABLE books(title TEXT)"); err != nil {
		t.Fatal(err)
	}
	if got := view(); got.LibraryStatus != "ready" || got.Count != 0 || got.Database != path {
		t.Fatal(got)
	}
	if _, err = db.Exec("INSERT INTO books VALUES ('One title'),('One title')"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err = st.StartRun(ctx, "library", "manual"); err != nil {
		t.Fatal(err)
	}
	cur := filepath.Join(s.Cfg.MaildirPath(), "cur")
	if err = os.MkdirAll(cur, 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(cur, "reading"), []byte("Subject: [ghost] from the bookshelf\r\n\r\nA book to read."), 0600); err != nil {
		t.Fatal(err)
	}
	ids := map[string]int64{}
	for _, item := range []struct{ name, subject string }{{"reading", "[prod] " + store.BooksSubject}, {"alert", "[ghost] disk"}} {
		if ids[item.name], err = st.InsertLetter(ctx, store.Letter{RunID: "library", Subject: item.subject, Path: filepath.Join(s.Cfg.MaildirPath(), "new", item.name), MessageID: item.name}); err != nil {
			t.Fatal(err)
		}
	}
	if got := view(); got.Count != 2 || got.LetterRun != "library" || !strings.Contains(got.LetterText, "A book to read.") {
		t.Fatal(got)
	}
	if err = os.WriteFile(filepath.Join(cur, "next"), []byte("Subject: reading\r\n\r\nThis week's book."), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = st.InsertLetter(ctx, store.Letter{RunID: "library", Subject: store.BooksSubject, Path: filepath.Join(cur, "next"), MessageID: "next"}); err != nil {
		t.Fatal(err)
	}
	if got := view(); !strings.Contains(got.LetterText, "This week's book.") {
		t.Fatal(got)
	}
	var archived BooksPage
	if getJSON(t, s, fmt.Sprintf("/api/v1/books?letter=%d", ids["reading"]), &archived) != 200 || !strings.Contains(archived.LetterText, "A book to read.") {
		t.Fatal(archived)
	}
	for _, id := range []int64{ids["alert"], 9999} {
		if getJSON(t, s, fmt.Sprintf("/api/v1/books?letter=%d", id), &archived) != 404 {
			t.Fatalf("unexpected reading letter for %d", id)
		}
	}
}
