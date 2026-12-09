package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/config"
)

// chooseRealm decides whether a run is the production ghost or a canary.
//
//	scheduled (`ghost run`)        production   (the Ghost task)
//	`ghost run --once`             canary       development and smoke runs
//	`ghost run --once --prod`      production   the operator asking for a real look
//	`ghost run --fixtures NAME`    canary       ALWAYS; --prod is refused
//	GHOST_REALM=canary             canary       --prod is refused
//
// The asymmetry is deliberate. Mistaking production for a canary loses one
// run from the record; mistaking a canary for production writes a fabricated
// observation into the record, the diary and the operator's inbox.
func chooseRealm(once, prod, canary, replay, envCanary bool) (string, error) {
	switch {
	case prod && canary:
		return "", errors.New("--prod and --canary together: pick one")
	case replay && prod:
		return "", errors.New("a fixture replay is never production: it would put a recording into the real record as if it had just been observed")
	case envCanary && prod:
		return "", errors.New("GHOST_REALM=canary is set, which contradicts --prod")
	case replay, canary, envCanary:
		return config.RealmCanary, nil
	case prod:
		return config.RealmProd, nil
	case once:
		return config.RealmCanary, nil
	}
	return config.RealmProd, nil
}

// ensureCanary creates the canary's state dir and gives it its own self.
//
// The canary does NOT get a copy of production's buddha_nature.md: that file
// names a real machine and household, and the canary is a test avatar whose
// diary is thrown away freely. It gets the repository template, filled in as
// what it is. Reflection still exercises the full path with a real charter.
func ensureCanary(cfg *config.Config) error {
	if err := os.MkdirAll(cfg.StateDir, 0o700); err != nil {
		return err
	}
	if _, err := os.Stat(cfg.BuddhaPath()); err == nil {
		return nil
	}
	tpl, err := os.ReadFile(filepath.Join(configDir(), "BUDDHA_NATURE.template.md"))
	if err != nil {
		// No template beside the binary: reflection will report the missing
		// charter and fall back to a Go record, which is honest. Not fatal.
		return nil
	}
	self := strings.NewReplacer(
		"{{MACHINE_NAME}}", "the canary",
		"{{MACHINE_MODEL}}", "test avatar of this laptop's ghost",
		"{{OWNER_HANDLE}}", "the operator",
		"{{MODEL_NAME}}", cfg.Model.Name,
	).Replace(string(tpl))
	self = "<!-- CANARY. Seeded by ghost from the repository template. This avatar's\n" +
		"     record, mail and diary are disposable and never reach production. -->\n" + self
	if err := os.WriteFile(cfg.BuddhaPath(), []byte(self), 0o600); err != nil {
		return fmt.Errorf("seed canary charter: %w", err)
	}
	return nil
}
