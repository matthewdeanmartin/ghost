package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

// The wakings pages answer "what has this thing actually been saying?"
//
// THE DISTINCTION FROM /runs, which is the operator's and is the reason these
// pages exist at all:
//
//	"It looks like runs is the times the workflow is triggered, but not all of
//	 those are times when the bot was awake"
//
// /runs lists scheduler wake-ups. Since the calm-day gate, most of those
// contain no conversation whatsoever: nineteen sensors read, zero model calls,
// no letter. /wakings lists only the moments there was something to say, which
// makes the gap between the two lists a feature -- scroll both and you can SEE
// how often the ghost stayed quiet.

type wakingRow struct {
	store.Waking
	Chain    string
	Retries  int
	Duration string
}

func (s *Server) handleWakings(r *http.Request) (string, any, error) {
	ws, err := s.Store.Wakings(r.Context(), 200)
	if err != nil {
		return "", nil, err
	}
	rows := make([]wakingRow, 0, len(ws))
	for _, w := range ws {
		row := wakingRow{Waking: w}
		if !w.Ended.IsZero() {
			row.Duration = w.Ended.Sub(w.Started).Round(100 * time.Millisecond).String()
		}
		// Retries, not attempts: one attempt is the normal case and showing
		// "1" in a column called retries for every healthy row trains the eye
		// to ignore the column.
		if w.Attempts > 1 {
			row.Retries = w.Attempts - 1
		}
		_, us, uerr := s.Store.Waking(r.Context(), w.ID)
		if uerr == nil {
			parts := make([]string, 0, len(us))
			for _, u := range us {
				if u.Accepted {
					parts = append(parts, "accepted")
					continue
				}
				parts = append(parts, u.Reason)
			}
			row.Chain = strings.Join(parts, " -> ")
		}
		rows = append(rows, row)
	}

	stats, _ := s.Store.RetryStats(r.Context(), time.Now().AddDate(0, 0, -7))
	return "wakings", map[string]any{
		"Wakings": rows,
		"Stats":   stats,
		// Shown beside the count so the two numbers are read together: the
		// gap IS the calm-day gate working.
		"RunCount": s.runCount(r),
	}, nil
}

func (s *Server) runCount(r *http.Request) int {
	rs, err := s.Store.Runs(r.Context(), 500, "")
	if err != nil {
		return 0
	}
	return len(rs)
}

type utteranceRow struct {
	store.Utterance
	Label string
}

func (s *Server) handleWaking(r *http.Request) (string, any, error) {
	idStr := strings.TrimPrefix(r.URL.Path, "/classic/waking/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return "", nil, fmt.Errorf("not a waking id: %q", idStr)
	}
	w, us, err := s.Store.Waking(r.Context(), id)
	if err != nil {
		return "", nil, err
	}
	rows := make([]utteranceRow, 0, len(us))
	for _, u := range us {
		row := utteranceRow{Utterance: u}
		switch {
		case u.Accepted:
			row.Label = "accepted"
		case u.Reason == "void":
			// Void is a MISSING MEASUREMENT, not a wrong answer, and the page
			// has to say so -- otherwise it gets read as the model having said
			// something bad, when in fact it said nothing at all.
			row.Label = "void (no content returned; this is a missing measurement, not a wrong answer)"
		default:
			row.Label = "refused: " + u.Reason
		}
		rows = append(rows, row)
	}
	sev, _, err := s.Store.FindingForWaking(r.Context(), w.ID)
	if err != nil {
		return "", nil, err
	}
	return "waking", map[string]any{
		"W":          w,
		"Map":        wakingMap(w, us, sev),
		"Utterances": rows,
		// The prompt is shown in full, deliberately. A truncated prompt cannot
		// answer "what did the bot know?", which is the only question this
		// page exists to answer.
		"PromptKB": fmt.Sprintf("%.1f", float64(len(w.Prompt))/1024),
	}, nil
}

// handleRun is one run: its map, then its wakings.
func (s *Server) handleRun(r *http.Request) (string, any, error) {
	id := strings.TrimPrefix(r.URL.Path, "/classic/run/")
	m, ok, err := s.Store.RunMapFor(r.Context(), id)
	if err != nil {
		return "", nil, err
	}
	if !ok {
		return "", nil, fmt.Errorf("no run %q among the 500 most recent", id)
	}
	return "run", map[string]any{"Nav": "runs", "M": m, "Map": runMap(m)}, nil
}
