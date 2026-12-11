package web

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"github.com/matthewdeanmartin/ghost/internal/books"
	"github.com/matthewdeanmartin/ghost/internal/mail"
)

type BooksPage struct {
	Library       string `json:"library"`
	Database      string `json:"database"`
	LibraryStatus string `json:"libraryStatus"` // ready, missing, unreadable, or unconfigured
	Count         int    `json:"count"`
	Enabled       bool   `json:"enabled"`
	Genre         string `json:"genre"`
	LetterAt      string `json:"letterAt"`
	LetterRun     string `json:"letterRun"`
	LetterText    string `json:"letterText"`
}

func (s *Server) v1Books(r *http.Request) (any, error) {
	ctx := r.Context()
	cfg := s.Cfg.Books
	p := BooksPage{Library: cfg.Library, Enabled: cfg.Enabled, Genre: cfg.Genre, LibraryStatus: "unconfigured"}
	if cfg.Library != "" {
		p.Database = filepath.Join(cfg.Library, "metadata.db")
		_, err := os.Stat(p.Database)
		switch {
		case errors.Is(err, os.ErrNotExist):
			p.LibraryStatus = "missing"
		case err != nil:
			p.LibraryStatus = "unreadable"
		default:
			p.Count, err = books.CountLibrary(ctx, cfg.Library)
			if err != nil {
				p.LibraryStatus = "unreadable"
			} else {
				p.LibraryStatus = "ready"
			}
		}
	}
	letters, err := s.Store.RecentBookLetters(ctx, 1)
	if err != nil {
		return nil, err
	}
	if len(letters) > 0 {
		l := letters[0]
		p.LetterAt, p.LetterRun = stamp(l.CreatedAt), l.RunID
		for _, folder := range []string{"new", "cur"} {
			raw, err := os.ReadFile(filepath.Join(s.Cfg.MaildirPath(), folder, filepath.Base(l.Path)))
			if err == nil {
				_, p.LetterText, _ = mail.ReadLetter(string(raw))
				break
			}
		}
	}
	return p, nil
}
