package ghost

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/books"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/md"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestBookCardToDeliveredLetter(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	cfg := config.Default()
	cfg.Recipient = "reader@example.invalid"
	cfg.Books.Genre = "Science fiction"
	g := &Ghost{Store: st, Cfg: cfg, Mail: mail.New(filepath.Join(dir, "mail")), currentRun: "test-books"}
	if err := st.StartRun(ctx, g.currentRun, "manual"); err != nil {
		t.Fatal(err)
	}
	var shelf []books.Book
	var prompt strings.Builder
	for i := 1; i <= 8; i++ {
		title := fmt.Sprintf("Story %d", i)
		if i == 2 || i == 7 {
			title = "Lost Moons"
		}
		b := books.Book{Title: title, Author: fmt.Sprintf("Writer %d", i), URL: fmt.Sprintf("https://www.gutenberg.org/ebooks/%d", i), Source: "Project Gutenberg", Detail: "A fictional catalogue description."}
		shelf = append(shelf, b)
		prompt.WriteString(books.Card(i, b))
	}
	card := "Lost Moons — Writer 7"
	if !strings.Contains(string(md.Render(prompt.String())), "Book 7 · "+card) {
		t.Fatal("card label missing in rendered prompt")
	}
	id, err := st.BeginWaking(ctx, store.Waking{RunID: g.currentRun, Sensor: "bookshelf", Prompt: prompt.String(), Started: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	picks, err := bookChoices("7 | The lunar setting sounds interesting.", shelf)
	if err != nil {
		t.Fatal(err)
	}
	_, sent, err := g.finishBookReview(ctx, Byline{WakingID: id}, picks, 8)
	if err != nil || !sent {
		t.Fatal(sent, err)
	}
	e, err := st.BookshelfEvidence(ctx, id)
	if err != nil || len(e.Picks) != 1 || e.Picks[0] != card || e.LetterID == 0 {
		t.Fatal(e, err)
	}
	ls, err := st.BookLetter(ctx, e.LetterID)
	if err != nil || len(ls) != 1 {
		t.Fatal(ls, err)
	}
	raw, err := os.ReadFile(ls[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	_, body, err := mail.ReadLetter(string(raw))
	if err != nil || !strings.Contains(body, card) || !strings.Contains(body, shelf[6].URL) || strings.Contains(body, "Writer 2") {
		t.Fatal(body, err)
	}
	t.Run("delivery failure preserves the selection and cause", func(t *testing.T) {
		g.currentRun = "failed-delivery"
		if err := st.StartRun(ctx, g.currentRun, "manual"); err != nil {
			t.Fatal(err)
		}
		id, err := st.BeginWaking(ctx, store.Waking{RunID: g.currentRun, Sensor: "bookshelf", Started: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		g.Mail = mail.New(ls[0].Path) // A regular file cannot hold a Maildir.
		_, sent, postErr := g.finishBookReview(ctx, Byline{WakingID: id}, picks, len(shelf))
		if sent || postErr == nil {
			t.Fatal(sent, postErr)
		}
		e, err := st.BookshelfEvidence(ctx, id)
		if err != nil || e.Problem != postErr.Error() || len(e.Picks) != 1 || e.Picks[0] != card || e.LetterID != 0 {
			t.Fatal(e, err)
		}
	})
}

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
