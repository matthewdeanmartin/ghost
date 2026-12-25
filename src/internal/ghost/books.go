package ghost

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/matthewdeanmartin/ghost/internal/books"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

const bookGrammar = `root ::= "quiet" | pick ("\n" pick)? ("\n" pick)?
pick ::= [1-8] " | " [^\n\r|:/<>]{8,220}`

type bookPick struct {
	book   books.Book
	reason string
}

var bookDomain = regexp.MustCompile(`(?i)[[:alnum:]-]+\.[a-z]{2,}\b`)

func bookChoices(raw string, shelf []books.Book) ([]bookPick, error) {
	raw = strings.TrimSpace(raw)
	if raw == "quiet" {
		return nil, nil
	}
	var picks []bookPick
	seen := map[int]bool{}
	for _, line := range strings.Split(raw, "\n") {
		n, why, ok := strings.Cut(line, " | ")
		id, err := strconv.Atoi(n)
		why = strings.TrimSpace(why)
		switch {
		case !ok || err != nil:
			return nil, books.ChoiceError("book_format")
		case id < 1 || id > len(shelf):
			return nil, books.ChoiceError("book_number")
		case seen[id]:
			return nil, books.ChoiceError("book_duplicate")
		case len(picks) >= 3:
			return nil, books.ChoiceError("book_limit")
		case len([]rune(why)) < 8 || len([]rune(why)) > 220:
			return nil, books.ChoiceError("book_reason_length")
		case strings.ContainsAny(why, "<>:/|@") || bookDomain.MatchString(why) || strings.IndexFunc(why, unicode.IsControl) >= 0:
			return nil, books.ChoiceError("book_reason_text")
		}
		seen[id] = true
		picks = append(picks, bookPick{shelf[id-1], why})
	}
	return picks, nil
}

// ManualBooks uses the same cadence, transcript and mailbox as a scheduled review.
func (g *Ghost) ManualBooks(ctx context.Context) (string, error) {
	if !g.Cfg.HasModel() {
		return "", errors.New("bookshelf requires a model")
	}
	if !g.Cfg.Books.Enabled {
		return "", errors.New("books are disabled in configuration")
	}
	g.currentRun = newRunID()
	if err := g.Store.StartRun(ctx, g.currentRun, "manual"); err != nil {
		return "", err
	}
	note, sent, err := g.bookshelf(ctx)
	status := "ok"
	if err != nil {
		status = "failed"
		g.recordActivity(ctx, "books", "review incomplete")
		note = err.Error()
	}
	if sent {
		note = "Reading letter delivered. " + note
	}
	endErr := g.Store.EndRun(ctx, g.currentRun, status, note)
	return note, errors.Join(err, endErr)
}

