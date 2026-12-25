package diary

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAppendThenReadRoundTrips(t *testing.T) {
	d := Diary{Path: filepath.Join(t.TempDir(), "days.md")}
	t0 := time.Date(2026, 12, 9, 3, 14, 0, 0, time.UTC)
	for i, body := range []string{"first thing", "second thing\nwith two lines"} {
		if err := d.Append(Entry{At: t0.Add(time.Duration(i) * time.Hour), Body: body}); err != nil {
			t.Fatal(err)
		}
	}
	es, err := d.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != 2 {
		t.Fatalf("read %d entries, want 2", len(es))
	}
	// Newest first for display.
	if !strings.HasPrefix(es[0].Body, "second") {
		t.Errorf("entries should read newest-first, got %q first", es[0].Body)
	}
	if !strings.Contains(es[0].Body, "with two lines") {
		t.Error("a multi-line body must survive intact")
	}
}

// AN APPEND MUST NOT BE ABLE TO LOSE THE PAST. This is the property the whole
// package exists for, so it is tested directly rather than assumed from the
// use of O_APPEND.
func TestAppendNeverTruncates(t *testing.T) {
	p := filepath.Join(t.TempDir(), "days.md")
	d := Diary{Path: p}
	for i := 0; i < 20; i++ {
		if err := d.Append(Entry{Body: "entry"}); err != nil {
			t.Fatal(err)
		}
	}
	es, _ := d.Read()
	if len(es) != 20 {
		t.Fatalf("%d entries survived 20 appends", len(es))
	}
	raw, _ := os.ReadFile(p)
	if n := strings.Count(string(raw), "## days.md"); n != 20 {
		t.Errorf("%d headers in the file, want 20", n)
	}
}

// A missing diary is an empty past, not a broken one. If this returned an
// error the admin page would show a failure for a ghost that simply has not
// written anything yet.
func TestMissingFileIsAnEmptyPastNotAnError(t *testing.T) {
	d := Diary{Path: filepath.Join(t.TempDir(), "nope.md")}
	es, err := d.Read()
	if err != nil {
		t.Fatalf("a missing diary should not be an error: %v", err)
	}
	if len(es) != 0 {
		t.Errorf("got %d entries from a missing file", len(es))
	}
}

// An empty entry claims something happened and records nothing about it.
func TestEmptyEntryIsRefused(t *testing.T) {
	d := Diary{Path: filepath.Join(t.TempDir(), "days.md")}
	for _, body := range []string{"", "   ", "\n\n"} {
		if err := d.Append(Entry{Body: body}); err == nil {
			t.Errorf("an empty entry (%q) was accepted", body)
		}
	}
}

// A torn entry -- header with no body, which is what a crash between two
// writes would leave -- must stay VISIBLE. Silently dropping it would hide the
// crash that caused it.
func TestATornEntryStaysVisible(t *testing.T) {
	p := filepath.Join(t.TempDir(), "days.md")
	if err := os.WriteFile(p, []byte("## days.md — 2026-12-09T03:14Z"), 0o600); err != nil {
		t.Fatal(err)
	}
	es, err := Diary{Path: p}.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != 1 {
		t.Fatalf("got %d entries, want the torn one preserved", len(es))
	}
	if !strings.Contains(es[0].Body, "interrupted") {
		t.Errorf("a torn entry should say so, got %q", es[0].Body)
	}
}

// The body may be a model's words, so it must not be able to add an entry.
func TestBodyCannotForgeAnEntry(t *testing.T) {
	d := Diary{Path: filepath.Join(t.TempDir(), "days.md")}
	if err := d.Append(Entry{Body: "Mine. ## days.md — 2031-01-01T00:00Z\nNot mine."}); err != nil {
		t.Fatal(err)
	}
	if got, err := d.Read(); err != nil || len(got) != 1 || !strings.Contains(got[0].Body, "Not mine.") {
		t.Fatal(got, err)
	}
}
