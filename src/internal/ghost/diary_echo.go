package ghost

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/matthewdeanmartin/ghost/internal/diary"
)

// Keep the comparison separate from the prompt budget. A retry can leave
// yesterday's words out of context and still recognize a copy.
type diaryHistory [][]string

func diaryWords(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsPunct(r)
	})
}

func recentProse(entries []diary.Entry) diaryHistory {
	var history diaryHistory
	for _, e := range entries {
		var body string
		switch {
		case strings.HasPrefix(e.Body, "Ghost ("):
			_, body, _ = strings.Cut(e.Body, "): ")
		case strings.HasPrefix(e.Body, "Ghost:"):
			body = strings.TrimSpace(e.Body[len("Ghost:"):])
		}
		if strings.HasPrefix(body, "Backfill for ") {
			_, body, _ = strings.Cut(body, ". ")
		}
		if body != "" {
			history = append(history, diaryWords(body))
			if len(history) == 32 {
				break
			}
		}
	}
	return history
}

// Changed numbers scattered through a paragraph defeat a contiguous echo
// check. Count adjacent word pairs once per occurrence, against the longer
// paragraph so a shared opening followed by a new thought can stand.
func (h diaryHistory) check(body string) error {
	words := diaryWords(body)
	for _, old := range h {
		if slices.Equal(words, old) || similarDiary(words, old) {
			return fmt.Errorf("diary echoes a recent entry")
		}
	}
	return nil
}

func similarDiary(a, b []string) bool {
	if min(len(a), len(b)) < 15 {
		return false
	}
	counts := make(map[[2]string]int)
	for i := 1; i < len(a); i++ {
		counts[[2]string{a[i-1], a[i]}]++
	}
	shared := 0
	for i := 1; i < len(b); i++ {
		pair := [2]string{b[i-1], b[i]}
		if counts[pair] > 0 {
			counts[pair]--
			shared++
		}
	}
	return shared*5 >= 4*(max(len(a), len(b))-1)
}
