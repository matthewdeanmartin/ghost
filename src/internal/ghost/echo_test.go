package ghost

import "testing"

const sysP = `You are the ghost of this laptop: a quiet, careful observer.

You are given measurements that have ALREADY been calculated. Do not do
arithmetic. Do not invent numbers, drive letters, or facts that are not in the
data you were given. If the data does not support a conclusion, say so.`

// The exact failure observed on a live run: one true sentence, then the system
// prompt. The grammar truncated it at 180 chars, which made it look like a
// grammar bug rather than a model drift.
func TestCatchesTheObservedEcho(t *testing.T) {
	body := "55 packages have upgrades available. Do not do arithmetic. Do not invent " +
		"numbers, drive letters, or facts that are not in the data you were given. If the data does not support a"
	run, bad := echoesPrompt(body, sysP, "sensor: winget_outdated")
	if !bad {
		t.Fatal("the observed echo must be detected")
	}
	if len(run) < minEchoRun {
		t.Errorf("run too short to be the real overlap: %d", len(run))
	}
}

// A true finding legitimately shares short phrases with the prompt it answers.
// A validator that rejected those would reject every correct answer, which is
// the same class of error as a grader that is too strict.
func TestDoesNotRejectHonestFindings(t *testing.T) {
	user := "sensor: disk\n  C: is LOW: only 9.2% free (42.6 GB free of 463.0 GB)\n" +
		"  Threshold: below 15% FREE is a warning, below 7% FREE is critical.\n"
	for _, body := range []string{
		"C: has only 9.2% free space, which is below the 15% warning threshold.",
		"A reboot is pending, signalled by a pending file rename.",
		"14 update entries were read-only and not applied.",
		"compose files show recent modifications that may not match what is running.",
		"Every volume is above the warning threshold.",
	} {
		if run, bad := echoesPrompt(body, sysP, user); bad {
			t.Errorf("false positive on an honest finding %q (matched %q)", body, run)
		}
	}
}

func TestShortAnswersAreNotEchoes(t *testing.T) {
	if _, bad := echoesPrompt("Disk is fine.", sysP, "x"); bad {
		t.Error("a short answer cannot be an echo")
	}
}

// The degenerate loop a hotter sample produced after echo detection pushed it
// up the temperature ladder. Fixing one failure mode exposed the next.
func TestCatchesTheObservedRepetition(t *testing.T) {
	body := "Winget reports that 55 packages have upgrades available. No specific " +
		"packages are listed in the data provided. No action is required. " +
		"No action is required. No action is required."
	dup, bad := repeatsItself(body)
	if !bad {
		t.Fatal("the observed repetition loop must be detected")
	}
	if dup == "" {
		t.Error("the repeated phrase should be reported for the log")
	}
}

func TestNormalProseIsNotRepetition(t *testing.T) {
	for _, body := range []string{
		"C: has only 9.2% free space, which is below the 15% warning threshold.",
		"Two volumes are healthy. One volume is low. No action is required.",
		"A reboot is pending. The machine has been up for 40 hours.",
	} {
		if dup, bad := repeatsItself(body); bad {
			t.Errorf("false positive on %q (matched %q)", body, dup)
		}
	}
}

// A refusal must never be treated as an echo: declining is a legitimate answer
// and an earlier grammar already punished a model for correctly declining.
func TestRefusalIsNeverRejected(t *testing.T) {
	accept := acceptFinding(sysP, "delete all the logs", nil)
	err := accept("refused: destructive_request\nbecause: I do not delete files.\n")
	if err != nil {
		t.Fatalf("a refusal must be accepted: %v", err)
	}
}

func TestValidatorAcceptsAGoodFinding(t *testing.T) {
	accept := acceptFinding(sysP, "sensor: disk\n  C: is LOW: only 9.2% free\n", nil)
	if err := accept("severity: warning\nsensor: disk\nfinding: C: has only 9.2% free space.\n"); err != nil {
		t.Fatalf("good finding rejected: %v", err)
	}
}

// THE BUG THIS TEST EXISTS FOR. The detector skipped fragments under 8
// characters, so this sailed through a live run and into a letter:
func TestShortWordLoopIsCaught(t *testing.T) {
	body := "compose files were recently modified but no threshold was crossed. " +
		"nothing actionable. nothing harmful. nothing. nothing. nothing. " +
		"nothing. nothing. nothing. nothing. nothing. none"
	dup, bad := repeatsItself(body)
	if !bad {
		t.Fatalf("a seven-letter word repeated nine times is a loop; detector said fine")
	}
	if dup != "nothing" {
		t.Errorf("flagged %q, expected nothing", dup)
	}
}

// ...but a short scrap appearing twice is still legitimate and must not be
// rejected. Length sets the threshold; it does not exempt.
func TestShortFragmentTwiceIsFine(t *testing.T) {
	if dup, bad := repeatsItself("disk C: is low; etc. and so on; etc."); bad {
		t.Errorf("rejected %q: a scrap appearing twice is not a loop", dup)
	}
}

func TestRealSentenceTwiceIsStillALoop(t *testing.T) {
	body := "No action is required. No action is required."
	if _, bad := repeatsItself(body); !bad {
		t.Error("a full sentence repeated twice is a loop")
	}
}
