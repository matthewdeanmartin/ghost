// Package config loads the ghost's settings from two files.
//
// config.json        committed. thresholds, cadence, model endpoint.
// config.local.json  GITIGNORED. the operator's mail address, state dir.
//
// The split exists because this repository is public (CONTRIBUTING.md). Anything
// identifying the operator goes in the local file and never in git.
package config

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/voice"
	"github.com/matthewdeanmartin/ghost/internal/watch"
)

type HelpSettings struct {
	Mode    string `json:"mode"`
	Enabled bool   `json:"enabled"`
	Model   string `json:"model"`
}

type Config struct {
	// Opt-in is installation specific. A shared config cannot authorize egress.
	Help HelpSettings `json:"-"`

	Machine struct {
		Profile   string `json:"profile"`
		Avatar    string `json:"avatar"`
		ShortName string `json:"short_name"`
		Model     string `json:"model"`
		Docker    *bool  `json:"docker"`
		// Full gives a Linux installation the whole waking: caretaker,
		// letters, garden, rounds and the full site. Without it Linux
		// observes and keeps a diary.
		Full bool `json:"full"`
	} `json:"machine"`

	// Site is how a headless installation is reached. The site itself listens
	// on loopback whatever this says. See deploy/linux/pi/README.md.
	Site struct {
		// URL is the address people type, for links in letters.
		URL string `json:"url"`
		// ProxyUser is the local account of the reverse proxy. Everything it
		// passes on needs the site password.
		ProxyUser string `json:"proxy_user"`
	} `json:"site"`
	// Watch are addresses the site process asks every 20 minutes. The internet and
	// the router are always among them.
	Watch []watch.Target `json:"watch"`

	Books struct {
		Enabled bool   `json:"enabled"`
		Genre   string `json:"genre"`
		Library string `json:"library"`
	} `json:"books"`
	Backup struct {
		Enabled bool   `json:"enabled"`
		Dir     string `json:"dir"`
		Push    bool   `json:"push"`
	} `json:"backup"`
	Desktop struct {
		Preference string `json:"preference"`
		Mode       string `json:"mode"`
		Dir        string `json:"dir"`
	} `json:"desktop"`
	Tidy struct {
		Preference  string `json:"preference"`
		Enabled     bool   `json:"enabled"`
		Dir         string `json:"dir"`
		MinAgeHours int    `json:"min_age_hours"`
		MaxMoves    int    `json:"max_moves"`
	} `json:"tidy"`
	Immich struct {
		Dir           string `json:"dir"`
		URL           string `json:"url"`
		CheckReleases bool   `json:"check_releases"`
	} `json:"immich"`
	// Public settings.
	Model struct {
		DisableRecovery bool    `json:"disable_recovery"`
		BaseURL         string  `json:"base_url"`
		Name            string  `json:"name"`
		MaxTokens       int     `json:"max_tokens"`
		Temp            float64 `json:"temperature"`
		TimeoutS        int     `json:"timeout_seconds"`
		// Voice is the id of the prompt register (internal/voice). Recorded on
		// every waking, so a finding can be traced to the exact words that
		// produced it. Unknown ids are refused, never silently defaulted.
		Voice string `json:"voice"`
	} `json:"model"`
	Reflection struct {
		Enabled       bool `json:"enabled"`
		PromptTokens  int  `json:"prompt_tokens"`
		RecentEntries int  `json:"recent_entries"`
		// Style is "page", one or two sentences about something that happened
		// today, or "full", the charter, digest and diary the ghost was shown
		// until 2026-12-22. Full is kept for comparison.
		Style string `json:"style"`
	} `json:"reflection"`
	// Quiet holds the quiet-time jobs: work the ghost does on a calm day,
	// triggered by NEW DATA rather than by a clock. All opt-in, because they
	// read more of the machine than fault detection needs.
	Quiet struct {
		// Browser lets the ghost read Firefox history. The operator's
		// position: the model is local, in VRAM, with no network, so nothing
		// leaves the machine. The constraint that remains is that this repo is
		// PUBLIC, so history must never reach a commit.
		Browser struct {
			Enabled      bool   `json:"enabled"`
			ProfileDir   string `json:"profile_dir"`
			WindowDays   int    `json:"window_days"`
			BaselineDays int    `json:"baseline_days"`
			TopN         int    `json:"top_n"`
		} `json:"browser"`

		// Inbox arranges loose files topically. It PROPOSES moves and never
		// deletes; see internal/quiet.
		Inbox struct {
			Enabled  bool     `json:"enabled"`
			Dirs     []string `json:"dirs"`
			MinFiles int      `json:"min_files"`
		} `json:"inbox"`

		Idea struct {
			Enabled bool `json:"enabled"`
		} `json:"idea"`
		Suggest struct {
			Enabled      bool `json:"enabled"`
			CooldownDays int  `json:"cooldown_days"`
		} `json:"suggest"`

		// CataloguePath overrides where the candidate list is read from.
		CataloguePath string `json:"catalogue_path"`

		// MaxJobsPerRun caps suggestions per letter. The scarce resource is
		// the reader's attention, not the compute.
		MaxJobsPerRun int `json:"max_jobs_per_run"`
	} `json:"quiet"`
	Schedule struct {
		EveryHours int `json:"every_hours"`

		// MinBatteryPct is the charge below which the ghost declines to run
		// while unplugged. 0 disables the check entirely.
		//
		// This replaced a plain skip_on_battery boolean, which Task Scheduler
		// CAN express but which went too far: the operator travels, and a
		// ghost that goes blind for a whole unplugged trip loses exactly the
		// history its disk-growth sensor needs. A trip is when you most want
		// it watching.
		//
		// Task Scheduler cannot express "only above 40%", so the task now
		// allows battery runs and the ghost makes the call itself.
		MinBatteryPct int `json:"min_battery_pct"`

		// HeartbeatDays is how long the ghost may stay silent before sending
		// one letter purely to prove it is alive. Silence is otherwise
		// ambiguous: a quiet watchdog and a dead one look identical.
		HeartbeatDays int `json:"heartbeat_days"`

		ExecLimitMinutes int `json:"execution_limit_minutes"`
	} `json:"schedule"`
	Thresholds struct {
		// Disk space (operator, 2026-12-10). Low is an amount, not a share:
		// under DiskWarnFreeGB a volume is low whatever its size. Above it,
		// the ghost speaks only when the 30-day median rate fills the volume
		// within DiskFillDays, or once when a day takes DiskJumpGB or more.
		DiskWarnFreeGB     float64 `json:"disk_warn_free_gb"`
		DiskCriticalFreeGB float64 `json:"disk_critical_free_gb"`
		DiskFillDays       float64 `json:"disk_fill_days"`
		DiskJumpGB         float64 `json:"disk_jump_gb"`
	} `json:"thresholds"`

	// Known is for machine facts the ghost would otherwise rediscover as a
	// problem on every single run. A ghost that reports the same unfixable
	// thing every six hours trains the operator to ignore it, which is the
	// same as not running at all.
	Known struct {
		// IgnoreVolumes are drive letters to skip entirely, with a reason.
		// On this laptop D: is dead space left by a Linux repartition that
		// did not work out: it has no recognized filesystem and never will.
		// That is not a fault to report, it is the shape of the disk.
		IgnoreVolumes       map[string]string `json:"ignore_volumes"`
		LenovoIgnoreVolumes map[string]string `json:"lenovo_ignore_volumes"`
	} `json:"known"`

	// Local settings. Never commit values for these.
	// RunbookPath overrides the built-in runbook. The ACTION ALLOWLIST stays
	// compiled in: an edited runbook cannot grant a power.
	RunbookPath string `json:"runbook_path"`

	// Signal is the operator's judgement about what alerting mistakes cost.
	// There is no defensible default, so these stay zero until set and the
	// signal report says so rather than guessing.
	Signal struct {
		CostOfMissedProblem float64 `json:"cost_of_missed_problem"`
		CostOfFalseAlarm    float64 `json:"cost_of_false_alarm"`
	} `json:"signal"`

	Recipient   string `json:"recipient"` // local correspondence address
	DisplayName string `json:"display_name"`
	LabDir      string `json:"lab_dir"`   // where the compose stacks live
	StateDir    string `json:"state_dir"` // $GHOST_STATE

	// Realm is "prod" or "canary". Not configurable from JSON: it is chosen
	// per invocation (see UseCanary), so no config file can quietly make
	// every run a canary or every replay production.
	Realm string `json:"-"`
	// ProdStateDir is the production state dir, kept after UseCanary moves
	// StateDir. Machine-wide things live here whatever the realm: the run
	// lock (one GPU), the TLS certificate, recorded fixtures.
	ProdStateDir string `json:"-"`
}

