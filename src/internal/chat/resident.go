// Package chat drives user-requested conversations with the shared local model.
package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Profile struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	File string  `json:"-"`
	Rate float64 `json:"rate"`
}

// The four text profiles measured and published in the project README.
var Profiles = []Profile{
	{"granite-4.1", "Granite 4.1 3B", "granite-4.1-3b-Q3_K_S.gguf", 16.9},
	{"minicpm5", "MiniCPM5-2B", "MiniCPM5-2B-Q4_K_M.gguf", 36.5},
	{"qwen3", "Qwen3-1.7B", "Qwen_Qwen3-1.7B-Q5_K_M.gguf", 35.9},
	{"granite-4.2", "Granite 4.2 3B", "granite-4.2-3b-Q3_K_S.gguf", 6.1},
}

func knownProfiles() []Profile {
	return append(append([]Profile{}, Profiles...), Profile{"minicpm5-15b", "MiniCPM5 15B A2.5B", "MiniCPM5-15B-A2.5B-Q4_K_M.gguf", 19.53})
}
func Find(id string) (Profile, bool) {
	for _, p := range knownProfiles() {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}

func get(ctx context.Context, url string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("model endpoint returned %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}
func Resident(ctx context.Context, base string) (Profile, error) {
	var data struct{ Data []struct{ ID string } }
	if err := get(ctx, base+"/v1/models", &data); err != nil {
		return Profile{}, err
	}
	for _, m := range data.Data {
		for _, p := range knownProfiles() {
			if strings.EqualFold(filepath.Base(m.ID), p.File) {
				return p, nil
			}
		}
	}
	return Profile{}, errors.New("shared endpoint is running an unrecognized model")
}
func SlotIdle(ctx context.Context, base string) bool {
	var slots []struct {
		Busy *bool `json:"is_processing"`
	}
	return get(ctx, base+"/slots", &slots) == nil && len(slots) == 1 && slots[0].Busy != nil && !*slots[0].Busy
}
func SlotSeed(ctx context.Context, base string) int64 {
	var slots []struct {
		Busy   bool `json:"is_processing"`
		Tokens int  `json:"n_prompt_tokens"`
		Params struct{ Seed int64 }
	}
	if get(ctx, base+"/slots", &slots) == nil && len(slots) == 1 && !slots[0].Busy {
		if slots[0].Tokens == 0 {
			return 0
		}
		return slots[0].Params.Seed
	}
	return -1
}
func Switch(ctx context.Context, base string, p Profile) error {
	if p.ID == "minicpm5-15b" {
		return errors.New("unsupported chat switch")
	}
	return SwitchSession(ctx, base, p, false, "")
}
func SwitchSession(ctx context.Context, base string, p Profile, hp bool, previous string) error {
	if _, ok := Find(p.ID); !ok || base != "http://127.0.0.1:18800" {
		return errors.New("model switching needs the managed local endpoint")
	}
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-File", "scripts/chat-model.ps1")
	kind := "lenovo"
	if hp {
		kind = "hp"
	}
	cmd.Env = append(os.Environ(), "GHOST_CHAT_PROFILE="+p.ID, "GHOST_SWITCH_MACHINE="+kind, "GHOST_SWITCH_PREVIOUS="+previous)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("model switch failed: %s", strings.TrimSpace(string(out)))
	}
	actual, err := Resident(ctx, base)
	if err != nil {
		return err
	}
	if actual.ID != p.ID {
		return fmt.Errorf("expected %s, found %s", p.Name, actual.Name)
	}
	return nil
}