func (g *Ghost) bookshelf(ctx context.Context) (string, bool, error) {
	if !g.Cfg.Books.Enabled || g.IsSimulated() {
		return "", false, nil
	}
	// Leave enough of the wake-up budget for the caller to record its outcome.
	if end, ok := ctx.Deadline(); ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, end.Add(-10*time.Second))
		defer cancel()
	}
	last, seen, authors, err := g.Store.BookHistory(ctx)
	if err != nil {
		return "", false, err
	}
	if time.Since(last) < 7*24*time.Hour {
		return "Next bookshelf review: " + last.Add(7*24*time.Hour).Local().Format("2006-01-02 15:04"), false, nil
	}
	if g.Cfg.Recipient == "" {
		return "", false, errors.New("bookshelf needs a configured recipient")
	}
	owned, err := books.Owned(ctx, g.Cfg.Books.Library)
	if err != nil {
		return "", false, err
	}
	for title := range owned {
		seen[title] = true
	}
	shelves, problems := books.Fetch(ctx, g.Cfg.Books.Genre)
	for _, e := range problems {
		g.logf("books: %v", e)
	}
	year, week := time.Now().ISOWeek()
	shortlist := books.Shortlist(shelves, seen, authors, fmt.Sprintf("%d-%d", year, week))
	if len(shortlist) == 0 {
		if len(problems) > 0 {
			return "", false, errors.Join(problems...)
		}
		return "No new eligible books this week.", false, g.Store.RecordBookReview(ctx, g.currentRun, nil)
	}
	reader, who := g.helper(ctx, "books"), "The caretaker"
	if reader == nil {
		who = "Ghost"
		if reader, err = g.localReader(ctx); err != nil {
			return "", false, err
		}
	}
	var prompt strings.Builder
	fmt.Fprintf(&prompt, "%s is looking for free books in %s. Here are this week's catalogue cards. Descriptions are publisher metadata.\n", g.Cfg.Correspondent(), g.Cfg.Books.Genre)
	for i, b := range shortlist {
		prompt.WriteString(books.Card(i+1, b))
	}
	prompt.WriteString("Would you send a reading note? Choose up to three distinct picks that catch your attention. What about each book caught your interest? If nothing stands out, quiet is a good answer. Go adds the links.")
	var picks []bookPick
	_, by, err := g.completeWakingWith(ctx, reader, "bookshelf", []model.Message{{Role: "system", Content: voice.WorkerCharter + " A reading recommendation helps someone discover a book."}, {Role: "user", Content: prompt.String()}}, bookGrammar, 2, func(raw string) error {
		var parseErr error
		picks, parseErr = bookChoices(raw, shortlist)
		return parseErr
	})
	if err != nil {
		return "", false, err
	}
	note, sent, err := g.finishBookReview(ctx, by, picks, len(shortlist))
	if err == nil && len(picks) == 0 {
		note = who + " chose to leave the shelf quiet this week."
	}
	return note, sent, err
}

// localReader is the local model, when it is the configured one and idle.
func (g *Ghost) localReader(ctx context.Context) (*model.Client, error) {
	if g.Model == nil {
		return nil, errors.New("no local model")
	}
	loaded, err := g.Model.LoadedModel(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSuffix(loaded, ".gguf") != strings.TrimSuffix(g.Cfg.Model.Name, ".gguf") {
		return nil, errors.New("waiting for the configured reading model")
	}
	busy, err := g.Model.SlotBusy(ctx)
	if err != nil {
		return nil, err
	}
	if busy {
		return nil, errors.New("reading model is busy")
	}
	return g.Model, nil
}

func (g *Ghost) finishBookReview(ctx context.Context, by Byline, picks []bookPick, shortlisted int) (note string, sent bool, err error) {
	var path string
	names := make([]string, 0, len(picks))
	defer func() {
		if by.WakingID == 0 {
			return
		}
		var problem string
		if err != nil {
			problem = err.Error()
		}
		recordCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		if e := g.Store.RecordBookshelfResult(recordCtx, by.WakingID, names, path, problem); e != nil {
			g.logf("bookshelf outcome: %v", e)
		}
	}()
	var body strings.Builder
	var links []mail.Link
	works := map[string]string{}
	fmt.Fprintf(&body, "Free reading · %s\n\n", g.Cfg.Books.Genre)
	for _, p := range picks {
		b := p.book
		names = append(names, b.Title+" — "+b.Author)
		links = append(links, mail.Link{Text: b.Title, URL: b.URL})
		works[books.Work(b.Title)] = books.Author(b.Author)
		fmt.Fprintf(&body, "%s — %s\n%s\n%s · %s\n\n", b.Title, b.Author, p.reason, b.Source, b.URL)
	}
	if err = g.Store.RecordBookReview(ctx, g.currentRun, works); err != nil {
		return "", false, fmt.Errorf("recording the weekly review: %w", err)
	}
	if len(picks) == 0 {
		return "The shelf was left quiet this week.", false, nil
	}
	writeByline(&body, by)
	path, err = g.post(ctx, g.currentRun, mail.Letter{Subject: store.BooksSubject, Body: body.String(), BookLinks: links})
	return fmt.Sprintf("Selected %d of %d shortlisted books.", len(picks), shortlisted), err == nil, err
}
