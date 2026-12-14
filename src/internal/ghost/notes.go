package ghost

import (
	"context"
	"fmt"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/calendar"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

// NOTES TO SELF (S19). The reflection may leave one note for a later waking
// and put away the ones that have done their job. Go puts away what the
// ghost does not: a 2B model that never clears its notes would otherwise
// grow a list that crowds out its diary.
const (
	noteMaxShown = 5
	noteMaxAge   = 7 * 24 * time.Hour
)

// retireNotes puts away, with Go's reason, every note shown too often or
// left too long, and returns the notes still open.
func (g *Ghost) retireNotes(ctx context.Context, now time.Time) ([]store.NoteToSelf, error) {
	open, err := g.Store.NotesToSelf(ctx, false, 0)
	if err != nil {
		return nil, err
	}
	var keep []store.NoteToSelf
	for _, n := range open {
		why := ""
		if at, err := time.Parse(time.RFC3339, n.WrittenAt); err == nil && now.Sub(at) > noteMaxAge {
			why = "go: older than 7 days and never put away"
		} else if n.ReadCount >= noteMaxShown {
			why = fmt.Sprintf("go: shown %d times and never put away", n.ReadCount)
		}
		if why == "" {
			keep = append(keep, n)
			continue
		}
		if err := g.Store.PutAwayNote(ctx, n.ID, why); err != nil {
			return nil, err
		}
		g.logf("note to self #%d put away (%s)", n.ID, why)
	}
	if g.speaking().ID != voice.V4.ID {
		return keep, nil
	}
	recent, err := g.Store.Recall(ctx, "reflection", "")
	if err != nil {
		return nil, err
	}
	keep = append(keep, recent...)
	return keep[:min(len(keep), 3)], nil
}

func asPromptNotes(ns []store.NoteToSelf, now time.Time) []reflect.Note {
	var out []reflect.Note
	for _, n := range ns {
		when := calendar.Date(now, n.WrittenAt)
		out = append(out, reflect.Note{ID: n.ID, When: when, Body: n.Body})
	}
	return out
}

// keepNotes acts on an accepted reflection: the shown notes count as read,
// the ones it named are put away if they were shown, and its new note is
// kept. A bad number is logged and ignored: the diary must not be lost to a
// mistyped note id.
func (g *Ghost) keepNotes(ctx context.Context, runID string, by Byline, shown []store.NoteToSelf, answer reflect.Result) {
	ids := make([]int64, 0, len(shown))
	open := map[int64]bool{}
	for _, n := range shown {
		ids = append(ids, n.ID)
		open[n.ID] = true
	}
	if err := g.Store.MarkNotesRead(ctx, ids); err != nil {
		g.logf("notes: could not mark read: %v", err)
	}
	for _, d := range answer.Done {
		if !open[d.ID] {
			g.logf("notes: the ghost put away #%d, which was not one it was shown (ignored)", d.ID)
			continue
		}
		open[d.ID] = false
		if err := g.Store.PutAwayNote(ctx, d.ID, "ghost: "+d.Why); err != nil {
			g.logf("notes: put away #%d: %v", d.ID, err)
		}
	}
	if answer.ToSelf != "" {
		job := ""
		if g.speaking().ID == voice.V4.ID {
			job = "reflection"
		}
		if _, err := g.Store.AddNoteToSelf(ctx, store.NoteToSelf{RunID: runID, WakingID: by.WakingID,
			WrittenBy: by.Model, Body: answer.ToSelf, Job: job}); err != nil {
			g.logf("notes: could not keep the note to self: %v", err)
		}
	}
}
