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

	"github.com/matthewdeanmartin/ghost/internal/calendar"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// Source is an archived job exchange. Its original system instructions are
// presented as historical evidence, and its final reply retains its assistant role.
type Source struct{ Prompt, Answer, Character string }

func (s Source) prefix(msgs []model.Message) []model.Message {
	if s.Character != "" {
		card := s.Character
		s.Character = ""
		return append([]model.Message{{Role: "system", Content: card}}, s.prefix(msgs)...)
	}
	if s.Prompt == "" {
		return msgs
	}
	if s.Answer != "" {
		return append([]model.Message{{Role: "user", Content: s.Prompt}, {Role: "assistant", Content: s.Answer}}, msgs...)
	}
	result := append([]model.Message(nil), msgs...)
	result[0].Content = s.Prompt + "\nConversation continues:\n" + result[0].Content
	return result
}

func excerpt(text string, limit int) string {
	r := []rune(text)
	if len(r) <= limit {
		return text
	}
	return string(r[:limit/2]) + "\n[… excerpt shortened for context …]\n" + string(r[len(r)-(limit-limit/2):])
}

// Fit whole, answered exchanges to the loaded model's actual context. The archive stays complete.
func fit(ctx context.Context, c *model.Client, history []store.ChatTurn, source Source, prompt string) ([]model.Message, int, int, bool, error) {
	size, err := c.ContextSize(ctx)
	if err != nil {
		return nil, 0, 0, false, err
	}
	msgs := []model.Message{}
	for _, t := range history {
		if t.Status == "complete" && t.Answer != "" {
			prior := t.Prompt
			if source.Character != "" && t.Started > 0 {
				prior = "Earlier message, " + calendar.Stamp(time.Now(), time.UnixMilli(t.Started)) + ": " + prior
			}
			msgs = append(msgs, model.Message{Role: "user", Content: prior}, model.Message{Role: "assistant", Content: t.Answer})
		}
	}
	msgs = append(msgs, model.Message{Role: "user", Content: prompt})
	// Reserve some room for a reply even on a small model. Only shorten an
	// oversized source after measuring it with the current question alone.
	budget := min(1536, size/2)
	reserve := budget
	clipped := false
	if source.Prompt != "" {
		reserve = min(256, budget)
		limit := max(len([]rune(source.Prompt)), len([]rune(source.Answer)))
		originalSource := source
		for {
			n, err := c.InputTokens(ctx, source.prefix(msgs[len(msgs)-1:]))
			if err != nil {
				return nil, 0, 0, false, err
			}
			if size-n-32 >= reserve {
				break
			}
			if limit <= 96 {
				break
			}
			limit = max(96, limit/2)
			clipped = true
			source = Source{Character: originalSource.Character, Prompt: excerpt(originalSource.Prompt, limit), Answer: excerpt(originalSource.Answer, limit)}
		}
	}
	// Binary search the oldest complete turn that fits, reserving room for the answer.
	low, high := 0, len(msgs)/2
	for low < high {
		mid := (low + high) / 2
		n, err := c.InputTokens(ctx, source.prefix(msgs[mid*2:]))
		if err != nil {
			return nil, 0, 0, false, err
		}
		if n+reserve <= size-32 {
			high = mid
		} else {
			low = mid + 1
		}
	}
	msgs = source.prefix(msgs[low*2:])
	n, err := c.InputTokens(ctx, msgs)
	if err != nil {
		return nil, 0, 0, false, err
	}
	budget = min(budget, size-n-32)
	if budget < 32 {
		return nil, 0, 0, false, errors.New("this message exceeds the selected model’s context; shorten it and send again")
	}
	return msgs, low, budget, clipped, nil
}

func GenerateCloud(ctx context.Context, c *model.Client, history []store.ChatTurn, source Source, t *store.ChatTurn) error {
	msgs, omitted, budget, clipped, err := fit(ctx, c, history, source, t.Prompt)
	if err != nil {
		return err
	}
	c.MaxTokens = budget
	t.Omitted = omitted
	if clipped {
		t.Problem = "Part of the recorded waking was shortened."
	}
	res, err := c.Complete(ctx, msgs, "")
	if err != nil {
		return err
	}
	t.Answer = res.Content
	t.Elapsed = res.Elapsed.Milliseconds()
	t.TPS = res.TokensPerSec()
	return nil
}

func Generate(ctx context.Context, base string, p Profile, thinking bool, history []store.ChatTurn, source Source, t *store.ChatTurn, publish func()) error {
	c := model.New(base, p.File, 1536, 0.7, 15*time.Minute)
	msgs, omitted, budget, clipped, err := fit(ctx, c, history, source, t.Prompt)
	if err != nil {
		return err
	}
	t.Omitted = omitted
	if clipped {
		t.Problem = "Part of the recorded waking was shortened to fit this model’s context."
	}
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
					t.Problem = strings.TrimSpace(t.Problem + " Reached the reply token limit.")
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
