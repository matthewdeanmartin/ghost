package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/model"
)

func TestSyntheticTransport(t *testing.T) {
	var out bytes.Buffer
	p := pipeTransport{json.NewDecoder(strings.NewReader(`{"choices":[{"message":{"content":"KEEP"}}],"usage":{"completion_tokens":3}}`)), json.NewEncoder(&out)}
	c := model.New("http://synthetic.invalid", "fixture", 96, 0, 0)
	c.HTTP.Transport = p
	ctx := context.Background()
	if n, e := c.ContextSize(ctx); e != nil || n != 5120 {
		t.Fatal(n, e)
	}
	msgs := []model.Message{{Role: "user", Content: "example"}}
	if n, e := c.InputTokens(ctx, msgs); e != nil || n < 7 || out.Len() != 0 {
		t.Fatal(n, e)
	}
	result, e := c.Complete(ctx, msgs, "")
	if e != nil || result.Content != "KEEP" || result.Usage.CompletionTokens != 3 || !strings.Contains(out.String(), "example") {
		t.Fatal(e, result)
	}
}
