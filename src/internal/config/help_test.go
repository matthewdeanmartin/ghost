package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHelpLocalOptIn(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		if e := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("config.json", `{"ask_for_help":{"enabled":true,"model":"haiku"}}`)
	c, e := Load(dir)
	if e != nil || c.Help.Enabled || c.Help.Model != "luna" {
		t.Fatal("shared opt-in", e)
	}
	write("config.local.json", `{"ask_for_help":{"enabled":true,"model":"haiku"}}`)
	c, e = Load(dir)
	if e != nil || !c.Help.Enabled || c.Help.Model != "haiku" {
		t.Fatal("local choice", e)
	}
	write("config.local.json", `{"ask_for_help":{"enabled":true,"model":"sol"}}`)
	if _, e = Load(dir); e == nil {
		t.Fatal("Sol is a benchmark control")
	}
}
