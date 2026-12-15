package advisor

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/gpureview"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

type stub func(*http.Request) (*http.Response, error)

func (f stub) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPrivacy(t *testing.T) {
	for _, r := range []sensor.Reading{
		{Sensor: "harness", Interesting: true, OK: true, Severity: "warning", Payload: sensor.HarnessPayload{SiteUp: false, Tasks: []sensor.TaskState{{Name: "PRIVATE", Verdict: "failed PRIVATE", Registered: true}}, Logs: []sensor.FileStat{{Name: "PRIVATE", MB: 798}}}},
		{Sensor: "model_gpu", Interesting: true, OK: true, Severity: "info", Payload: sensor.ModelGPUPayload{GPU: "PRIVATE", Window: &gpureview.Window{Task: "PRIVATE", Model: "PRIVATE", Samples: []gpureview.Sample{{ThermalLimit: true}}}}},
	} {
		b, ok := Preflight(r)
		if !ok {
			t.Fatal(r.Sensor)
		}
		for _, name := range []string{"luna", "haiku"} {
			for _, content := range []string{`{"priority":"routine"}`, `{"priority":"prompt","action":"execute"}`, `{"priority":"invalid"}`, `{"priority":"routine"} {}`} {
				token := []byte("PRIVATE")
				result, e := ask(context.Background(), name, b, func() ([]byte, error) { return token, nil }, stub(func(req *http.Request) (*http.Response, error) {
					raw, _ := io.ReadAll(req.Body)
					if strings.Contains(string(raw), "PRIVATE") || !strings.Contains(string(raw), `"zdr":true`) || !strings.Contains(string(raw), `"data_collection":"deny"`) || !strings.Contains(string(raw), `"allow_fallbacks":false`) || req.URL.String() != "https://openrouter.ai/api/v1/chat/completions" {
						t.Fatal("privacy boundary")
					}
					data, _ := json.Marshal(map[string]any{"model": Model(name), "usage": map[string]any{"cost": 0.0001}, "choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": content}}}})
					return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
				}))
				if !result.Priced || result.Cost != 0.0001 || token[0] != 0 || (e == nil) != (content == `{"priority":"routine"}`) {
					t.Fatal(result, e)
				}
			}
		}
		r.Sensor = "reflection"
		if _, ok := Preflight(r); ok {
			t.Fatal("mismatched source")
		}
	}
	if _, ok := Preflight(sensor.Reading{Sensor: "harness", OK: true, Interesting: true, Severity: "warning", Payload: sensor.HarnessPayload{DBCheck: "PRIVATE"}}); ok {
		t.Fatal("critical warning sent")
	}
}
func TestNoSecretBeforePreflight(t *testing.T) {
	key := func() ([]byte, error) { t.Fatal("unnecessary key access"); return nil, nil }
	_, _ = ask(context.Background(), "luna", Brief{}, key, nil)
	_, _ = ask(context.Background(), "unknown", Brief{facts: []string{"fixture"}}, key, nil)
}
