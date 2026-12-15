package model

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
)

// THE WARM CACHE (S25). llama-server can write a slot's KV cache to a file
// in --slot-save-path and read it back. The ghost uses one slot (-np 1), so
// slot 0 is the whole conversation state. Saving and restoring are requests,
// like a completion: the ghost still never starts or stops the server.

// SlotTokens is how many prompt tokens slot 0 holds. Zero on a server that
// has just started and has answered nothing.
func (c *Client) SlotTokens(ctx context.Context) (int, error) {
	var slots []struct {
		ID     int `json:"id"`
		Tokens int `json:"n_prompt_tokens"`
	}
	if err := c.readBudget(ctx, http.MethodGet, "/slots", nil, &slots); err != nil {
		return 0, err
	}
	if len(slots) == 0 {
		return 0, fmt.Errorf("model reported no slots")
	}
	return slots[0].Tokens, nil
}

// SlotBusy refuses an unknown slot state: background work needs a positive idle reading.
func (c *Client) SlotBusy(ctx context.Context) (bool, error) {
	if c.Cloud != nil {
		return false, nil
	}
	var slots []struct {
		Busy *bool `json:"is_processing"`
	}
	if err := c.readBudget(ctx, http.MethodGet, "/slots", nil, &slots); err != nil {
		return false, err
	}
	if len(slots) == 0 {
		return false, fmt.Errorf("model reported no slots")
	}
	for _, s := range slots {
		if s.Busy == nil {
			return false, fmt.Errorf("model did not report slot activity")
		}
		if *s.Busy {
			return true, nil
		}
	}
	return false, nil
}

// SaveSlot writes slot 0 to name in the server's slot folder. name must be a
// plain file name; the server refuses paths.
func (c *Client) SaveSlot(ctx context.Context, name string) (int, error) {
	var out struct {
		Saved int `json:"n_saved"`
	}
	return out.Saved, c.slotAction(ctx, "save", name, &out)
}

// RestoreSlot reads name back into slot 0, and says how many tokens it
// restored.
func (c *Client) RestoreSlot(ctx context.Context, name string) (int, error) {
	var out struct {
		Restored int `json:"n_restored"`
	}
	return out.Restored, c.slotAction(ctx, "restore", name, &out)
}

func (c *Client) slotAction(ctx context.Context, action, name string, out any) error {
	body, err := json.Marshal(map[string]string{"filename": name})
	if err != nil {
		return err
	}
	return c.readBudget(ctx, http.MethodPost, "/slots/0?action="+action, bytes.NewReader(body), out)
}

// WarmName is the slot file a ghost saves its warm cache to: one per model and
// state folder, since production and canary share the server's slot folder.
// The admin site names it the same way to show it (S38).
func WarmName(model, stateDir string) string {
	abs, err := filepath.Abs(stateDir)
	if err != nil {
		abs = stateDir
	}
	sum := sha256.Sum256([]byte(model + "\x00" + abs))
	return "ghost-" + hex.EncodeToString(sum[:8]) + ".bin"
}
