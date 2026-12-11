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

func TestDesktopConfig(t *testing.T) {
	for _, tc := range []struct {
		mode, dir string
		valid     bool
	}{
		{"off", "", true}, {"preview", filepath.Join(t.TempDir(), "Desktop"), true}, {"auto", "Desktop", false},
		{"auto", filepath.Join(t.TempDir(), "Downloads"), false}, {"invalid", "", false},
	} {
		c := Default()
		c.Desktop.Mode, c.Desktop.Dir = tc.mode, tc.dir
		if (c.validate() == nil) != tc.valid {
			t.Fatal(tc)
		}
	}
}
