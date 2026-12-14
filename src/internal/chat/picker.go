package chat

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/config"
)

//go:embed catalog.json
var catalog []byte

type Candidate struct {
	ID          string  `json:"id"`
	Machine     string  `json:"machine"`
	Name        string  `json:"name"`
	Tuning      string  `json:"tuning"`
	Note        string  `json:"note"`
	Recommended bool    `json:"recommended"`
	Installed   bool    `json:"installed"`
	Score       float64 `json:"score"`
	Rate        float64 `json:"rate"`
	Trials      int     `json:"trials"`
	Bee         int     `json:"bee"`
	Pairs       int     `json:"pairs"`
	Peak        float64 `json:"peak"`
}
type Picker struct {
	Machine     string      `json:"machine"`
	Resident    string      `json:"resident"`
	Choices     []Candidate `json:"choices"`
	Unavailable string      `json:"unavailable"`
}

func Candidates(ctx context.Context, c *config.Config) Picker {
	v := Picker{Machine: c.HardwareName(), Choices: []Candidate{}}
	if !c.HasModel() {
		v.Unavailable = "No local model provider."
		return v
	}
	kind := c.SwitchProfile()
	var props struct {
		Path string `json:"model_path"`
	}
	base := c.Model.BaseURL
	if kind == "" {
		v.Unavailable = "This installation has no reviewed switch profiles."
		return v
	}
	if get(ctx, base+"/props", &props) != nil {
		v.Unavailable = "Model server unavailable."
	}
	dir := filepath.Dir(props.Path)
	if kind == "hp" {
		dir = filepath.Join(os.Getenv("LOCALAPPDATA"), "GhostBench", "bee-v1")
	}
	var rows []Candidate
	if err := json.Unmarshal(catalog, &rows); err != nil {
		v.Unavailable = "Invalid benchmark catalog."
		return v
	}
	for _, row := range rows {
		if row.Machine != kind {
			continue
		}
		p, ok := Find(row.ID)
		if !ok {
			continue
		}
		row.Name = p.Name
		path := filepath.Join(dir, p.File)
		if filepath.IsAbs(path) && !strings.HasPrefix(path, `\\`) {
			info, err := os.Lstat(path)
			row.Installed = err == nil && info.Mode().IsRegular() && info.Size() > 0
			if strings.EqualFold(filepath.Clean(props.Path), path) {
				v.Resident = row.ID
			}
		}
		v.Choices = append(v.Choices, row)
	}
	if v.Unavailable == "" && v.Resident == "" {
		v.Unavailable = "The resident model is outside this installation’s reviewed catalog."
	}
	return v
}

func (p Picker) Target(id, expected string) (Profile, error) {
	if p.Unavailable != "" || expected == "" || expected != p.Resident || id == expected {
		return Profile{}, errors.New("resident model changed or unavailable, refresh first")
	}
	for _, r := range p.Choices {
		if r.ID == id && r.Installed {
			if target, ok := Find(id); ok {
				return target, nil
			}
		}
	}
	return Profile{}, errors.New("model unavailable on this machine")
}