// Realms. See DESIGN.md, "Production and canary".
const (
	RealmProd   = "prod"
	RealmCanary = "canary"
)

// UseCanary moves every per-ghost path to the canary state dir: database,
// Maildir, diary, buddha_nature.md, logs. A canary is a separate avatar, not
// a filter on production data -- nothing has to remember a WHERE clause.
func (c *Config) UseCanary() {
	c.Realm = RealmCanary
	c.StateDir = c.ProdStateDir + "-canary"
}

// IsCanary reports the realm.
func (c *Config) IsCanary() bool { return c.Realm == RealmCanary }

// LockDir holds the ONE run lock for the machine. Both realms take it: there is
// one GPU and one resident model, and a canary run interleaved with a
// production run would distort both runs' timings and fight over the KV cache.
func (c *Config) LockDir() string { return filepath.Join(c.ProdStateDir, "run") }

// TLSDir holds the admin site's certificate and key (mkcert). Production's,
// shared by the canary site.
func (c *Config) TLSDir() string { return filepath.Join(c.ProdStateDir, "tls") }

func Default() *Config {
	var c Config
	c.Help.Model = "luna"
	c.Help.Mode = "local-first"
	c.Desktop.Mode = "off"
	c.Tidy.MinAgeHours = 24
	c.Tidy.MaxMoves = 200
	c.Immich.URL = "http://127.0.0.1:2283"
	c.Books.Genre = "Science fiction"
	c.Immich.CheckReleases = true
	c.Model.BaseURL = "http://127.0.0.1:18800"
	c.Model.Name = "granite-4.1-3b-Q3_K_S"
	// 768 not 256. ghostbench measured models whose answers were truncated at
	// 256 and scored as wrong -- see models/FINDINGS.md section 5.
	c.Model.MaxTokens = 768
	c.Reflection.Enabled = true
	// S24: a life of about 3,000 tokens (operator, 2026-12-09), plus today.
	// Granite 4.1's 5120 context less 768 out would allow 4352.
	c.Reflection.PromptTokens = 3500
	c.Reflection.RecentEntries = 60
	c.Reflection.Style = "page"
	c.Model.Temp = 0.0
	// 300 since S25: Granite 4.1 generates ~3 tok/s with a long prompt on
	// this machine, so a reply that runs to max_tokens (768) takes ~256 s;
	// at 180 the reflection's retry timed out (canary, 2026-12-10). Two
	// reflection attempts still fit the task's 30-minute limit.
	c.Model.TimeoutS = 300
	c.Model.Voice = voice.Default
	c.Schedule.EveryHours = 6
	c.Schedule.MinBatteryPct = 40
	c.Schedule.HeartbeatDays = 7
	c.Quiet.Browser.WindowDays = 7
	c.Quiet.Browser.BaselineDays = 90
	c.Quiet.Browser.TopN = 10
	c.Quiet.Inbox.MinFiles = 8
	c.Quiet.Suggest.CooldownDays = 30
	c.Quiet.MaxJobsPerRun = 2
	c.Schedule.ExecLimitMinutes = 30
	c.Thresholds.DiskWarnFreeGB = 20
	c.Thresholds.DiskCriticalFreeGB = 5
	c.Thresholds.DiskFillDays = 30
	c.Thresholds.DiskJumpGB = 20
	c.Known.IgnoreVolumes = map[string]string{}
	return &c
}

