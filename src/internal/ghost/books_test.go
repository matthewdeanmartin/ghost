package ghost

import (
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/books"
)

func TestBookChoicesAllowSilenceAndOnlyListedLinks(t *testing.T) {
	shelf := []books.Book{{Title: "An invented novel", URL: "https://example.invalid/book"}}
	for _, s := range []string{"2 | A decent reason", "1 | See https://unlisted.invalid", "1 | A good reason\n1 | Another reason", "1 | x"} {
		if _, err := bookChoices(s, shelf); err == nil {
			t.Error(s)
		}
	}
	if picks, err := bookChoices("quiet", shelf); err != nil || len(picks) != 0 {
		t.Fatal(picks, err)
	}
	if picks, err := bookChoices("1 | Try the time travel premise", shelf); err != nil || len(picks) != 1 || picks[0].book.URL != shelf[0].URL {
		t.Fatal(picks, err)
	}
}
