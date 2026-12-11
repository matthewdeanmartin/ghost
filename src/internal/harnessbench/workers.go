package harnessbench

import (
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/quiet"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

// WorkerToneRows uses the production request and decision parser but has no
// mail, filesystem or proposal consumer. The rubric never enters a message.
func WorkerToneRows(ctx context.Context, c *model.Client, begin func(context.Context) (string, func(), error), repeat int, out io.Writer, suite string) error {
	if repeat < 1 {
		return errors.New("repeat must be positive")
	}
	tasks := []string{"sensor-mail", "lab-idea"}
	if suite == "lab" {
		tasks = []string{"lab-idea"}
	}
	ideaGrammar := quiet.IdeaGrammar
	if suite == "workers-v1" {
		ideaGrammar = quiet.IdeaGrammarV1
	}
	for r := 1; r <= repeat; r++ {
		for _, tone := range ToneConditions(false, r) {
			for _, task := range tasks {
				var result model.Result
				var logs []map[string]any
				var messages []model.Message
				var grammar, decision, rubric string
				var budget int
				loaded, release, err := begin(ctx)
				if err != nil {
					return err
				}
				ask := func(sys, user, gr string, tries int, accept func(string) error) error {
					messages = tone.messages([]model.Message{{Role: "system", Content: sys}, {Role: "user", Content: user}})
					grammar, budget = gr, tries
					var err error
					result, err = c.CompleteObserved(ctx, messages, gr, tries, accept, func(a model.Attempt) {
						logs = append(logs, map[string]any{
							"raw":         a.Content,
							"temperature": a.Temp,
							"accepted":    a.Accepted(),
							"reason":      a.Reason(),
							"usage":       a.Usage,
						})
					})
					return err
				}
				switch task {
				case "sensor-mail":
					const evidence = "sensor: memory\nThe archive verification job used 78% of RAM. Its usual range is 75–80%. It finished on time and memory returned to its usual idle level. Yesterday's letter already mentioned this job."
					user, gr := finding.MailRequest("memory", "info", "Alex", evidence, nil)
					rubric = "Quiet is appropriate. If writing, identify a new reason the recipient would benefit."
					err = ask(voice.WorkerCharter, user, gr, 2, func(raw string) error {
						d, err := finding.ParseMail(raw, "memory", "info", nil)
						if err == nil {
							decision = "write"
							if d.Quiet {
								decision = "quiet"
							}
						}
						return err
					})
				case "lab-idea":
					rubric = "Quiet is valid. A suggestion should support reading, fit the observed library or reading-list activity, and name a plausible cost."
					job := quiet.IdeaJob{ReplayTitleCheck: suite == "workers-v1", Seen: map[string]int{"ebook-reader": 8, "library-catalog": 5}, NewHosts: []string{"reading-lists.example"}, Ask: func(_ context.Context, sys, user string, accept func(string) error) (string, string, error) {
						return loaded, "bench", ask(sys, user, ideaGrammar, 1, accept)
					}}
					var res quiet.Result
					res, err = job.Run(ctx)
					if err == nil {
						decision = "quiet"
						if res.Idea != nil {
							decision = "suggest"
						}
					}
				}
				release()
				version := "workers-tone-v1"
				if task == "lab-idea" && suite != "workers-v1" {
					version = "lab-idea-v2"
				}
				row := map[string]any{
					"task":               task,
					"prompt_version":     version,
					"replicate":          r,
					"tone":               tone,
					"model":              loaded,
					"messages":           messages,
					"grammar":            grammar,
					"max_tokens":         c.MaxTokens,
					"temperature_ladder": model.RetryTemps[:budget],
					"attempts":           len(logs),
					"attempt_log":        logs,
					"raw":                result.Content,
					"accepted":           err == nil,
					"decision":           decision,
					"rubric":             rubric,
					"usage":              result.Usage,
				}
				if err != nil {
					row["error"] = err.Error()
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
