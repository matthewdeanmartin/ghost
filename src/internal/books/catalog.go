// Package books curates a weekly shortlist from publishers' free reading catalogues.
package books

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	_ "modernc.org/sqlite"
)

type Book struct{ Title, Author, Detail, URL, Source string }

const gutenberg = "https://www.gutenberg.org/cache/epub/feeds/pg_catalog.csv.gz"
const standard = "https://standardebooks.org/feeds/atom/new-releases"

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }
func key(s string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s))
}
func Work(title string) string { main, _, _ := strings.Cut(title, ":"); return key(main) }

// Keep individual credits comparable across publisher catalogues and reviews.
func Author(name string) string {
	var people []string
	for _, part := range strings.Split(name, ";") {
		if person := key(part); person != "" {
			people = append(people, person)
		}
	}
	return strings.Join(people, ";")
}
func excerpt(s string, limit int) string {
	r := []rune(clean(s))
	if len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return string(r)
}
func hasGenre(tags, genre string) bool {
	for _, s := range strings.Split(tags, ";") {
		if strings.EqualFold(strings.TrimSpace(s), genre) {
			return true
		}
	}
	return false
}

var dates = regexp.MustCompile(`,?\s*\d{3,4}[-–?\d ]*$`)

func pgAuthor(s string) string {
	var names []string
	for _, n := range strings.Split(s, ";") {
		n, role, credited := strings.Cut(n, "[")
		if credited && !strings.EqualFold(strings.TrimSpace(role), "author]") {
			continue
		}
		n = dates.ReplaceAllString(n, "")
		n, _, _ = strings.Cut(n, "(")
		last, first, found := strings.Cut(n, ",")
		if found {
			n = strings.TrimSpace(first) + " " + last
		}
		if name := clean(n); name != "" {
			names = append(names, name)
		}
	}
	return strings.Join(names, "; ")
}
func readGutenberg(r io.Reader, genre string) ([]Book, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	in := csv.NewReader(io.LimitReader(gz, 96<<20))
	header, err := in.Read()
	if err != nil {
		return nil, err
	}
	columns := map[string]int{}
	for i, s := range header {
		columns[strings.TrimPrefix(s, "\ufeff")] = i
	}
	for _, s := range []string{"Text#", "Type", "Title", "Language", "Authors", "Subjects", "Bookshelves"} {
		if _, ok := columns[s]; !ok {
			return nil, fmt.Errorf("catalogue missing %s", s)
		}
	}
	var books []Book
	for {
		row, err := in.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		field := func(k string) string { return strings.TrimSpace(row[columns[k]]) }
		if field("Type") != "Text" || field("Language") != "en" || !(hasGenre(field("Subjects"), genre) || hasGenre(field("Bookshelves"), genre)) {
			continue
		}
		id, err := strconv.Atoi(field("Text#"))
		if err != nil || id <= 0 {
			continue
		}
		books = append(books, Book{clean(field("Title")), pgAuthor(field("Authors")), excerpt(field("Subjects"), 200), fmt.Sprintf("https://www.gutenberg.org/ebooks/%d", id), "Project Gutenberg"})
	}
	return books, nil
}
func readStandard(r io.Reader, genre string) ([]Book, error) {
	var feed struct {
		XMLName xml.Name `xml:"feed"`
		Entries []struct {
			ID      string   `xml:"id"`
			Title   string   `xml:"title"`
			Summary string   `xml:"summary"`
			Rights  string   `xml:"rights"`
			Authors []string `xml:"author>name"`
			Tags    []struct {
				Term string `xml:"term,attr"`
			} `xml:"category"`
			Link []struct {
				Type string `xml:"type,attr"`
				Rel  string `xml:"rel,attr"`
			} `xml:"link"`
		} `xml:"entry"`
	}
	if err := xml.NewDecoder(r).Decode(&feed); err != nil {
		return nil, err
	}
	var books []Book
	for _, e := range feed.Entries {
		eligible := false
		for _, t := range e.Tags {
			if hasGenre(t.Term, genre) {
				eligible = true
			}
		}
		epub := false
		for _, l := range e.Link {
			if l.Rel == "enclosure" && l.Type == "application/epub+zip" {
				epub = true
			}
		}
		u, err := url.Parse(e.ID)
		if !eligible || !epub || !strings.Contains(strings.ToLower(e.Rights), "public domain in the united states") || err != nil || u.Scheme != "https" || u.Host != "standardebooks.org" || u.User != nil || !strings.HasPrefix(u.Path, "/ebooks/") || u.RawQuery != "" || u.Fragment != "" {
			continue
		}
		books = append(books, Book{clean(e.Title), clean(strings.Join(e.Authors, "; ")), excerpt(e.Summary, 220), u.String(), "Standard Ebooks"})
	}
	return books, nil
}

