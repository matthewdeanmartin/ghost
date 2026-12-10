package model

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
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
