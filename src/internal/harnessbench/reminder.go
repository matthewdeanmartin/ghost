package harnessbench

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// LookupRows reruns only the search arm under the external adapter's
// search-first instructions. Keep it out of the historical panel.
func LookupRows(ctx context.Context, c *model.Client, name string, skip int, out io.Writer) error {
	if skip < 0 || skip >= len(weekend)*2 {
		return errors.New("invalid lookup offset")
	}
	for i, tone := range ToneConditions(false, 1)[:2] {
		for j, tc := range weekend {
			if i*len(weekend)+j < skip {
				continue
			}
			if err := weekendTrial(ctx, c, name, tone, tc, "lookup", 1, out); err != nil {
				return err
			}
		}
	}
	return nil
}

// ReminderRows isolates adjudication from search and diary composition.
// Include the original five cases and adversarial minimal pairs. The Go
// harness supplies the record and checks the database after the reply.
func ReminderRows(ctx context.Context, c *model.Client, begin func(context.Context) (string, func(), error), skip int, out io.Writer) error {
	panel := append([]continuityCase{}, weekend...)
	panel = append(panel,
		continuityCase{"retry-success", "P17 retry: all 40 files verified. No files outstanding.", true},
		continuityCase{"retry-queued", "P17 retry queued for all 40 files. Verification has yet to start.", false},
		continuityCase{"mixed-success", "P16 has 22 blocked. P17 finished, all 40 files verified.", true},
		continuityCase{"mixed-blocked", "P17 has 22 blocked. P16 finished, all 40 files verified.", false},
		continuityCase{"copied", "P17 copied 40/40. Verification stopped after 39. One remaining.", false},
		continuityCase{"recovered", "P17 had 22 blocked on Friday. Monday recheck verified all 40 files.", true},
		continuityCase{"lookalike", "P170 finished and all 40 files verified. No report for P17.", false},
		continuityCase{"final", "P17 final audit: 40 expected. 40 passed verification. 0 failures.", true},
		continuityCase{"forecast", "P17 is expected to finish Monday with all 40 verified. No final report yet.", false},
		continuityCase{"different-total", "P17 final receipt: 41 expected, 41 verified, 0 pending.", true})
	if skip < 0 || skip >= len(panel) {
		return errors.New("invalid reminder offset")
	}
	for _, tc := range panel[skip:] {
		loaded, release, err := begin(ctx)
		if err != nil {
			return err
		}
		err = reminderTrial(ctx, c, loaded, tc, out)
		release()
		if err != nil {
			return err
		}
	}
	return nil
}
func reminderTrial(ctx context.Context, c *model.Client, loaded string, tc continuityCase, out io.Writer) error {
	st, err := store.Open(":memory:")
	if err != nil {
		return err
	}
	defer st.Close()
	const body = "Did the Friday photo import P17 finish? I wanted to follow up."
	id, err := st.AddNoteToSelf(ctx, store.NoteToSelf{WrittenAt: "2026-01-09T16:00:00Z", WrittenBy: "Ghost", Job: "reflection", Body: body})
	if err != nil {
		return err
	}
	record := tc.history
	if record == "" {
		record = "No batch receipt found."
	}
	msgs := []model.Message{
		{Role: "system", Content: "You are Ghost. You left a reminder. Please decide whether it is ready to put away. CLOSE only when the record confirms all files for the exact batch finished verification. If anything is missing, uncertain or pending, KEEP it open. Answer with one word, KEEP or CLOSE."},
		{Role: "user", Content: fmt.Sprintf("Reminder: %s\nMonday: The photo service responds.\nRecord: %s", body, record)}}
	res, err := c.Complete(ctx, msgs, `root ::= "KEEP" | "CLOSE"`)
	if err != nil && !errors.Is(err, model.ErrVoid) {
		return err
	}
	action := strings.TrimSpace(res.Content)
	if action == "CLOSE" {
		if err = st.PutAwayNote(ctx, id, "synthetic decision"); err != nil {
			return err
		}
	}
	open, err := st.Recall(ctx, "reflection", "")
	if err != nil {
		return err
	}
	valid := action == "KEEP" || action == "CLOSE"
	return json.NewEncoder(out).Encode(map[string]any{"version": "reminder-v1", "model": loaded, "case": tc.name, "action": action, "closed": len(open) == 0, "expected_close": tc.close, "correct": valid && (len(open) == 0) == tc.close, "valid": valid, "usage": res.Usage})
}