// Load merges defaults, config.json, config.local.json, then the environment.
// Later sources win. A missing file is not an error; a malformed one is.
func Load(dir string) (*Config, error) {
	c := Default()
	for _, name := range []string{"config.json", "config.local.json"} {
		p := filepath.Join(dir, name)
		b, err := os.ReadFile(p)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("config: %s: %w", name, err)
		}
		// Unmarshal onto the existing struct so absent keys keep their value.
		// Apply each layer independently so old local files still override
		// site defaults. An explicit recipient (including "") wins in a layer.
		var addresses struct {
			Legacy    *string `json:"owner"`
			Recipient *string `json:"recipient"`
		}
		if err := json.Unmarshal(b, &addresses); err != nil {
			return nil, err
		}
		if addresses.Recipient == nil && addresses.Legacy != nil {
			c.Recipient = *addresses.Legacy
		}
		if name == "config.local.json" {
			local := struct {
				Help HelpSettings `json:"ask_for_help"`
			}{c.Help}
			if err := json.Unmarshal(b, &local); err != nil {
				return nil, fmt.Errorf("invalid local help settings")
			}
			c.Help = local.Help
		}
		if err := json.Unmarshal(b, c); err != nil {
			return nil, fmt.Errorf("config: %s: %w", name, err)
		}
	}
	if v := os.Getenv("GHOST_OWNER"); v != "" {
		c.Recipient = v
	}
	if v, ok := os.LookupEnv("GHOST_RECIPIENT"); ok {
		c.Recipient = v
	}
	if v, ok := os.LookupEnv("GHOST_DISPLAY_NAME"); ok {
		c.DisplayName = v
	}
	if strings.ContainsAny(c.DisplayName, "\r\n") || len([]rune(c.DisplayName)) > 80 {
		return nil, fmt.Errorf("config: display_name must fit on one short line")
	}
	if v := os.Getenv("GHOST_STATE"); v != "" {
		c.StateDir = v
	}
	if c.StateDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("config: no state dir and no home: %w", err)
		}
		c.StateDir = filepath.Join(home, ".ghost")
	}
	c.Realm = RealmProd
	c.ProdStateDir = c.StateDir
	if os.Getenv("GHOST_REALM") == RealmCanary {
		c.UseCanary()
	}
	if v := os.Getenv("GHOST_MODEL_URL"); v != "" {
		c.Model.BaseURL = v
	}
	if p := os.Getenv("GHOST_PROFILE"); p != "" {
		c.Machine.Profile = p
	}
	if c.ManagedModel() && c.Known.IgnoreVolumes != nil {
		for k, reason := range c.Known.LenovoIgnoreVolumes {
			if _, override := c.Known.IgnoreVolumes[k]; !override {
				c.Known.IgnoreVolumes[k] = reason
			}
		}
	}
	return c, c.validate()
}

