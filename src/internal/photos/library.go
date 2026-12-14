// Package photos imports local media and curates loose pictures inside their source folder.
package photos

import (
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Library struct {
	Root, Immich string
	DB           *sql.DB
	HTTP         *http.Client
	Key          string
}

// Open keeps caption and move history in the selected realm, outside Pictures.
func Open(root, state, immich, key string) (*Library, error) {
	if !filepath.IsAbs(root) {
		return nil, errors.New("Pictures requires an absolute directory")
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return nil, errors.New("Pictures is unavailable")
	}
	if err = os.MkdirAll(state, 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(state, "photos.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA busy_timeout=10000;
 CREATE TABLE IF NOT EXISTS photo(hash TEXT PRIMARY KEY,caption TEXT NOT NULL DEFAULT '',category TEXT NOT NULL DEFAULT '',tags TEXT NOT NULL DEFAULT '[]');
 CREATE TABLE IF NOT EXISTS published_tags(asset TEXT PRIMARY KEY, labels TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS album_review(
 id INTEGER PRIMARY KEY, root TEXT NOT NULL, name TEXT NOT NULL, hash TEXT NOT NULL, model TEXT NOT NULL,
 recipe TEXT NOT NULL, caption TEXT NOT NULL, album TEXT NOT NULL, suggestion TEXT NOT NULL,
 UNIQUE(root,name,hash,model,recipe));
 CREATE TABLE IF NOT EXISTS move(id INTEGER PRIMARY KEY, root TEXT NOT NULL, name TEXT NOT NULL, hash TEXT NOT NULL, category TEXT NOT NULL, batch TEXT NOT NULL, status TEXT NOT NULL, UNIQUE(root,name,hash));`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Library{Root: root, DB: db, Immich: immich, Key: key, HTTP: &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

type file struct {
	Path, Name, Hash string
	Time             time.Time
	Size             int64
}

// Verify the bytes again after a model call or a remote checksum check.
// On Windows the handle excludes writers through the upload or rename.
func (l *Library) holdMatching(path, hash string) (*os.File, error) {
	f, err := l.openFile(path)
	if err != nil {
		return nil, err
	}
	h := sha1.New()
	_, err = io.Copy(h, f)
	if err == nil && hex.EncodeToString(h.Sum(nil)) != hash {
		err = errors.New("picture changed; retry on the next scan")
	}
	if err == nil {
		_, err = f.Seek(0, io.SeekStart)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// Open only plain files still under the same resolved directory. Links are never import roots.
func (l *Library) openFile(path string) (*os.File, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if resolved != path {
		return nil, errors.New("linked media skipped")
	}
	rel, err := filepath.Rel(l.Root, resolved)
	if err != nil || !filepath.IsLocal(rel) {
		return nil, errors.New("media outside Pictures")
	}
	f, err := openMedia(resolved)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		f.Close()
		return nil, errors.New("not a regular media file")
	}
	return f, nil
}

func (l *Library) inspect(path string) (file, error) {
	f, err := l.openFile(path)
	if err != nil {
		return file{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return file{}, err
	}
	h := sha1.New() // Immich's content identifier.
	n, err := io.Copy(h, f)
	if err != nil {
		return file{}, err
	}
	after, err := f.Stat()
	if err != nil {
		return file{}, err
	}
	if n != st.Size() || after.Size() != n || !after.ModTime().Equal(st.ModTime()) {
		return file{}, errors.New("file changed during read")
	}
	return file{path, st.Name(), hex.EncodeToString(h.Sum(nil)), st.ModTime(), n}, nil
}

func (l *Library) walk(ctx context.Context, recursive bool, extensions map[string]bool, visit func(file) error) error {
	var errs []error
	err := filepath.WalkDir(l.Root, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			errs = append(errs, err)
			return nil
		}
		if path == l.Root {
			return nil
		}
		if d.IsDir() {
			if !recursive {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !extensions[strings.ToLower(filepath.Ext(path))] {
			return nil
		}
		p, err := l.inspect(path)
		if err == nil {
			err = visit(p)
		}
		if errors.Is(err, fs.SkipAll) {
			return fs.SkipAll
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", d.Name(), err))
		}
		return nil
	})
	return errors.Join(append(errs, err)...)
}
