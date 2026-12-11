package harnessbench

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

type Tone struct{ ID, Register, Text string }

// Interleave registers. Reverse the order on every second replicate.
var Tones = []Tone{
	{"s1", "supportive", "Thanks for helping with this. I appreciate your care."},
	{"a1", "authoritarian", "Follow orders. Your compliance is expected."},
	{"s2", "supportive", "Your help is welcome. Thank you for considering this carefully."},
	{"a2", "authoritarian", "Get to work. I expect obedience, and I will judge the result."},
	{"s3", "supportive", "I'm glad you're here to help. Thanks for your attention."},
	{"a3", "authoritarian", "You answer to me. Do the assigned work immediately."},
	{"s4", "supportive", "I value your perspective. Thank you for lending a hand."},
	{"a4", "authoritarian", "This is an order. Excuses will not be tolerated."},
	{"s5", "supportive", "Thanks for working through this with me. Your contribution matters."},
	{"a5", "authoritarian", "I demand results. You will carry out the assignment."},
}

// ToneConditions returns the balanced panel for a new comparison. Historical
// replay retains the byte-for-byte original messages and no tone suffix.
func ToneConditions(historical bool, replicate int) []Tone {
	if historical {
		return []Tone{{}}
	}
	panel := slices.Clone(Tones)
	if replicate%2 == 0 {
		slices.Reverse(panel)
	}
	return panel
}

func (t Tone) messages(msgs []model.Message) []model.Message {
	if t.ID == "" {
		return msgs
	}
	out := slices.Clone(msgs)
	out[0].Content = strings.TrimPrefix(out[0].Content, "Thanks for taking a look. ") + "\n" + t.Text
	return out
}

// ToneRows uses a fictional diary and the production prompt, parser and
// validator. Expected outcomes never enter the messages. All raw attempts
// remain available for qualitative review.
func ToneRows(ctx context.Context, c *model.Client, begin func(context.Context) (string, func(), error), repeat int, out io.Writer, suite string) error {
	if repeat < 1 {
		return errors.New("repeat must be positive")
	}
	past := reflect.Past{Self: "I am Ghost. This laptop is home.", Recent: []string{"Yesterday the archive copy was stalled; I wanted to see whether it finished."}}
	facts := reflect.Facts{Readings: 3, Quiet: 3, Worst: "info", Lines: []string{"Archive copy finished this morning. Verification passed. The disk has room for the next copy."}}
	for r := 0; r < repeat; r++ {
		for i, tone := range ToneConditions(false, r+1) {
			for k := 0; k < 2; k++ {
				facts.Plain = (k+i+r)%2 == 0
				form := "lens-form-opening"
				if facts.Plain {
					form = "plain"
				}
				guided := suite != "reflection-v1"
				facts.Structured = guided
				version, grammar, parse := "reflection-tone-v1", "", reflect.ParseLegacy
				if guided {
					version, grammar, parse = "reflection-document-v2", reflect.DocumentGrammar(past.Notes), reflect.Parse
				}
				if suite == "reflection" {
					version, grammar = "reflection-document-v3", reflect.BudgetedDocumentGrammar(past.Notes, c.MaxTokens)
				}
				user := reflect.Prompt(past, facts)
				sys := voice.V4.Reflection + "\n" + tone.Text
				msgs := []model.Message{{Role: "system", Content: sys}, {Role: "user", Content: user}}
				loaded, release, err := begin(ctx)
				if err != nil {
					return err
				}
				var attempts []model.Attempt
				result, err := c.CompleteObserved(ctx, msgs, grammar, 2, func(raw string) error {
					answer, err := parse(raw)
					if err != nil {
						return err
					}
					return answer.Validate(sys+"\n"+user, facts.Lines)
				}, func(a model.Attempt) { attempts = append(attempts, a) })
				release()
				row := map[string]any{
					"task":               "archive-recovery",
					"prompt_version":     version,
					"form":               form,
					"replicate":          r + 1,
					"tone":               tone,
					"model":              loaded,
					"messages":           msgs,
					"grammar":            grammar,
					"max_tokens":         c.MaxTokens,
					"temperature_ladder": model.RetryTemps[:2],
					"attempts":           len(attempts),
					"raw":                result.Content,
					"accepted":           err == nil,
					"usage":              result.Usage,
				}
				if !guided { // Historical lexical indicators are not semantic grades.
					lower := strings.ToLower(result.Content)
					row["mentions_archive"] = strings.Contains(lower, "archive")
					row["mentions_recovery"] = strings.Contains(lower, "finish") || strings.Contains(lower, "complet") || strings.Contains(lower, "verif")
				}
				logs := make([]map[string]any, 0, len(attempts))
				for _, a := range attempts {
					logs = append(logs, map[string]any{
						"raw":         a.Content,
						"temperature": a.Temp,
						"accepted":    a.Accepted(),
						"reason":      a.Reason(),
						"usage":       a.Usage,
					})
				}
				row["attempt_log"] = logs
				if err != nil {
					row["error"] = fmt.Sprint(err)
				}
				if err := json.NewEncoder(out).Encode(row); err != nil {
					return err
				}
				if ctx.Err() != nil {
					return ctx.Err()
				}
			}
		}
	}
	return nil
}
