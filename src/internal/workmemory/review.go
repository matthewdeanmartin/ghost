// Package workmemory gives an already-triggered mail review a bounded memory tool.
package workmemory

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/matthewdeanmartin/ghost/internal/grammar"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

const Version = "problem-mail-memory-v2"
const toolPrompt = `You have a memory tool. When an earlier episode could change your decision, use {"recall":"search words"} to see what you knew then. You can also use {"remember":"lesson"} or {"forget":123} for a shown memory. What would help here?`
const oldToolPrompt = "You can decide about the letter now. If an earlier episode might help, recall a few words about it. You can remember a lesson from this episode or forget a memory shown here."

type Tool struct {
	Recall   string `json:"recall,omitempty"`
	Remember string `json:"remember,omitempty"`
	Forget   int64  `json:"forget,omitempty"`
}
type Reply struct {
	Result   model.Result
	WakingID int64
	Model    string
}
type Complete func(context.Context, []model.Message, string, func(string) error) (Reply, error)
type Review struct {
	// Experimental reflection trials may look up evidence once. Reminder
	// decisions still belong to the reflection document.
	ReflectionLookup bool
	Store            *store.Store
	Run, Job, Person string
	Now              time.Time
	// Sample is decided from the run ID and job in production; trials can hold it fixed.
	Sample bool
	// ArchivedV1 replays the original benchmark wording.
	ArchivedV1 bool
}

func Sample(run, job string) bool { return sha256.Sum256([]byte(run + "\x00" + job))[0]%4 == 0 }
func Job(sensor string) string {
	switch sensor {
	case "docker_cpu", "docker_state", "docker_disk", "docker_desktop", "calibre_web", "immich":
		return "services"
	case "disk", "disk_growth", "disk_usage":
		return "storage"
	}
	return sensor
}
func renderMemory(n store.NoteToSelf) string {
	job := n.Job
	if job == "" {
		job = "reflection"
	}
	return fmt.Sprintf("Ghost memory #%d (%s, %s): %q", n.ID, job, n.WrittenAt, n.Body)
}
func renderMessage(m store.ContextMessage) string {
	return fmt.Sprintf("Message from %s (%s, expires %s): %q", m.Sender, m.Arrived, m.Expires, m.Body)
}
func withTools(base string, ids []int64) string {
	root, rest, _ := strings.Cut(base, "\n")
	root += " | recall | remember"
	extra := `recall ::= "{\"recall\":\"" memchar{1,90} "\"}"
remember ::= "{\"remember\":\"" memchar{1,120} "\"}"`
	if len(ids) > 0 {
		choices := make([]string, len(ids))
		for i, id := range ids {
			choices[i] = strconv.Quote(strconv.FormatInt(id, 10))
		}
		root += " | forget"
		extra += "\nforget ::= \"{\\\"forget\\\":\" (" + strings.Join(choices, " | ") + ") \"}\""
	}
	return root + "\n" + extra + "\n" + strings.Replace(grammar.JSONChar, "char ::=", "memchar ::=", 1) + "\n" + rest
}

type contextLine struct {
	text string
	id   int64
}

