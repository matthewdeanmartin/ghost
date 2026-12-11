package runbook

// The action allowlist.
//
// THIS LIST IS THE GHOST'S ENTIRE REPERTOIRE. An identifier not here cannot be
// performed, no matter what a runbook file says, what the model picks, or what
// the operator approves. That ordering is deliberate: the runbook is data and
// may be edited; approval is a human decision and may be mistaken; the
// allowlist is code and is reviewed.
//
// Adding an entry here is a security decision, not configuration. Every entry
// must be:
//
//   - REVERSIBLE if it is ever to be autonomous,
//   - performable UNELEVATED (CONTRIBUTING.md safety rule #2),
//   - implemented with literal arguments only (constraint #1),
//   - not an application uninstall (constraint #4 -- the operator does those).
var allowlist = map[string]ActionSpec{
	// --- autonomous candidates: safe, reversible, unelevated
	"empty_recycle_bin": {
		Summary:     "move the contents of the recycle bin to permanent deletion",
		Reversible:  false, // NOT reversible: see the note below
		Elevated:    false,
		Implemented: false,
		Note: "The operator named this as an example of a 'safe autonomous thing'. " +
			"It is listed here but marked NOT reversible, because emptying the bin " +
			"destroys the one copy of a file the user already decided to delete and " +
			"then kept. That makes it ineligible for autonomy under this package's " +
			"own rule, so it is a propose-only action until the operator says " +
			"otherwise. Disagreeing with the operator's example is the point of " +
			"having the rule in code.",
	},
	"clear_temp_older_than_30d": {
		Summary:     "delete files in the user temp directory last modified over 30 days ago",
		Reversible:  false,
		Elevated:    false,
		Implemented: false,
		Note: "Irreversible, so propose-only. Scoped to the USER temp directory; " +
			"never the system one, which needs elevation.",
	},
	"docker_prune_build_cache": {
		Summary:     "remove docker build cache (docker builder prune)",
		Reversible:  true, // rebuilding is slower, not impossible
		Elevated:    false,
		Implemented: false,
		Note: "Genuinely reversible in the sense that matters: nothing is lost " +
			"except time on the next build. A strong autonomous candidate once " +
			"implemented, because build cache is pure derived data.",
	},

	// --- propose-only
	"suggest_winget_upgrades": {
		Summary:     "list packages with available upgrades for the operator to run",
		Reversible:  true,
		Elevated:    false,
		Implemented: true,
		Note:        "Produces TEXT. The operator runs the upgrades.",
	},
	"suggest_reboot": {
		Summary:     "tell the operator a reboot is pending and why",
		Reversible:  true,
		Elevated:    false,
		Implemented: true,
	},

	// --- the ghost's own files, on approval (S19)
	"amend_charter": {
		Summary:     "add one sentence the operator approved to buddha_nature.md",
		Reversible:  true, // the old text is kept in the proposal, and it is the operator's file
		Elevated:    false,
		Implemented: true,
		Note: "Proposed by the weekly reckoning, applied by Go on the next wake-up " +
			"after approval, word for word. Refused if the charter changed since " +
			"the proposal, so a hand edit is never overwritten. The ghost never " +
			"rewrites its own charter: it may only ask to add to it.",
	},
	// --- the machine's own programs, on approval (S26)
	"tidy_desktop": {Summary: "file older loose Desktop files in topic folders", Reversible: true, Implemented: true,
		Note: "Automatic mode follows two daily previews. Shortcuts, recent files and returned paths stay put. Each move is journaled for undo."},
	"tidy_downloads": {Summary: "move loose files in Downloads into topic folders, inside Downloads only", Reversible: true, Implemented: true,
		Note: "Autonomous by the operator's decision (2026-12-10): 'the bot literally can't f*k it up because I can search folders'. Never leaves Downloads, never overwrites, never deletes, at most three folders deep, every move recorded and undoable with 'ghost tidy undo --run'.",
	},
	"restart_docker_desktop": {
		Summary:     "quit Docker Desktop, stop its Linux VM and start it again",
		Reversible:  true,
		Elevated:    false,
		Implemented: true,
		Note: "Autonomous by the operator's decision (2026-12-10): 'let ghost decide a docker " +
			"reboot is needed ... at worst, the bot always reboots'. Done in the wake-up that finds " +
			"Docker Desktop running and its engine gone, at most every 12 hours: taskkill on its " +
			"own processes, wsl --terminate docker-desktop (no other distro), then start it.",
	},
	"restart_immich": {
		Summary: "bring Immich's containers back up (docker compose up -d in its folder)", Reversible: true, Implemented: true,
		Note: "Proposed when Immich is down, partly down, unhealthy or not answering; run by Go on the next wake-up after approval. Literal arguments; the folder comes from config and is checked to be inside lab_dir and to hold docker-compose.yml. Refused when memory commit is at 80% or more.",
	},
	"restart_calibre_web": {
		Summary: "recreate the local Calibre-Web service using its installed image", Reversible: true, Implemented: true,
		Note: "Requires owner approval, a fresh service reading and available memory. The library and configuration are mounted independently.",
	},
	"start_docker": {
		Summary:     "start Docker Desktop",
		Reversible:  true, // the operator quits it from the tray
		Elevated:    false,
		Implemented: true,
		Note: "The operator: 'docker not running should have a runbook. Start " +
			"docker desktop!' Proposed when the engine does not answer, started " +
			"by Go on the next wake-up after approval: one literal path, no " +
			"arguments. Refused if memory commit is already high, because Docker " +
			"Desktop with WSL takes gigabytes on a laptop whose commit limit has " +
			"been exhausted once (2026-12-09).",
	},
	// --- operator only, permanently
	"uninstall_application": {
		Summary:      "remove an installed application",
		Reversible:   false,
		Elevated:     true,
		OperatorOnly: true,
		Implemented:  false,
		Note: "PERMANENTLY operator-only. The operator stated: 'I'll do the " +
			"uninstalls tho myself, just to be clear.' The ghost may recommend " +
			"in words and must refuse to perform this even when approved.",
	},
	"modify_firewall_rule": {
		Summary:      "add or remove a firewall rule",
		Reversible:   true,
		Elevated:     true,
		OperatorOnly: true,
		Implemented:  false,
		Note:         "Needs elevation, and opens or closes a network path. Never the ghost's.",
	},

	// --- the other 99%: suggestions, not repairs
	"suggest_lab_addition": {
		Summary:     "propose a container or service worth adding to the home lab",
		Reversible:  true,
		Elevated:    false,
		Implemented: true,
		Note: "A say/propose action for a calm day. The ghost's value on the 99% " +
			"of days when nothing is wrong is noticing what the machine could be " +
			"doing and is not.",
	},
	"suggest_lab_use": {
		Summary:     "propose a use for a service already installed but idle",
		Reversible:  true,
		Elevated:    false,
		Implemented: true,
	},
}

