package web

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/books"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/workmemory"
)

func rejection(reason string) string {
	if description := books.ChoiceError(reason).Error(); description != "" {
		return description
	}
	switch reason {
	case "void":
		return "The model returned no usable text."
	case "transport":
		return "The model server request failed."
	case "", "other":
		return "The archive has no more specific reason."
	default:
		return "Recorded reason: " + reason + "."
	}
}

func noAcceptedReply(w store.Waking, us []store.Utterance) []string {
	if len(us) == 0 {
		if w.Ended.IsZero() {
			return []string{"Awaiting a recorded reply."}
		}
		return []string{"The waking ended without a recorded reply."}
	}
	last := us[len(us)-1]
	return []string{fmt.Sprintf("No reply accepted. Attempt %d: %s", last.Attempt, rejection(last.Reason))}
}

func (s *Server) bookshelfOutcome(ctx context.Context, w store.Waking, us []store.Utterance) ([]string, int64, error) {
	for _, u := range us {
		if !u.Accepted {
			continue
		}
		e, err := s.Store.BookshelfEvidence(ctx, w.ID)
		if err != nil {
			return nil, 0, err
		}
		raw := strings.TrimSpace(u.Raw)
		var lines []string
		if raw == "quiet" {
			lines = append(lines, "Ghost chose to skip this week’s reading letter.")
			if e.Reviewed {
				lines = append(lines, "The weekly review was recorded.")
			}
		} else {
			names := e.Picks
			if len(names) == 0 {
				_, task, found := strings.Cut(w.Prompt, store.PromptSeparator)
				if !found {
					task = w.Prompt
				}
				labels := books.CardLabels(task)
				for _, line := range strings.Split(raw, "\n") {
					num, _, ok := strings.Cut(line, " | ")
					id, err := strconv.Atoi(num)
					if !ok || err != nil {
						continue
					}
					if label := labels[id]; label != "" {
						names = append(names, label)
					} else {
						names = append(names, "card "+num)
					}
				}
			}
			for _, name := range names {
				lines = append(lines, "Recommended "+name+".")
			}
			if len(lines) == 0 {
				lines = append(lines, "Recommendation accepted.")
			}
			if e.LetterID != 0 {
				mailbox := "production"
				if s.Cfg.IsCanary() {
					mailbox = "canary"
				}
				lines = append(lines, "Reading letter delivered to the "+mailbox+" mailbox.")
			} else {
				lines = append(lines, "Letter delivery is unconfirmed.")
			}
		}
		if e.Problem != "" {
			lines = append(lines, e.Problem)
		}
		return lines, e.LetterID, nil
	}
	return noAcceptedReply(w, us), 0, nil
}

func workerOutcome(w store.Waking, us []store.Utterance) []string {
	for _, u := range us {
		if !u.Accepted {
			continue
		}
		raw := strings.TrimSpace(u.Raw)
		var mem workmemory.Tool
		if strings.HasPrefix(raw, "{") && json.Unmarshal([]byte(raw), &mem) == nil {
			switch {
			case mem.Recall != "":
				return []string{"Ghost requested a memory lookup before deciding about mail."}
			case mem.Remember != "":
				return []string{"Ghost asked to save a memory before deciding about mail."}
			case mem.Forget != 0:
				return []string{"Ghost asked to forget a memory before deciding about mail."}
			}
		}
		switch {
		case w.Sensor == "lab_idea":
			if raw == "quiet" || raw == "null" {
				return []string{"Ghost chose to skip a lab suggestion."}
			}
			return []string{"Lab suggestion accepted."}
		case strings.HasPrefix(w.Sensor, "curate_"):
			return []string{"Folder review received a filing response. See the run for any proposed or completed moves."}
		case raw == "quiet":
			return []string{"Ghost chose to stay quiet."}
		case w.Sensor == "model_gpu" && strings.HasSuffix(raw, "\nKeep with waking"):
			return []string{"Ghost kept the GPU assessment in this transcript."}
		case strings.HasPrefix(raw, "write ") || w.Sensor == "model_gpu" && (strings.HasSuffix(raw, "\nSend a note") || strings.HasSuffix(raw, "\nSend to owner")):
			return []string{"Ghost requested a note. No finding is linked to this waking."}
		default:
			return []string{"Reply accepted. No downstream result is linked to this waking."}
		}
	}
	return noAcceptedReply(w, us)
}