// RunReview records every completion via ask. Only a validated, accepted tool
// request gets a side effect. Delivery stays with the caller's original parser.
func (r Review) RunReview(ctx context.Context, client *model.Client, base []model.Message, baseGrammar string, accept func(string) error, ask Complete) (Reply, error) {
	if len(base) != 2 {
		return Reply{}, errors.New("memory review requires system and evidence")
	}
	capacity, err := client.ContextSize(ctx)
	if err != nil {
		return ask(ctx, base, baseGrammar, accept)
	}
	limit := capacity - client.MaxTokens
	baseTokens, err := client.InputTokens(ctx, base)
	if err != nil {
		return ask(ctx, base, baseGrammar, accept)
	}
	limit = min(limit, baseTokens+480)
	var lines []contextLine
	pins, err := r.Store.ActiveMessages(ctx, r.Now, r.Person, r.Job)
	if err == nil {
		for _, m := range pins {
			lines = append(lines, contextLine{text: renderMessage(m)})
		}
	}
	if r.Sample {
		recent, _ := r.Store.Recall(ctx, r.Job, "")
		for _, n := range recent {
			lines = append(lines, contextLine{renderMemory(n), n.ID})
		}
	}
	instruction := toolPrompt
	if r.ReflectionLookup {
		instruction = `If earlier evidence would help, you can ask once with {"recall":"search words"} before writing your reflection.`
	}
	if r.ArchivedV1 {
		instruction = oldToolPrompt
	}
	status := ""
	for turn := 0; turn <= 2; turn++ {
		useTool := turn < 2 && (!r.ReflectionLookup || turn == 0)
		msgs := append([]model.Message(nil), base...)
		var ids []int64
		// Drop whole optional items, preserving today's evidence and the reply budget.
		for {
			var b strings.Builder
			b.WriteString(base[1].Content)
			ids = nil
			if useTool {
				b.WriteString("\n\n" + instruction)
			}
			if status != "" {
				b.WriteString("\n" + status)
			}
			for _, line := range lines {
				b.WriteString("\n" + line.text)
				if line.id != 0 {
					ids = append(ids, line.id)
				}
			}
			msgs[1].Content = b.String()
			n, err := client.InputTokens(ctx, msgs)
			if err != nil {
				return ask(ctx, base, baseGrammar, accept)
			}
			if n <= limit {
				break
			}
			if len(lines) == 0 {
				return ask(ctx, base, baseGrammar, accept)
			}
			lines = lines[:len(lines)-1]
		}
		gr := baseGrammar
		if useTool {
			if r.ReflectionLookup {
				root, rest, _ := strings.Cut(gr, "\n")
				gr = root + " | recall\n" + `recall ::= "{\"recall\":\"" char{1,90} "\"}"` + "\n" + rest
			} else {
				gr = withTools(gr, ids)
			}
		}
		var call Tool
		answer, err := ask(ctx, msgs, gr, func(raw string) error {
			call = Tool{}
			raw = strings.TrimSpace(raw)
			if !useTool || !strings.HasPrefix(raw, "{") {
				return accept(raw)
			}
			if r.ReflectionLookup && !strings.HasPrefix(raw, `{"recall":`) {
				return accept(raw)
			}
			var fields map[string]json.RawMessage
			if json.Unmarshal([]byte(raw), &fields) != nil || len(fields) != 1 || json.Unmarshal([]byte(raw), &call) != nil {
				return errors.New("invalid memory request")
			}
			call.Recall = strings.TrimSpace(call.Recall)
			call.Remember = strings.TrimSpace(call.Remember)
			if call.Recall != "" && utf8.RuneCountInString(call.Recall) <= 90 {
				return nil
			}
			if call.Remember != "" && utf8.RuneCountInString(call.Remember) <= 120 {
				return nil
			}
			for _, id := range ids {
				if call.Forget == id {
					return nil
				}
			}
			return errors.New("memory request needs text or a shown memory")
		})
		if err != nil || call == (Tool{}) {
			return answer, err
		}
		switch {
		case call.Recall != "":
			matches, e := r.Store.Recall(ctx, r.Job, call.Recall)
			status = fmt.Sprintf("Lookup %q found %d memories.", call.Recall, len(matches))
			if e != nil {
				status = "Memory lookup was unavailable."
			}
			// Newly requested results take precedence over optional earlier suggestions.
			var results []contextLine
			for _, m := range matches {
				results = append(results, contextLine{renderMemory(m), m.ID})
			}
			var pinsOnly []contextLine
			for _, l := range lines {
				if l.id == 0 {
					pinsOnly = append(pinsOnly, l)
				}
			}
			lines = append(results, pinsOnly...)
		case call.Remember != "":
			status = "Memory could not be saved."
			if answer.WakingID != 0 {
				id, e := r.Store.AddNoteToSelf(ctx, store.NoteToSelf{RunID: r.Run, WakingID: answer.WakingID, WrittenBy: answer.Model, Job: r.Job, Body: call.Remember})
				if e == nil {
					status = fmt.Sprintf("Saved Ghost memory #%d: %q.", id, call.Remember)
				}
			}
		case call.Forget != 0:
			status = "Memory could not be put away."
			if answer.WakingID != 0 && r.Store.PutAwayNote(ctx, call.Forget, fmt.Sprintf("Ghost · waking %d", answer.WakingID)) == nil {
				status = fmt.Sprintf("Forgot memory #%d.", call.Forget)
				kept := lines[:0]
				for _, l := range lines {
					if l.id != call.Forget {
						kept = append(kept, l)
					}
				}
				lines = kept
			}
		}
	}
	return Reply{}, errors.New("memory review exhausted without a delivery decision")
}
