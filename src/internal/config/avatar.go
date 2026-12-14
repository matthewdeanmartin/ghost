package config

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode"
)

// Avatar identifies this installation to people. Never derive it from a
// hostname or use it as a path, account, task identifier or trust credential.
func (c *Config) Avatar() string {
	if c.Machine.Avatar != "" {
		return c.Machine.Avatar
	}
	if c.ManagedModel() {
		return "Lenovo Ghost"
	}
	return "Ghost"
}

func (c *Config) ShortName() string {
	if c.Machine.ShortName != "" {
		return c.Machine.ShortName
	}
	if c.Machine.Avatar == "" {
		return "Ghost"
	}
	return c.Avatar()
}

func (c *Config) HardwareName() string {
	if c.Machine.Model != "" {
		return c.Machine.Model
	}
	if c.ManagedModel() {
		return "ThinkPad X1 Extreme"
	}
	return "computer"
}

// SwitchProfile selects reviewed local launch settings. The launcher also
// verifies the live process, endpoint and files before it can stop anything.
func (c *Config) SwitchProfile() string {
	if !c.HasModel() || c.Model.BaseURL != "http://127.0.0.1:18800" {
		return ""
	}
	if c.ManagedModel() && c.HardwareName() == "ThinkPad X1 Extreme" {
		return "lenovo"
	}
	if c.Profile() == "local" && c.HardwareName() == "HP Pro Mini 400 G9" {
		return "hp"
	}
	return ""
}

func (c *Config) validateAvatar() error {
	for _, field := range []struct {
		name, value string
		limit       int
	}{
		{"avatar", c.Machine.Avatar, 48}, {"short_name", c.Machine.ShortName, 20}, {"model", c.Machine.Model, 80},
	} {
		s := field.value
		if s == "" {
			continue
		}
		valid := strings.TrimSpace(s) == s && len([]rune(s)) <= field.limit
		for _, r := range s {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(" .-_()'", r) {
				valid = false
			}
		}
		if !valid {
			return fmt.Errorf("machine.%s must be a short single-line label (up to %d characters)", field.name, field.limit)
		}
	}
	return nil
}

// Only continuing conversations carry the avatar. The worker charter and
// the frozen benchmarks are independent of the local machine.
func (c *Config) AvatarPrompt(prompt string) string {
	if !c.ManagedModel() {
		prompt = strings.ReplaceAll(prompt, "the laptop", "the computer")
	}
	if c.ShortName() == "Ghost" {
		return prompt
	}
	return strings.Replace(prompt, "You are Ghost", "You are "+c.ShortName()+", this computer's Ghost", 1)
}

func (c *Config) AvatarSender() string {
	if c.Avatar() == "Lenovo Ghost" && c.Machine.Avatar == "" {
		return "Ghost <ghost@localhost>"
	}
	return (&mail.Address{Name: c.Avatar(), Address: "ghost@localhost"}).String()
}
