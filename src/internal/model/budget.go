package model

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// llama-server counts the templated conversation, including role delimiters.
func (c *Client) InputTokens(ctx context.Context, msgs []Message) (int, error) {
	raw, err := json.Marshal(chatReq{Model: c.Model, Messages: msgs, MaxTokens: c.MaxTokens, CachePrompt: true})
	if err != nil {
		return 0, err
	}
	var out struct {
		Count int `json:"input_tokens"`
	}
	err = c.readBudget(ctx, http.MethodPost, "/v1/chat/completions/input_tokens", bytes.NewReader(raw), &out)
	if err == nil && out.Count <= 0 {
		err = fmt.Errorf("model reported no input token count")
	}
	return out.Count, err
}

// The slot size can change when the operator restarts the resident server.
func (c *Client) ContextSize(ctx context.Context) (int, error) {
	var props struct {
		Defaults struct {
			Size int `json:"n_ctx"`
		} `json:"default_generation_settings"`
	}
	err := c.readBudget(ctx, http.MethodGet, "/props", nil, &props)
	if err == nil && props.Defaults.Size <= 0 {
		err = fmt.Errorf("model reported no context size")
	}
	return props.Defaults.Size, err
}

func (c *Client) readBudget(ctx context.Context, method, path string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("model %s: %s", path, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
