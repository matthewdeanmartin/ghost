package advisor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

func Model(name string) string {
	switch name {
	case "luna":
		return "openai/gpt-6-luna"
	case "haiku":
		return "anthropic/claude-haiku-5.5"
	}
	return ""
}

type Opinion struct {
	Priority      string
	Input, Output int
	Cost          float64
}

var unavailable = errors.New("second opinion unavailable")

func Ask(ctx context.Context, name string, b Brief) (Opinion, error) {
	return ask(ctx, name, b, credential, http.DefaultTransport)
}

func ask(ctx context.Context, name string, b Brief, key func() ([]byte, error), transport http.RoundTripper) (Opinion, error) {
	var empty Opinion
	id := Model(name)
	if ctx.Err() != nil || id == "" || len(b.facts) == 0 {
		return empty, unavailable
	}
	effort := "low"
	if name == "haiku" {
		effort = "none"
	}
	schema := map[string]any{"type": "object", "properties": map[string]any{"priority": map[string]any{"type": "string", "enum": []string{"prompt", "routine", "uncertain"}}}, "additionalProperties": false, "required": []string{"priority"}}
	payload := map[string]any{
		"model": id, "max_tokens": 512, "stream": false,
		"reasoning":       map[string]string{"effort": effort},
		"provider":        map[string]any{"allow_fallbacks": false, "require_parameters": true, "data_collection": "deny", "zdr": true, "max_price": map[string]float64{"prompt": 0.1, "completion": 0.5}},
		"response_format": map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "priority", "strict": true, "schema": schema}},
		"messages": []map[string]string{
			{"role": "system", "content": "Help a local computer caretaker decide how soon an operator should check these observations. Choose prompt for likely impact on ongoing work or reliability, routine if a maintenance window is sufficient, uncertain if the evidence is inadequate. Busy hardware alone is often normal."},
			{"role": "user", "content": strings.Join(b.facts, " ")},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil || len(body) > 2048 {
		return empty, unavailable
	}
	timed, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(timed, http.MethodPost, "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return empty, unavailable
	}
	secret, err := key()
	if err != nil || len(secret) == 0 {
		return empty, unavailable
	}
	defer clear(secret)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+string(secret))
	client := http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return empty, unavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return empty, unavailable
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if err != nil || len(data) > 65536 {
		return empty, unavailable
	}
	var result struct {
		Model   string
		Choices []struct {
			Finish  string `json:"finish_reason"`
			Message struct{ Content string }
		}
		Usage struct {
			Input  int `json:"prompt_tokens"`
			Output int `json:"completion_tokens"`
			Cost   *float64
		}
	}
	if json.Unmarshal(data, &result) != nil || result.Model != id || len(result.Choices) != 1 || result.Choices[0].Finish != "stop" || result.Usage.Cost == nil || *result.Usage.Cost < 0 {
		return empty, unavailable
	}
	var answer struct {
		Priority string `json:"priority"`
	}
	dec := json.NewDecoder(strings.NewReader(result.Choices[0].Message.Content))
	dec.DisallowUnknownFields()
	if dec.Decode(&answer) != nil || dec.Decode(new(any)) != io.EOF || (answer.Priority != "prompt" && answer.Priority != "routine" && answer.Priority != "uncertain") {
		return empty, unavailable
	}
	return Opinion{answer.Priority, result.Usage.Input, result.Usage.Output, *result.Usage.Cost}, nil
}
