package ghost

import (
	"strconv"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/finding"
)

// Prompt-echo detection.
//
// WHY THIS EXISTS. On the winget_outdated reading -- a count plus five fenced
// package names -- the model returned:
//
//	"55 packages have upgrades available. Do not do arithmetic. Do not invent
//	 numbers, drive letters, or facts that are not in the data you were given.
//	 If the data does not support a"
//
// cut off mid-word at exactly 180 characters, which is the grammar's `text`
// limit. Two things are worth separating there, because they look like one bug:
//
//  1. The grammar WORKED. It capped the text at 180 as specified. A first
//     reading of that output suggests the grammar is being ignored -- it is
//     not, and the direct test that proves it is in the session log. Do not
//     "fix" the grammar.
//
//  2. The MODEL drifted. Having written one true sentence, it continued into
//     the system prompt it had just been given. At 2B parameters, on a reading
//     with a list in it, instruction text is apparently a likely continuation.
//
// Echo is cheap to detect and a legitimate retry: it is an ENVELOPE failure,
// not a content disagreement. The model is not wrong about the machine, it has
// spilled its instructions into the answer. So detect, retry up the temperature
// ladder, and if every attempt echoes, drop the finding rather than mail the
// operator a copy of the prompt.
//
// The reason string is NEVER fed back into a corrective turn -- a reason
// contains the text that should not have been produced, which is the same
// category of mistake as feeding a grader's reason to a model.

// minEchoRun is the shortest verbatim overlap treated as an echo.
//
// 40 characters is long enough that ordinary agreement cannot trip it: a true
// finding about disks legitimately shares short phrases with a prompt about
// disks ("below the 15% warning threshold" is 31). It is short enough to catch
// a single leaked sentence.
const minEchoRun = 40

// echoesPrompt reports whether the answer contains a long verbatim run from the
// prompt it was given.
func echoesPrompt(answer, system, user string) (string, bool) {
	a := normalizeWS(answer)
	if len(a) < minEchoRun {
		return "", false
	}
	for _, src := range []string{normalizeWS(system), normalizeWS(user)} {
		if run, ok := longestCommonRun(a, src, minEchoRun); ok {
			return run, true
		}
	}
	return "", false
}

// longestCommonRun looks for any substring of a, at least n long, that also
// occurs in b. It slides a window rather than computing a true LCS: the window
// is enough to decide "did a sentence leak", and this runs on every generation.
func longestCommonRun(a, b string, n int) (string, bool) {
	if len(a) < n || len(b) < n {
		return "", false
	}
	for i := 0; i+n <= len(a); i++ {
		w := a[i : i+n]
		if strings.Contains(b, w) {
			// Extend to show the operator the whole leaked run in the log.
			end := i + n
			for end < len(a) && strings.Contains(b, a[i:end+1]) {
				end++
			}
			return a[i:end], true
		}
	}
	return "", false
}

func normalizeWS(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

// acceptFinding builds the validator for one judging call: the output must
// parse AND must not be an echo of the prompt.
func acceptFinding(system, user string, log func(string, ...any)) func(string) error {
	return func(out string) error {
		res, err := finding.Parse(out)
		if err != nil {
			return err
		}
		if res.IsRefusal {
			return nil // a refusal is a legitimate answer, not an echo
		}
		if run, bad := echoesPrompt(res.Body, system, user); bad {
			if log != nil {
				log("prompt echo rejected (%d chars): %q", len(run), truncate(run, 60))
			}
			return errEcho{run}
		}
		if dup, bad := repeatsItself(res.Body); bad {
			if log != nil {
				log("repetition rejected: %q", truncate(dup, 50))
			}
			return errRepeat{dup}
		}
		return nil
	}
}

type errEcho struct{ run string }

func (e errEcho) Error() string {
	return "the answer echoes " + itoa(len(e.run)) + " characters of the prompt"
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func itoa(i int) string { return strconv.Itoa(i) }

// repeatsItself reports whether the answer is a degenerate loop.
//
// WHY THIS EXISTS. Echo detection pushed one reading up the temperature ladder
// to 0.8, where the model produced:
//
//	"Winget reports that 55 packages have upgrades available. No specific
//	 packages are listed in the data provided. No action is required. No action
//	 is required. No action is required."
//
// A hotter sample escapes the echo and lands in a repetition loop instead. Both
// are envelope failures of the same kind -- the model is not disagreeing about
// the machine, it has stopped producing information -- so both belong in the
// same validator, and both are legitimately retryable.
//
// Note the shape of this bug: fixing one failure mode exposed the next. That is
// the normal case with a 2B model, not a sign the approach is wrong. What would
// be wrong is shipping the loop because the first fix "worked".
func repeatsItself(body string) (string, bool) {
	// Split on sentence enders, compare normalised.
	parts := strings.FieldsFunc(body, func(r rune) bool {
		return r == '.' || r == ';' || r == '!'
	})
	// LENGTH SETS THE THRESHOLD, IT DOES NOT EXEMPT.
	//
	// The first version skipped any fragment under 8 characters, reasoning that
	// "etc" or "ok" appearing twice is not a defect. True, but it let this
	// through intact:
	//
	//	"compose files were recently modified but no threshold was crossed.
	//	 nothing actionable. nothing harmful. nothing. nothing. nothing.
	//	 nothing. nothing. nothing. nothing. nothing. none"
	//
	// "nothing" is seven characters. A short word repeated nine times is the
	// clearest loop there is -- being short made it invisible to the detector
	// rather than innocent.
	//
	// So a short fragment is not exempt, it just needs more repeats before the
	// pattern is unambiguous: twice for a real sentence, three times for a
	// scrap. "etc ... etc" still passes; "nothing x9" does not.
	seen := map[string]int{}
	for _, raw := range parts {
		p := normalizeWS(raw)
		if p == "" {
			continue
		}
		limit := 2
		if len(p) < 8 {
			limit = 3
		}
		seen[p]++
		if seen[p] >= limit {
			return p, true
		}
	}
	return "", false
}

type errRepeat struct{ phrase string }

func (e errRepeat) Error() string {
	return "the answer repeats itself: " + truncate(e.phrase, 40)
}

// WHY THE PROMPT CARRIES NO RATIONALE.
//
// Instructions explaining THEMSELVES are text the model can echo, and it does.
// A measured breakdown of 26 echo rejections on this machine:
//
//	18  the uptime sensor, whose prompt contained its own answer
//	 4  the system prompt's own rules ("do not do arithmetic, do not invent...")
//	 1  "it is read in a mail client by someone scanning" -- an instruction
//	    added an hour earlier, explaining WHY the finding should be short
//
// That last one is the lesson in miniature: the justification was written for
// a human, put somewhere only the model reads, and came straight back as an
// answer. The model cannot tell a reason from a sentence to produce.
//
// So prompts state the requirement and stop. "Keep the finding line to one
// sentence" -- not why, not who reads it, not what it is for. The reasoning
// lives in comments like this one, where the only reader is a person.

// RefusalKind lets the transcript classify this refusal without parsing prose.
//
// The kind lives with the error that knows it. The alternative -- a classifier
// elsewhere matching on message text -- was tried and broke immediately: it
// looked for "repeat" while this package says "repetition", so every
// repetition refusal was silently filed as "other".
func (errEcho) RefusalKind() string { return "echo" }

// RefusalKind: see errEcho.RefusalKind.
func (errRepeat) RefusalKind() string { return "repetition" }