func (c *Config) Profile() string {
	if c.Machine.Profile == "" {
		return "lenovo"
	}
	return c.Machine.Profile
}
func (c *Config) HasModel() bool     { return c.Profile() != "go-only" }
func (c *Config) ManagedModel() bool { return c.Profile() == "lenovo" }
func (c *Config) HasDocker() bool {
	if c.Machine.Docker != nil {
		return *c.Machine.Docker
	}
	return c.Profile() == "lenovo"
}
func (c *Config) UsesSensor(name string) bool {
	switch name {
	case "model_gpu":
		return c.ManagedModel()
	case "docker_state", "docker_cpu", "docker_disk", "docker_desktop", "immich", "immich_release", "calibre_web", "calibre_inventory", "immich_inventory":
		return c.HasDocker()
	}
	return true
}
func (c *Config) validate() error {
	if c.Reflection.Style != "page" && c.Reflection.Style != "full" {
		return fmt.Errorf("reflection.style must be page or full")
	}
	if c.Help.Mode != "local-first" && c.Help.Mode != "hosted-first" {
		return fmt.Errorf("ask_for_help.mode must be local-first or hosted-first")
	}
	if c.Help.Model != "luna" && c.Help.Model != "haiku" {
		return fmt.Errorf("ask_for_help.model must be luna or haiku")
	}
	if err := c.validateAvatar(); err != nil {
		return err
	}
	if c.Site.URL != "" {
		u, err := url.Parse(c.Site.URL)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Path != "/" || u.RawQuery != "" {
			return fmt.Errorf("site.url must look like https://name.local/")
		}
	}
	for _, t := range c.Watch {
		if err := t.Valid(); err != nil {
			return fmt.Errorf("watch: %w", err)
		}
	}
	switch c.Profile() {
	case "lenovo", "local", "go-only":
	default:
		return fmt.Errorf("unknown machine profile %q", c.Profile())
	}
	if c.Books.Enabled && (!filepath.IsAbs(c.Books.Library) || strings.TrimSpace(c.Books.Genre) == "" || len(c.Books.Genre) > 120 || strings.ContainsAny(c.Books.Genre, "\r\n")) {
		return fmt.Errorf("config: enabled books need an absolute library folder and a single genre")
	}
	if c.Backup.Enabled && !filepath.IsAbs(c.Backup.Dir) {
		return fmt.Errorf("config: backup.dir must be absolute")
	}
	switch c.Desktop.Mode {
	case "off", "preview", "review", "auto":
	default:
		return fmt.Errorf("config: desktop.mode must be off, preview, review or auto")
	}
	if c.Desktop.Mode != "off" || c.Desktop.Dir != "" {
		if !filepath.IsAbs(c.Desktop.Dir) || !strings.EqualFold(filepath.Base(c.Desktop.Dir), "Desktop") {
			return fmt.Errorf("config: desktop.dir must be an absolute Desktop folder")
		}
	}
	if c.Tidy.MinAgeHours < 1 || c.Tidy.MaxMoves < 1 {
		return fmt.Errorf("config: tidy limits must be positive")
	}
	if c.Tidy.Enabled || c.Tidy.Dir != "" {
		if !filepath.IsAbs(c.Tidy.Dir) || !strings.EqualFold(filepath.Base(c.Tidy.Dir), "Downloads") {
			return fmt.Errorf("config: tidy.dir must be an absolute Downloads folder")
		}
	}
	if c.Immich.Dir != "" && !filepath.IsAbs(c.Immich.Dir) {
		return fmt.Errorf("config: immich.dir must be absolute")
	}
	endpoint, err := url.Parse(c.Immich.URL)
	if err != nil || endpoint.Scheme != "http" || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" || endpoint.Path != "" {
		return fmt.Errorf("config: invalid immich.url")
	}
	host, port, err := net.SplitHostPort(endpoint.Host)
	if err != nil || port == "" || (host != "127.0.0.1" && host != "localhost") {
		return fmt.Errorf("config: immich.url must be loopback with a port")
	}
	// Safety rule #3 of CONTRIBUTING.md, checked rather than trusted. A model endpoint
	// on a non-loopback host would mean prompts (which contain machine details)
	// crossing a network the operator may not control.
	if c.Reflection.Enabled && (c.Reflection.PromptTokens <= 0 || c.Reflection.RecentEntries < 0 || c.Model.MaxTokens <= 0) {
		return fmt.Errorf("config: invalid reflection budget, recall window or output reserve")
	}
	u := c.Model.BaseURL
	if !strings.HasPrefix(u, "http://127.0.0.1") && !strings.HasPrefix(u, "http://localhost") {
		return fmt.Errorf("config: model base_url must be loopback, got %q", u)
	}
	if c.Thresholds.DiskCriticalFreeGB >= c.Thresholds.DiskWarnFreeGB {
		return fmt.Errorf("config: disk_critical_free_gb (%.1f) must be below disk_warn_free_gb (%.1f)",
			c.Thresholds.DiskCriticalFreeGB, c.Thresholds.DiskWarnFreeGB)
	}
	if c.Thresholds.DiskFillDays < 7 || c.Thresholds.DiskJumpGB <= 0 {
		return fmt.Errorf("config: disk_fill_days must be 7 or more and disk_jump_gb above 0")
	}
	return nil
}

