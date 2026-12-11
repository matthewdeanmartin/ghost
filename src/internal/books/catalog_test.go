package books

import (
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

func TestGenreAndFreeReadingLinks(t *testing.T) {
	csv := "Text#,Type,Issued,Title,Language,Authors,Subjects,LoCC,Bookshelves\n1,Text,,Time Machine,en,\"Wells, H. G., 1866-1946\",Science fiction,,\n2,Text,,French,fr,A,Science fiction,,\n3,Text,,Criticism,en,A,Science fiction -- Criticism,,\n"
	var raw bytes.Buffer
	gz := gzip.NewWriter(&raw)
	gz.Write([]byte(csv))
	gz.Close()
	pg, err := readGutenberg(&raw, "Science fiction")
	if err != nil || len(pg) != 1 || pg[0].URL != "https://www.gutenberg.org/ebooks/1" || pg[0].Author != "H. G. Wells" {
		t.Fatal(pg, err)
	}
	entry := `<entry><id>https://standardebooks.org/ebooks/test/title</id><title>A time trip</title><author><name>A. Reader</name></author><rights>Public domain in the United States.</rights><category term="Science Fiction"/><summary>A machine.</summary><link rel="enclosure" type="application/epub+zip"/></entry>`
	feed := "<feed>" + entry + strings.Replace(entry, "standardebooks.org", "example.invalid", 1) + strings.Replace(entry, "Science Fiction", "Mystery", 1) + strings.Replace(entry, "Public domain", "Unavailable", 1) + "</feed>"
	se, err := readStandard(strings.NewReader(feed), "science fiction")
	if err != nil || len(se) != 1 || se[0].Detail != "A machine." {
		t.Fatal(se, err)
	}
}
func TestShortlistSkipsOwnedAndRepeatedAuthorsAcrossSources(t *testing.T) {
	shelves := [][]Book{{{Title: "My book", Author: "X"}, {Title: "Space: A Novel", Author: "A"}, {Title: "Other", Author: "Recent"}}, {{Title: "Space", Author: "A"}, {Title: "A second book", Author: "A"}, {Title: "Away", Author: "Y"}}}
	result := Shortlist(shelves, map[string]bool{Work("My book"): true}, map[string]bool{Author("Recent"): true}, "one")
	if len(result) != 2 || result[0].Author == result[1].Author {
		t.Fatal(result)
	}
}

func TestAuthorCooldownAcrossCredits(t *testing.T) {
	name := pgAuthor("Reader, Ann, 1900-1980; Painter, Tom, 1900-1990 [Illustrator]; Writer, Chris [Author]")
	if name != "Ann Reader; Chris Writer" {
		t.Fatal(name)
	}
	set := [][]Book{{{Title: "Another collaboration", Author: name}}}
	if picks := Shortlist(set, map[string]bool{}, map[string]bool{Author("Chris Writer"): true}, "one"); len(picks) != 0 {
		t.Fatal(picks)
	}
}
