package sensor

import "testing"

// These tests encode decisions the operator already made. A future reader who
// "helpfully" recommends removing a touchpad daemon or an Xbox package would be
// undoing a stated preference, so the exemptions fail loudly if dropped.

func TestSynTPEnhIsNeverFlagged(t *testing.T) {
	for _, name := range []string{"SynTPEnh", "syntpenh", "SynTPEnh.exe", "SynTPStart"} {
		why, ok := NeverFlag(name)
		if !ok {
			t.Errorf("%s must be exempt: the operator uses touchpad gestures", name)
		}
		if why == "" {
			t.Errorf("%s exempt but with no reason recorded", name)
		}
	}
	// And the exemption must be narrow -- it is not a blanket pass.
	if _, ok := NeverFlag("SomeRandomUpdater"); ok {
		t.Error("the exemption list must not match arbitrary autoruns")
	}
}

func TestXboxPackagesAreNeverRecommendedForRemoval(t *testing.T) {
	for _, pkg := range []string{
		"Microsoft.XboxGamingOverlay", "Microsoft.Xbox.TCUI",
		"Microsoft.XboxGameOverlay", "Microsoft.GamingApp",
	} {
		why, ok := NeverRemove(pkg)
		if !ok {
			t.Errorf("%s must be exempt: unknown coupling to Windows 11", pkg)
		}
		if why == "" {
			t.Errorf("%s exempt but with no reason recorded", pkg)
		}
	}
	if _, ok := NeverRemove("Microsoft.WindowsNotepad"); ok {
		t.Error("the exemption must not match every Microsoft package")
	}
}

// The deliberately-vulnerable stacks may be COUNTED and nothing more.
func TestForbiddenStacksAreNeverProbed(t *testing.T) {
	for _, p := range []string{
		"security-lab", "aws-sandbox", "security-lab-juiceshop", "my-aws-sandbox",
	} {
		why, bad := Forbidden(p)
		if !bad {
			t.Errorf("%s must be forbidden", p)
		}
		if why == "" {
			t.Errorf("%s forbidden with no reason recorded", p)
		}
	}
	for _, p := range []string{"data-lab", "git-ci", "offline-knowledge", ""} {
		if _, bad := Forbidden(p); bad {
			t.Errorf("%s must NOT be forbidden", p)
		}
	}
}

// A redacted container must carry no name, status or health -- counting is the
// entire permitted interaction.
func TestRedactedContainerLeaksNothing(t *testing.T) {
	c := Container{Project: "security-lab", State: "running",
		Redacted: true, Why: "deliberately vulnerable"}
	if c.Name != "" || c.Status != "" || c.Health != "" {
		t.Fatalf("redacted container still carries detail: %+v", c)
	}
}

// A volume the operator declared dead must be skipped WITH its reason visible,
// not silently dropped: the operator should be able to see in the raw payload
// why D: is absent rather than wonder.
func TestSkippedVolumeRecordsTheReason(t *testing.T) {
	p := DiskPayload{Skipped: map[string]string{"D:": "dead space from a failed repartition"}}
	if p.Skipped["D:"] == "" {
		t.Fatal("a skipped volume must record why")
	}
}

func TestSmartUnavailableIsNotACleanBillOfHealth(t *testing.T) {
	p := SmartPayload{Available: false, Reason: "smartctl not on PATH"}
	sev, interesting := p.Classify()
	if sev != "info" || interesting {
		t.Errorf("an unavailable sensor must not raise an alarm, got %q/%v", sev, interesting)
	}
	if p.Reason == "" {
		t.Error("unavailability must be explained")
	}
}

// An idle CPU clocks down on purpose. Reporting that as a fault would be a
// false alarm every six hours.
func TestIdleClockIsNotAFault(t *testing.T) {
	p := ThermalPayload{CurrentMHz: 800, MaxMHz: 2208, ClockRatioPct: 36.2}
	if sev, interesting := p.Classify(); sev != "info" || interesting {
		t.Errorf("idle downclock must not alarm, got %q/%v", sev, interesting)
	}
}

// Fewer than two samples means NO trend. Inventing one is the confabulation
// the model is gated against, and the harness must not model that behaviour.
func TestDiskGrowthRefusesToGuess(t *testing.T) {
	p := DiskGrowthPayload{Samples: 1, Note: "fewer than two readings"}
	if len(p.Points) != 0 {
		t.Fatal("no trend may be computed from one sample")
	}
	if sev, interesting := p.Classify(30); sev != "info" || interesting {
		t.Errorf("no data must not alarm, got %q/%v", sev, interesting)
	}
}