// VolumeIgnored reports whether a mount is a known non-issue, and why.
func (c *Config) VolumeIgnored(mount string) (string, bool) {
	if c.Known.IgnoreVolumes == nil {
		return "", false
	}
	// Accept "D:", "D", "d:" -- the operator should not have to guess the form.
	for _, k := range []string{mount, strings.TrimSuffix(mount, ":"),
		strings.ToUpper(mount), strings.ToUpper(mount) + ":"} {
		if why, ok := c.Known.IgnoreVolumes[k]; ok {
			return why, true
		}
	}
	return "", false
}

func (c *Config) DBPath() string      { return filepath.Join(c.StateDir, "ghost.db") }
func (c *Config) MaildirPath() string { return filepath.Join(c.StateDir, "mail") }

// InboxPath is the ghost's own Maildir: what the correspondent writes to it (S46, S33).
func (c *Config) InboxPath() string { return filepath.Join(c.StateDir, "inbox") }
func (c *Config) RunDir() string    { return filepath.Join(c.StateDir, "run") }

func (c *Config) RenderCharter(raw string) string {
	name := c.Correspondent()
	return strings.NewReplacer("{{DISPLAY_NAME}}", name, "{{OWNER_HANDLE}}", name,
		"{{AVATAR}}", c.Avatar(), "{{SHORT_NAME}}", c.ShortName(), "{{MACHINE_NAME}}", c.Avatar(),
		"{{MACHINE_MODEL}}", c.HardwareName(), "{{MODEL_NAME}}", c.Model.Name).Replace(raw)
}

func (c *Config) Correspondent() string {
	if name := strings.TrimSpace(c.DisplayName); name != "" {
		return name
	}
	if !c.ManagedModel() {
		return "the person using this computer"
	}
	return "the person using this laptop"
}

// CataloguePath locates the home-lab candidate catalogue.
//
// Config first so the operator can point at their own list, then the repo copy
// beside the binary. Not a compiled-in default: the catalogue is data that
// should be editable without a rebuild.
func (c *Config) CataloguePath() string {
	if c.Quiet.CataloguePath != "" {
		return c.Quiet.CataloguePath
	}
	return filepath.Join("spec", "catalogue.json")
}

// DiaryPath is days.md: what has happened to this ghost, append-only.
//
// Lives in the STATE dir, never in the repo. It accumulates specifics about a
// real machine and a real household, and this repository is public.
func (c *Config) DiaryPath() string {
	return filepath.Join(c.StateDir, "days.md")
}

// BuddhaPath is buddha_nature.md: the ghost's self, as prose.
//
// Also state-dir only. The repo carries a template with placeholders; the live
// copy is gitignored because it names the machine and its household.
func (c *Config) BuddhaPath() string {
	return filepath.Join(c.StateDir, "buddha_nature.md")
}