// ActionSpec describes one allowlisted action.
type ActionSpec struct {
	Summary      string
	Reversible   bool
	Elevated     bool
	OperatorOnly bool
	// Implemented is whether a Go function actually exists for it. An action
	// may be allowlisted and unimplemented: that is how a runbook entry gets
	// written and reviewed before the code lands. Executing an unimplemented
	// action is a refusal, not a crash.
	Implemented bool
	Note        string
}

// Allowed reports whether an identifier is in the allowlist. The empty string
// is allowed because a say-only response has no action.
func Allowed(id string) bool {
	if id == "" {
		return true
	}
	_, ok := allowlist[id]
	return ok
}

// Spec returns the action's declaration.
func Spec(id string) (ActionSpec, bool) {
	s, ok := allowlist[id]
	return s, ok
}

// MayGhostPerform is the final gate before anything happens.
//
// Called even AFTER an approval exists. An approval says the operator wants the
// outcome; it does not say the ghost is the right thing to do it. Approving
// "uninstall Foo" means "yes, worth doing", and the uninstall is still the
// operator's to run.
func MayGhostPerform(id string) (bool, string) {
	s, ok := allowlist[id]
	if !ok {
		return false, "action " + id + " is not in the allowlist"
	}
	if s.OperatorOnly {
		return false, "action " + id + " is permanently operator-only: " + s.Note
	}
	if s.Elevated {
		return false, "action " + id + " needs elevation; the ghost never elevates"
	}
	if !s.Implemented {
		return false, "action " + id + " is allowlisted but not implemented yet"
	}
	return true, ""
}

// MayBeAutonomous is stricter again: reversible, not operator-only, not
// elevated, implemented.
func MayBeAutonomous(id string) (bool, string) {
	if ok, why := MayGhostPerform(id); !ok {
		return false, why
	}
	s := allowlist[id]
	if !s.Reversible {
		return false, "action " + id + " is not reversible, so it may never be autonomous"
	}
	return true, ""
}

// ActionIDs lists the allowlist, for `ghost runbook check`.
func ActionIDs() map[string]ActionSpec {
	out := make(map[string]ActionSpec, len(allowlist))
	for k, v := range allowlist {
		out[k] = v
	}
	return out
}
