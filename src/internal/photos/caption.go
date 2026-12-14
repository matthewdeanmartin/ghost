package photos

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

const VisionURL = "http://127.0.0.1:18802"
const GraniteURL = "http://127.0.0.1:18800"

func visionFile(name string) (string, error) {
	switch name {
	case "smol":
		return "smolvlm2-500m-video-instruct-q8_0.gguf", nil
	case "qwen":
		return "qwen3vl-2b-instruct-q4_k_m.gguf", nil
	default:
		return "", errors.New("unknown photo vision model")
	}
}

func (l *Library) checkModel(ctx context.Context, endpoint, name string, vision bool) error {
	var props struct {
		ModelPath  string `json:"model_path"`
		Modalities struct{ Vision bool }
	}
	if err := l.request(ctx, "GET", endpoint+"/props", "", nil, 0, &props, false); err != nil {
		return err
	}
	base := strings.ToLower(filepath.Base(props.ModelPath))
	match := strings.Contains(base, name)
	if strings.HasSuffix(name, ".gguf") {
		match = base == name
	}
	if !match || props.Modalities.Vision != vision {
		return errors.New("unexpected model on the local endpoint")
	}
	return nil
}

// Pending caps a weekly window before it takes the resident model offline.
func (l *Library) Captions(ctx context.Context, limit int, run bool) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Minute)
	defer cancel()
	if run {
		if err := l.checkModel(ctx, VisionURL, "smolvlm2-500m", true); err != nil {
			return 0, err
		}
	}
	var types struct{ Image []string }
	if err := l.json(ctx, "GET", "/server/media-types", nil, &types); err != nil {
		return 0, err
	}
	ext := map[string]bool{}
	for _, e := range types.Image {
		ext[e] = true
	}
	n := 0
	attempts := 0
	err := l.walk(ctx, false, ext, func(p file) error {
		if attempts >= limit {
			return fs.SkipAll
		}
		var done int
		if err := l.DB.QueryRowContext(ctx, "SELECT count(*) FROM photo WHERE hash=? AND caption<>''", p.Hash).Scan(&done); err != nil {
			return err
		}
		if done != 0 {
			return nil
		}
		// The preview belongs to the exact bytes and handles camera formats via Immich.
		m, err := l.lookup(ctx, p.Hash)
		if err != nil {
			return err
		}
		if m.AssetID == "" || m.IsTrashed {
			return nil
		}
		attempts++
		if run {
			caption, err := l.caption(ctx, m.AssetID)
			if err != nil {
				return err
			}
			_, err = l.DB.ExecContext(ctx, "INSERT INTO photo(hash,caption) VALUES(?,?) ON CONFLICT(hash) DO UPDATE SET caption=excluded.caption", p.Hash, caption)
			if err != nil {
				return err
			}
		}
		n++
		if n >= limit {
			return fs.SkipAll
		}
		return nil
	})
	return n, err
}

func (l *Library) caption(ctx context.Context, id string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", l.Immich+"/api/assets/"+id+"/thumbnail?size=preview", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("x-api-key", l.Key)
	resp, err := l.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("Immich preview HTTP %d", resp.StatusCode)
	}
	const max = 16 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return "", err
	}
	return l.describe(ctx, data, originalCaption)
}

const originalCaption = "Thanks for helping someone find this picture again. What visible subjects, setting and distinctive details would you mention in a short caption?"

func (l *Library) describe(ctx context.Context, data []byte, prompt string) (string, error) {
	return l.askImage(ctx, data, prompt, "", 80)
}

func (l *Library) askImage(ctx context.Context, data []byte, prompt, grammar string, tokens int) (string, error) {
	kind := http.DetectContentType(data)
	if len(data) > 16<<20 || !strings.HasPrefix(kind, "image/") {
		return "", errors.New("invalid or oversized preview")
	}
	content := []map[string]any{{"type": "image_url", "image_url": map[string]string{"url": "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data)}}, {"type": "text", "text": prompt}}
	return l.chat(ctx, VisionURL, content, grammar, tokens)
}

var errIncomplete = errors.New("incomplete model answer")

func (l *Library) chat(ctx context.Context, endpoint string, content any, grammar string, tokens int) (string, error) {
	body := map[string]any{"messages": []map[string]any{{"role": "user", "content": content}}, "temperature": 0, "max_tokens": tokens}
	if grammar != "" {
		body["grammar"] = grammar
	}
	data, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	var response struct {
		Choices []struct {
			Message struct{ Content string }
			Finish  string `json:"finish_reason"`
		}
	}
	if err = l.request(ctx, "POST", endpoint+"/v1/chat/completions", "application/json", bytes.NewReader(data), int64(len(data)), &response, false); err != nil {
		return "", err
	}
	if len(response.Choices) != 1 || strings.TrimSpace(response.Choices[0].Message.Content) == "" {
		return "", errors.New("empty model answer")
	}
	if reason := response.Choices[0].Finish; reason != "" && reason != "stop" {
		return "", errIncomplete
	}
	return strings.TrimSpace(response.Choices[0].Message.Content), nil
}
