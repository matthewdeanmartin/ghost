package store

import (
	"context"
	"testing"
)

func TestBookHistoryRequiresDeliveryOrQuietDecision(t *testing.T) {
	for _, prefix := range []string{"", "[prod] ", "[canary] ", "[unit test] "} {
		t.Run(prefix+"letter", func(t *testing.T) { checkBookDelivery(t, prefix+BooksSubject) })
	}
}
func checkBookDelivery(t *testing.T, subject string) {
	ctx := context.Background()
	s := open(t)
	for _, run := range []string{"first", "quiet"} {
		if err := s.StartRun(ctx, run, "manual"); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.RecordBookReview(ctx, "first", map[string]string{"book": "author"}); err != nil {
		t.Fatal(err)
	}
	when, works, authors, err := s.BookHistory(ctx)
	if err != nil || !when.IsZero() || len(works)+len(authors) != 0 {
		t.Fatalf("undelivered suggestions became history: %v %v %v %v", when, works, authors, err)
	}
	if _, err := s.InsertLetter(ctx, Letter{RunID: "first", Subject: subject, MessageID: "books-1", Path: "test"}); err != nil {
		t.Fatal(err)
	}
	when, works, authors, err = s.BookHistory(ctx)
	if err != nil || when.IsZero() || !works["book"] || !authors["author"] {
		t.Fatalf("delivered suggestion missing: %v %v %v %v", when, works, authors, err)
	}
	if err := s.RecordBookReview(ctx, "quiet", nil); err != nil {
		t.Fatal(err)
	}
	latest, works, authors, err := s.BookHistory(ctx)
	if err != nil || latest.Before(when) || len(works) != 1 || len(authors) != 1 {
		t.Fatalf("quiet review changed suggestion history: %v %v %v %v", latest, works, authors, err)
	}
}
