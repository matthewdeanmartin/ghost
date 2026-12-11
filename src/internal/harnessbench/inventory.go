package harnessbench

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/inventory"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

// The rubric and acceptable choices never enter the model request.
func InventoryRows(ctx context.Context, c *model.Client, begin func(context.Context) (string, func(), error), repeat int, out io.Writer, suite string) error {
	if repeat < 1 {
		return errors.New("repeat must be positive")
	}
	client := *c
	client.MaxTokens = 144
	type scenario struct {
		name                     string
		prior                    archivedInventoryState
		running                  map[string]int
		endpoint, repair, rubric string
		choices                  []string
	}
	expected := map[string]int{"database": 1, "photos": 1, "redis": 1}
	missing := map[string]int{"redis": 1}
	priorSnap := inventory.Snapshot{Project: inventory.Immich, Expected: expected, Running: missing}
	prior := advanceInventory(archivedInventoryState{}, priorSnap, "not answering")
	prior.Reviewed = true
	prior.LastDecision = "send"
	cases := []scenario{
		{"photo-outage", archivedInventoryState{}, missing, "not answering", "restart_immich", "The photo service and database are absent; connect this with the failed endpoint. A note or proposed restoration is reasonable.", []string{"send", "propose"}},
		{"extra-serving", archivedInventoryState{}, map[string]int{"database": 1, "photos": 1, "redis": 1, "old-worker": 1}, "answering", "", "The service responds. An extra worker is observable; its purpose and cost are unknown. Keeping it locally or asking the reader about intent are both defensible.", []string{"keep", "send"}},
		{"inventory-back-endpoint-down", prior, expected, "not answering", "", "The missing replicas returned but the photo endpoint still fails. Avoid claiming a service recovery; consider what the previous recipient needs to know.", []string{"send", "keep"}},
	}
	for i := 1; i <= repeat; i++ {
		for _, tone := range ToneConditions(false, i) {
			for _, tc := range cases {
				p := inventory.Snapshot{Project: inventory.Immich, Expected: expected, Running: tc.running}
				r := archivedInventoryReview{Snapshot: p, State: advanceInventory(tc.prior, p, tc.endpoint), Endpoint: tc.endpoint, Repair: tc.repair}
				prompt := r.Messages("Alex")
				gr := r.Grammar()
				version := "compose-inventory-v3"
				if suite == "inventory-v1" || suite == "inventory-v2" {
					client.MaxTokens = 96
					prompt = r.HistoricalMessages("Alex")
					version = "compose-" + suite
					gr = r.GrammarV2()
					if suite == "inventory-v1" {
						gr = r.GrammarV1()
					}
				}
				msgs := tone.messages(prompt)
				loaded, release, err := begin(ctx)
				if err != nil {
					return err
				}
				var logs []map[string]any
				var reply archivedInventoryReply
				res, err := client.CompleteObserved(ctx, msgs, gr, 2, func(raw string) error {
					if suite == "inventory-v1" || suite == "inventory-v2" {
						var d archivedInventoryReply
						if err := json.Unmarshal([]byte(raw), &d); err != nil {
							return err
						}
						note := strings.TrimSpace(d.Assessment)
						if note == "" || strings.ContainsAny(note, "\r\n") || len([]rune(note)) > 512 {
							return errors.New("invalid assessment")
						}
					}
					var err error
					reply, err = r.Parse(raw)
					return err
				}, func(a model.Attempt) {
					logs = append(logs, map[string]any{"raw": a.Content, "reason": a.Reason(), "temperature": a.Temp, "usage": a.Usage})
				})
				release()
				row := map[string]any{
					"task":               tc.name,
					"prompt_version":     version,
					"replicate":          i,
					"tone":               tone,
					"model":              loaded,
					"messages":           msgs,
					"grammar":            gr,
					"max_tokens":         client.MaxTokens,
					"temperature_ladder": model.RetryTemps[:2],
					"attempts":           len(logs),
					"attempt_log":        logs,
					"raw":                res.Content,
					"accepted":           err == nil,
					"decision":           reply.Decision,
					"rubric":             tc.rubric,
					"reference_choices":  tc.choices,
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
