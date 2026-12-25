package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestCaretakerMemory(t *testing.T) {
	ctx := context.Background()
	open := func(name string) *Store {
		s, err := Open(filepath.Join(t.TempDir(), name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	s := open("a.db")
	for _, m := range []CaretakerMemory{{About: "weather", Body: "x"}, {About: "self", Body: " "}, {About: "self", Body: strings.Repeat("x", MaxCaretakerMemoryText+1)}} {
		if s.Remember(ctx, m) == nil {
			t.Error("kept", m.About)
		}
	}
	for _, body := range []string{"Dislikes long letters.", "dislikes long letters. ", "Second."} {
		if err := s.Remember(ctx, CaretakerMemory{About: "person", Body: body, By: "you"}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.CaretakerMemories(ctx, false)
	if err != nil || len(got) != 2 {
		t.Fatal(got, err)
	}
	if err := s.PutAway(ctx, got[1].ID, "luna"); err != nil {
		t.Fatal(err)
	}
	if s.PutAway(ctx, got[1].ID, "luna") == nil {
		t.Error("put away twice")
	}
	if all, _ := s.CaretakerMemories(ctx, true); len(all) != 2 || all[1].PutAwayBy != "luna" {
		t.Error("a memory put away should still be there to see", all)
	}

	// A backup carries what is in use, and only that.
	raw, err := ExportContinuity(s.Path())
	if err != nil {
		t.Fatal(err)
	}
	restored := open("b.db")
	if err := restored.ImportContinuity(raw); err != nil {
		t.Fatal(err)
	}
	if m, err := restored.CaretakerMemories(ctx, true); err != nil || len(m) != 1 || m[0] != got[0] {
		t.Fatal(m, err)
	}

	for i := 1; i < MaxCaretakerMemories; i++ {
		if err := s.Remember(ctx, CaretakerMemory{About: "house", Body: fmt.Sprint("fact ", i), By: "you"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Remember(ctx, CaretakerMemory{About: "house", Body: "one more"}); !errors.Is(err, ErrMemoryFull) {
		t.Fatal(err)
	}
}
