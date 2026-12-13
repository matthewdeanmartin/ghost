package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAvatarIsolation(t *testing.T) {
	t.Setenv("GHOST_PROFILE", "")
	dir := t.TempDir()
	data, err := os.ReadFile("../../../config.json")
	if err != nil {
		t.Fatal(err)
	}
	save := func(file, data string) {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	save("config.json", string(data))
	laptop, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if laptop.Avatar() != "Lenovo Ghost" || laptop.ShortName() != "Ghost" || laptop.Known.IgnoreVolumes["D:"] == "" || laptop.AvatarSender() != "Ghost <ghost@localhost>" {
		t.Fatal("laptop defaults changed")
	}
	save("config.local.json", `{"machine":{"profile":"local","avatar":"B-G9","model":"HP Pro Mini"},"known":{"ignore_volumes":{"Z:":"test"}}}`)
	hp, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if hp.ManagedModel() || hp.HasDocker() || hp.Known.IgnoreVolumes["D:"] != "" || hp.Known.IgnoreVolumes["Z:"] != "test" {
		t.Fatal("wrong machine policy")
	}
	if got := hp.RenderCharter("{{AVATAR}} {{SHORT_NAME}} {{MACHINE_MODEL}}"); got != "B-G9 B-G9 HP Pro Mini" {
		t.Fatal(got)
	}
	if got := hp.AvatarPrompt("You are Ghost on the laptop"); got != "You are B-G9, this computer's Ghost on the computer" {
		t.Fatal(got)
	}
	save("config.local.json", `{"machine":{"avatar":"bad\nlabel"}}`)
	if _, err := Load(dir); err == nil {
		t.Fatal("accepted multiline avatar")
	}
}
