package store

import (
	"context"
	"strings"
	"testing"
)

func TestNotesToSelfAreReadThenPutAway(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	if _, err := s.AddNoteToSelf(ctx, NoteToSelf{Body: "  "}); err == nil {
		t.Error("an empty note was kept")
	}
	if _, err := s.AddNoteToSelf(ctx, NoteToSelf{Body: strings.Repeat("x", MaxNoteToSelf+1)}); err == nil {
		t.Error("a page was kept as a note")
	}
	a, err := s.AddNoteToSelf(ctx, NoteToSelf{Body: "check C: tomorrow", WrittenBy: "fake-weights"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := s.AddNoteToSelf(ctx, NoteToSelf{Body: "second"})
	if err := s.MarkNotesRead(ctx, []int64{a, a}); err != nil {
		t.Fatal(err)
	}
	if err := s.PutAwayNote(ctx, b, ""); err == nil {
		t.Error("put away with no reason")
	}
	if err := s.PutAwayNote(ctx, b, "done"); err != nil {
		t.Fatal(err)
	}
	if err := s.PutAwayNote(ctx, b, "again"); err == nil {
		t.Error("put away twice")
	}
	open, _ := s.NotesToSelf(ctx, false, 0)
	if len(open) != 1 || open[0].ID != a || open[0].ReadCount != 2 || open[0].WrittenBy != "fake-weights" {
		t.Errorf("open notes: %+v", open)
	}
	all, _ := s.NotesToSelf(ctx, true, 0)
	if len(all) != 2 || all[1].DeletedWhy != "done" || all[1].WrittenBy != "go" {
		t.Errorf("all notes: %+v", all)
	}
}
