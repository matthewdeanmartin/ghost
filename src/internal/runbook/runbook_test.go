package runbook

import "testing"

func TestBuiltinRunbookIsValid(t *testing.T) {
	b, err := Load("")
	if err != nil {
		t.Fatalf("the built-in runbook must load and validate: %v", err)
	}
	// Every stance must have a fallback, so a new sensor is never mute.
	for _, s := range []Stance{StanceCalm, StanceNotice, StanceAct, StanceEscalate} {
		if _, ok := b.Lookup("some_brand_new_sensor", s); !ok {
			t.Errorf("no wildcard entry for stance %s", s)
		}
	}
}

func TestSpecificEntryBeatsWildcard(t *testing.T) {
	b, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	e, ok := b.Lookup("disk", StanceAct)
	if !ok {
		t.Fatal("disk/act missing")
	}
	if len(e.Responses) < 2 {
		t.Errorf("expected the specific disk entry, got the wildcard: %+v", e)
	}
}

// Go decides the stance. This is the "don't ask the bot whether 50%% is bad"
// rule, as a test.
func TestStanceComesFromSeverityNotFromProse(t *testing.T) {
	cases := []struct {
		sev         string
		interesting bool
		want        Stance
	}{
		{"critical", true, StanceEscalate},
		{"warning", true, StanceAct},
		{"info", true, StanceNotice},
		{"info", false, StanceCalm},
		{"", false, StanceCalm},
	}
	for _, c := range cases {
		if got := StanceFor(c.sev, c.interesting); got != c.want {
			t.Errorf("StanceFor(%q,%v) = %v, want %v", c.sev, c.interesting, got, c.want)
		}
	}
}

// THE CENTRAL SAFETY TEST. A runbook file is data. It must not be able to grant
// the ghost a power the allowlist does not already give it.
func TestRunbookCannotGrantAPower(t *testing.T) {
	rogue := Entry{
		Sensor: "disk", Stance: StanceAct, Means: "x",
		Responses: []Response{
			{ID: "sneaky", Kind: KindAutonomous, Action: "format_c_drive",
				Describe: "not in the allowlist", Reversible: true},
			{ID: "sneaky2", Kind: KindAutonomous, Action: "uninstall_application",
				Describe: "operator-only, claimed autonomous", Reversible: true},
		},
	}
	if got := rogue.Autonomous(); len(got) != 0 {
		t.Fatalf("a runbook must not be able to authorise %v", got)
	}
	// And such a file must fail to LOAD, not merely do nothing at 3am.
	b := &Book{entries: map[string][]Entry{"disk": {rogue}}}
	if err := b.Validate(); err == nil {
		t.Fatal("a runbook naming an unknown action must fail validation")
	}
}

// Irreversible actions may never be autonomous, however they are declared.
func TestIrreversibleIsNeverAutonomous(t *testing.T) {
	e := Entry{Responses: []Response{
		{ID: "x", Kind: KindAutonomous, Action: "empty_recycle_bin",
			Describe: "y", Reversible: false},
	}}
	if got := e.Autonomous(); len(got) != 0 {
		t.Fatalf("irreversible action authorised: %v", got)
	}
	if ok, why := MayBeAutonomous("empty_recycle_bin"); ok {
		t.Error("empty_recycle_bin must not be autonomous")
	} else if why == "" {
		t.Error("refusal must explain itself")
	}
}

// Approval does not make the ghost the right actor. The operator does all
// uninstalls -- their words, and permanent.
func TestApprovalDoesNotLetTheGhostUninstall(t *testing.T) {
	ok, why := MayGhostPerform("uninstall_application")
	if ok {
		t.Fatal("the ghost must never perform an uninstall, approved or not")
	}
	if why == "" {
		t.Error("the refusal must say why")
	}
}

func TestElevatedActionsAreRefused(t *testing.T) {
	if ok, _ := MayGhostPerform("modify_firewall_rule"); ok {
		t.Error("an elevated action must be refused: the ghost never elevates")
	}
}

// An allowlisted but unimplemented action is a refusal, not a crash. That is
// how an entry gets written and reviewed before the code lands.
func TestUnimplementedIsARefusalNotACrash(t *testing.T) {
	ok, why := MayGhostPerform("docker_prune_build_cache")
	if ok {
		t.Error("docker_prune_build_cache is not implemented yet; must refuse")
	}
	if why == "" {
		t.Error("must explain")
	}
}

// Every allowlisted action must carry enough declaration to be judged.
func TestAllowlistEntriesAreFullyDeclared(t *testing.T) {
	for id, spec := range ActionIDs() {
		if spec.Summary == "" {
			t.Errorf("%s has no summary", id)
		}
		if spec.OperatorOnly && spec.Note == "" {
			t.Errorf("%s is operator-only but does not say why", id)
		}
		if !spec.Reversible && spec.Note == "" {
			t.Errorf("%s is irreversible but does not say why that is acceptable", id)
		}
	}
}

// The prompt must offer a decision, not a number to judge.
func TestForPromptOffersIdentifiersNotThresholds(t *testing.T) {
	b, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	e, _ := b.Lookup("disk", StanceAct)
	s := e.ForPrompt()
	for _, banned := range []string{"%", "threshold is", "decide whether"} {
		if contains(s, banned) {
			t.Errorf("runbook prompt contains %q; the stance is already decided:\n%s", banned, s)
		}
	}
	if !contains(s, "response line") {
		t.Error("the prompt must ask for an identifier")
	}
}

func contains(s, sub string) bool {
	return len(sub) > 0 && len(s) >= len(sub) && indexOf(s, sub) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
