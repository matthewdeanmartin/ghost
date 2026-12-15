package advisor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/vault"
)

var keyPattern = regexp.MustCompile(`^sk-or-[a-zA-Z0-9_-]{10,506}$`)

func validKey(v []byte) bool { return keyPattern.Match(v) }

func Escalation(provider string) string {
	switch provider {
	case "luna":
		return "sol"
	case "haiku":
		return "sonnet"
	}
	return ""
}

// The database overrides the legacy local-file settings only after an explicit save.
func Policy(ctx context.Context, c *config.Config, s *store.Store) (config.HelpSettings, error) {
	h := c.Help
	if runtime.GOOS != "windows" || c.Realm != config.RealmProd || !c.HasModel() {
		h.Enabled = false
		h.Mode = "local"
		return h, nil
	}
	m, p, e := s.CloudPolicy(ctx)
	if e != nil {
		return config.HelpSettings{}, e
	}
	if m != "" {
		return config.HelpSettings{Enabled: m != "local", Mode: m, Model: p}, nil
	}
	if !h.Enabled {
		h.Mode = "local"
	}
	return h, nil
}

var secrets = []*regexp.Regexp{
	regexp.MustCompile(`(?im)\b(?:[\w-]*(?:password|passphrase|passwd)|(?:backup|archive|recovery)[\s_-]+(?:passphrase|password|key))["']?\s*(?:[:=]|\bis\b)[^\r\n]*`),
	regexp.MustCompile(`(?s)-----BEGIN [^-\n]*PRIVATE KEY-----.*?(?:-----END [^-\n]*PRIVATE KEY-----|$)`),
	regexp.MustCompile(`(?i)\b(?:sk-[a-z0-9_-]{8,}|gh[pousr]_[a-z0-9_]{12,}|github_pat_[a-z0-9_]+|AKIA[A-Z0-9]{16}|[a-f0-9]{64}|eyJ[\w-]+\.[\w-]+\.[\w-]+)\b`),
	regexp.MustCompile(`(?i)\b(?:bearer|basic)\s+[a-z0-9+/_.=-]+`),
	regexp.MustCompile(`(?i)\b(?:[\w-]*(?:password|passwd|api[_-]?key|access[_-]?token|refresh[_-]?token|secret|auth[_-]?token)|token|authorization|cookie|key)["']?\s*[:=]\s*(?:"[^"\n]*"|'[^'\n]*'|[^\s,;]+)`),
	regexp.MustCompile(`(?i)://[^/\s@]+:[^/\s@]+@`),
}

func scrub(text string, key []byte) string {
	text = strings.ReplaceAll(text, string(key), "[redacted]")
	if token := os.Getenv("GHOST_BACKUP_GITHUB_TOKEN"); token != "" {
		text = strings.ReplaceAll(text, token, "[redacted]")
	}
	for _, re := range secrets {
		text = re.ReplaceAllString(text, "[redacted]")
	}
	return text
}

// Translate only a complete alternation of literal labels. Complex grammars
// still rely on task-specific parsing and validation.
var alternatives = regexp.MustCompile(`^"[a-zA-Z0-9_-]+"(?:\s*\|\s*"[a-zA-Z0-9_-]+")+$`)

func labels(grammar string) []string {
	rhs, ok := strings.CutPrefix(grammar, "root ::=")
	if !ok {
		return nil
	}
	rhs = strings.TrimSpace(rhs)
	if strings.HasPrefix(rhs, "(") && strings.HasSuffix(rhs, ")") {
		rhs = strings.TrimSpace(rhs[1 : len(rhs)-1])
	}
	if !alternatives.MatchString(rhs) {
		return nil
	}
	choices := strings.Split(rhs, "|")
	for i, v := range choices {
		choices[i] = strings.Trim(strings.TrimSpace(v), `"`)
	}
	return choices
}

var cloudError = errors.New("OpenRouter request unavailable. Check the key, provider limits and billing in Settings.")

