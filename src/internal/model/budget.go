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
	if c.Cloud != nil {
		// Estimate locally. No remote tokenization or slot probes.
		n := 16
		for _, m := range msgs {
			n += 8 + (len(m.Content)+2)/3
		}
		return n, nil
	}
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
	if c.Cloud != nil {
		return 16384, nil
	}
	props, err := c.Properties(ctx)
	if err == nil && props.Defaults.Size <= 0 {
		err = fmt.Errorf("model reported no context size")
	}
	return props.Defaults.Size, err
}

// Properties selects metadata only. Never forward chat templates or model paths.
type ServerProperties struct {
	Build    string `json:"build_info"`
	Defaults struct {
		Size int `json:"n_ctx"`
	} `json:"default_generation_settings"`
}

func (c *Client) Properties(ctx context.Context) (ServerProperties, error) {
	var props ServerProperties
	err := c.readBudget(ctx, http.MethodGet, "/props", nil, &props)
	return props, err
}

func (c *Client) readBudget(ctx context.Context, method, path string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	// Only replay read-only context queries. Saving or restoring a slot has effects.
	if err != nil && (path == "/props" || path == "/v1/chat/completions/input_tokens") && c.Recover != nil && ctx.Err() == nil && transportFailure(err) && c.Recover(ctx) {
		retry := req.Clone(ctx)
		if req.GetBody != nil {
			retry.Body, err = req.GetBody()
			if err != nil {
				return err
			}
		} else if req.Body != nil {
			return err
		}
		resp, err = c.HTTP.Do(retry)
	}
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("model %s: %s", path, resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(out)
}
