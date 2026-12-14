package features

import "github.com/matthewdeanmartin/ghost/internal/config"

// Admin describes installed providers. These are read-only capabilities,
// separate from operator preferences stored by Set. The platform dispatcher
// selects observation mode independently of the machine profile.
func Admin(c *config.Config, observation bool) []Flag {
	full := !observation
	docker := full && c.HasDocker()
	return []Flag{
		{ID: "writes", Enabled: full},
		{ID: "model", Enabled: c.HasModel()},
		{ID: "chat", Enabled: full && c.HasModel()},
		{ID: "mail", Enabled: full},
		{ID: "automation", Enabled: full},
		{ID: "files", Enabled: full},
		{ID: "books", Enabled: full},
		{ID: "tasks", Enabled: full},
		{ID: "hardware", Enabled: full},
		{ID: "docker", Enabled: docker},
		{ID: "immich", Enabled: docker && c.Immich.Dir != ""},
	}
}