// Attach routes the ordinary model client through the same validators and
// waking records as local inference. No llama.cpp control request goes out.
func Attach(c *model.Client, s *store.Store, provider, purpose string) {
	c.Model = Model(provider)
	c.BaseURL = ""
	c.Recover = nil
	c.Cloud = func(ctx context.Context, client *model.Client, msgs []model.Message, grammar string) (model.Result, error) {
		return generate(ctx, client, s, provider, purpose, msgs, grammar, credential, http.DefaultTransport)
	}
}
func generate(ctx context.Context, c *model.Client, s *store.Store, provider, purpose string, msgs []model.Message, grammar string, key func() ([]byte, error), transport http.RoundTripper) (model.Result, error) {
	var res model.Result
	mode, current, e := s.CloudPolicy(ctx)
	if e != nil || mode != "cloud" || current != provider || Escalation(provider) == "" || c.Model != Model(provider) || ctx.Err() != nil {
		return res, cloudError
	}
	secret, e := key()
	if e != nil || !validKey(secret) {
		return res, cloudError
	}
	defer clear(secret)
	safe := append([]model.Message(nil), msgs...)
	choices := labels(grammar)
	if choices != nil && scrub(grammar, secret) != grammar {
		return res, cloudError
	}
	if choices != nil {
		safe = append([]model.Message{{Role: "system", Content: "Return your decision in the choice field. Allowed values are " + strings.Join(choices, ", ") + "."}}, safe...)
	} else if grammar != "" {
		instruction := "Reply only with a valid result in this GBNF grammar. Do not include markdown or the grammar itself.\n" + grammar
		if len(safe) > 0 && safe[0].Role == "system" {
			safe[0].Content += "\n" + instruction
		} else {
			safe = append([]model.Message{{Role: "system", Content: instruction}}, safe...)
		}
	}
	for i := range safe {
		safe[i].Content = scrub(safe[i].Content, secret)
	}
	effort := "none"
	if provider == "luna" {
		effort = "low"
	}
	payload := map[string]any{
		"model": c.Model, "messages": safe, "stream": false, "max_tokens": min(4096, max(256, c.MaxTokens+192)),
		"reasoning": map[string]string{"effort": effort},
		"provider":  map[string]any{"allow_fallbacks": false, "data_collection": "deny", "max_price": map[string]float64{"prompt": 0.1, "completion": 0.5}},
	}
	if choices != nil {
		payload["provider"].(map[string]any)["require_parameters"] = true
		payload["response_format"] = map[string]any{"type": "json_schema", "json_schema": map[string]any{
			"name": "decision", "strict": true, "schema": map[string]any{
				"type": "object", "required": []string{"choice"}, "additionalProperties": false,
				"properties": map[string]any{"choice": map[string]any{"type": "string", "enum": choices}},
			},
		}}
	}
	body, e := json.Marshal(payload)
	if e != nil || len(body) > 256*1024 || bytes.Contains(body, secret) || !vault.Open(filepath.Dir(s.Path())).AllowsOutbound(body) {
		return res, cloudError
	}
	timed, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(timed, "POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(body))
	if e != nil {
		return res, cloudError
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+string(secret))
	id, e := s.StartCloud(ctx, c.Model, purpose)
	if e != nil {
		return res, cloudError
	}
	status := "failed"
	var cost *float64
	defer func() {
		_ = s.EndCloud(context.WithoutCancel(ctx), id, status, res.Usage.PromptTokens, res.Usage.CompletionTokens, cost)
	}()
	client := http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	start := time.Now()
	resp, e := client.Do(req)
	if e != nil {
		return res, cloudError
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return res, cloudError
	}
	data, e := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var reply struct {
		Model   string
		Choices []struct {
			Message model.Message
			Finish  string `json:"finish_reason"`
		}
		Usage struct {
			model.Usage
			Cost *float64 `json:"cost"`
		}
	}
	if e != nil || json.Unmarshal(data, &reply) != nil || reply.Model != c.Model {
		return res, cloudError
	}
	res.Elapsed = time.Since(start)
	res.Usage = reply.Usage.Usage
	if reply.Usage.Cost != nil && *reply.Usage.Cost >= 0 {
		cost = reply.Usage.Cost
	}
	if len(reply.Choices) != 1 || reply.Choices[0].Finish != "stop" {
		return res, cloudError
	}
	res.Content = strings.TrimSpace(scrub(reply.Choices[0].Message.Content, secret))
	if choices != nil {
		var d struct{ Choice string }
		if json.Unmarshal([]byte(res.Content), &d) != nil || !slices.Contains(choices, d.Choice) {
			return res, cloudError
		}
		res.Content = d.Choice
	}
	if res.Content == "" {
		return res, model.ErrVoid
	}
	status = "complete"
	return res, nil
}
