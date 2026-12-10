package config

import (
	"path/filepath"
	"testing"
)

func TestTidyConfig(t *testing.T) {
	for _, dir := range []string{"", "Downloads", filepath.Join(t.TempDir(), "Desktop")} {
		c := Default()
		c.Tidy.Enabled = true
		c.Tidy.Dir = dir
		if c.validate() == nil {
			t.Fatal(dir)
		}
	}
}
