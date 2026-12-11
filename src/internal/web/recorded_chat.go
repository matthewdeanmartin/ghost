package web

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/chat"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

type RecordedPage struct {
	Wakings []store.RecordedChat `json:"wakings"`
	Next    int64                `json:"next"`
}

func (s *Server) recordedChats(r *http.Request) (any, error) {
	before := int64(math.MaxInt64)
	if raw := r.URL.Query().Get("before"); raw != "" {
		val, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || val < 1 {
			return nil, errors.New("invalid waking cursor")
		}
		before = val
	}
	const size = 20
	rows, err := s.Store.RecordedChats(r.Context(), before, size+1)
	if err != nil {
		return nil, err
	}
	p := RecordedPage{Wakings: rows}
	if len(rows) > size {
		p.Wakings = rows[:size]
		p.Next = rows[size-1].ID
	}
	return p, nil
}

// The dot reserves a namespace separate from every manually created chat ID.
func sourceID(thread string) (int64, error) {
	raw, ok := strings.CutPrefix(thread, "waking.")
	if !ok {
		if !chatID.MatchString(thread) {
			return 0, errors.New("invalid conversation")
		}
		return 0, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != raw {
		return 0, errors.New("invalid waking ID")
	}
	return id, nil
}

func (s *Server) recordedContext(ctx context.Context, id int64) (chat.Source, error) {
	var source chat.Source
	if id == 0 {
		return source, nil
	}
	w, attempts, err := s.Store.Waking(ctx, id)
	if err != nil {
		return source, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Earlier automated conversation · waking %d · %s\n", id, w.Sensor)
	system, user, ok := strings.Cut(w.Prompt, store.PromptSeparator)
	if ok {
		fmt.Fprintf(&b, "Original system instructions:\n%s\nOriginal task:\n%s\n", system, user)
	} else {
		fmt.Fprintf(&b, "Original prompt:\n%s\n", w.Prompt)
	}
	for i, a := range attempts {
		verdict := a.Reason
		if a.Accepted {
			verdict = "accepted"
		}
		if i == len(attempts)-1 && a.Raw != "" {
			fmt.Fprintf(&b, "The following reply was model attempt %d (%s).\n", a.Attempt, verdict)
			source.Answer = a.Raw
		} else {
			fmt.Fprintf(&b, "Model attempt %d (%s):\n%s\n", a.Attempt, verdict, a.Raw)
		}
	}
	if len(attempts) == 0 {
		b.WriteString("No model reply was recorded.\n")
	}
	source.Prompt = b.String()
	return source, nil
}