// Each publisher is fetched independently. A single outage still leaves a usable shelf.
func Fetch(ctx context.Context, genre string) ([][]Book, []error) {
	client := http.Client{Timeout: 40 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 2 || req.URL.Scheme != "https" || req.URL.Host != via[0].URL.Host {
			return errors.New("unexpected catalogue redirect")
		}
		return nil
	}}
	sources := []struct {
		url  string
		read func(io.Reader, string) ([]Book, error)
	}{{standard, readStandard}, {gutenberg, readGutenberg}}
	var shelves [][]Book
	var problems []error
	for _, s := range sources {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
		if err != nil {
			return nil, []error{err}
		}
		req.Header.Set("User-Agent", "Ghost-Book-Curator/1.0 (+https://github.com/matthewdeanmartin/ghost)")
		resp, err := client.Do(req)
		if err == nil {
			if resp.StatusCode != 200 {
				err = fmt.Errorf("HTTP %d", resp.StatusCode)
			} else {
				var set []Book
				set, err = s.read(io.LimitReader(resp.Body, 12<<20), genre)
				if err == nil {
					shelves = append(shelves, set)
				}
			}
			resp.Body.Close()
		}
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", req.URL.Host, err))
		}
	}
	return shelves, problems
}
func openLibrary(dir string) (*sql.DB, error) {
	if !filepath.IsAbs(dir) {
		return nil, errors.New("books.library must be absolute")
	}
	path := filepath.ToSlash(filepath.Join(dir, "metadata.db"))
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}
	return sql.Open("sqlite", u.String())
}

// CountLibrary counts catalogue records, including editions sharing the same title.
func CountLibrary(ctx context.Context, dir string) (int, error) {
	db, err := openLibrary(dir)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	var count int
	err = db.QueryRowContext(ctx, "SELECT count(*) FROM books").Scan(&count)
	return count, err
}

func Owned(ctx context.Context, dir string) (map[string]bool, error) {
	db, err := openLibrary(dir)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, "SELECT title FROM books")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		seen[Work(t)] = true
	}
	return seen, rows.Err()
}

// Rotate within genre by week, alternate sources, and admit at most one work per author.
func Shortlist(shelves [][]Book, seen, authors map[string]bool, week string) []Book {
	for _, set := range shelves {
		rank := func(b Book) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(week+b.URL))) }
		sort.SliceStable(set, func(i, j int) bool { return rank(set[i]) < rank(set[j]) })
	}
	var out []Book
	for more := true; more && len(out) < 8; {
		more = false
		for i, set := range shelves {
			for len(set) > 0 {
				b := set[0]
				set = set[1:]
				shelves[i] = set
				more = true
				title, who := Work(b.Title), Author(b.Author)
				if title == "" || who == "" || len([]rune(b.Title)) > 180 || len([]rune(b.Author)) > 120 || seen[title] {
					continue
				}
				credits := strings.Split(who, ";")
				if slices.ContainsFunc(credits, func(person string) bool { return authors[person] }) {
					continue
				}
				seen[title] = true
				for _, person := range credits {
					authors[person] = true
				}
				out = append(out, b)
				break
			}
			if len(out) == 8 {
				break
			}
		}
	}
	return out
}
