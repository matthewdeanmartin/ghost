package chat

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// Fit whole, answered exchanges to the loaded model's actual context. The archive stays complete.
func fit(ctx context.Context, c *model.Client, history []store.ChatTurn, prompt string) ([]model.Message, int, int, error) {
	size, err := c.ContextSize(ctx)
	if err != nil {
		return nil, 0, 0, err
	}
	msgs := []model.Message{}
	for _, t := range history {
		if t.Status == "complete" && t.Answer != "" {
			msgs = append(msgs, model.Message{Role: "user", Content: t.Prompt}, model.Message{Role: "assistant", Content: t.Answer})
		}
	}
	msgs = append(msgs, model.Message{Role: "user", Content: prompt})
	original := len(msgs)
	// Binary search the oldest complete turn that fits, reserving room for the answer.
	budget := min(1536, size/2)
	low, high := 0, len(msgs)/2
	for low < high {
		mid := (low + high) / 2
		n, err := c.InputTokens(ctx, msgs[mid*2:])
		if err != nil {
			return nil, 0, 0, err
		}
		if n+budget <= size-32 {
			high = mid
		} else {
			low = mid + 1
		}
	}
	msgs = msgs[low*2:]
	n, err := c.InputTokens(ctx, msgs)
	if err != nil {
		return nil, 0, 0, err
	}
	budget = min(budget, size-n-32)
	if budget < 32 {
		return nil, 0, 0, errors.New("this message exceeds the selected model’s context; shorten it and send again")
	}
	return msgs, (original - len(msgs)) / 2, budget, nil
}

func Generate(ctx context.Context, base string, p Profile, thinking bool, history []store.ChatTurn, t *store.ChatTurn, publish func()) error {
	c := model.New(base, p.File, 1536, 0.7, 15*time.Minute)
	msgs, omitted, budget, err := fit(ctx, c, history, t.Prompt)
	if err != nil {
		return err
	}
	t.Omitted = omitted
	body, err := json.Marshal(map[string]any{"model": p.File, "messages": msgs, "stream": true, "stream_options": map[string]bool{"include_usage": true}, "cache_prompt": true, "max_tokens": budget, "seed": t.Seed, "reasoning_format": "deepseek", "chat_template_kwargs": map[string]bool{"enable_thinking": thinking, "thinking": thinking}})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", base+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	start := time.Now()
	defer func() { t.Elapsed = time.Since(start).Milliseconds() }()
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 700))
		return fmt.Errorf("model returned %s: %s", resp.Status, raw)
	}
	return consume(resp.Body, t, publish)
}

func consume(reader io.Reader, t *store.ChatTurn, publish func()) error {
	lines := bufio.NewScanner(reader)
	lines.Buffer(make([]byte, 4096), 1<<20)
	finished := false
	for lines.Scan() {
		raw, ok := strings.CutPrefix(lines.Text(), "data:")
		if !ok {
			continue
		}
		raw = strings.TrimSpace(raw)
		if raw == "[DONE]" {
			if !finished {
				return errors.New("model stream ended before a finish reason")
			}
			if strings.TrimSpace(t.Answer) == "" {
				return errors.New("model finished without an answer")
			}
			return nil
		}
		var chunk struct {
			Error   *struct{ Message string }
			Choices []struct {
				Delta struct {
					Content   string
					Reasoning string `json:"reasoning_content"`
				}
				Finish string `json:"finish_reason"`
			}
			Timings *struct {
				TPS    float64 `json:"predicted_per_second"`
				Cached int     `json:"cache_n"`
			}
		}
		if err := json.Unmarshal([]byte(raw), &chunk); err != nil {
			return err
		}
		if chunk.Error != nil {
			return errors.New(chunk.Error.Message)
		}
		for _, v := range chunk.Choices {
			t.Answer += v.Delta.Content
			t.Reasoning += v.Delta.Reasoning
			if v.Finish != "" {
				finished = true
				if v.Finish == "length" {
					t.Problem = "Reached the reply token limit."
				}
			}
		}
		if chunk.Timings != nil {
			t.TPS = chunk.Timings.TPS
			t.Cached = chunk.Timings.Cached
		}
		if !t.Slow {
			publish()
		}
	}
	if err := lines.Err(); err != nil {
		return err
	}
	return errors.New("connection closed before the model finished")
}
