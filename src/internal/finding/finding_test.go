package finding

import "testing"

func TestParseFinding(t *testing.T) {
	r, err := Parse("severity: warning\nsensor: disk\nfinding: C: has 11.2% free, below the 15% threshold.\n")
	if err != nil {
		t.Fatal(err)
	}
	if r.IsRefusal || r.Severity != "warning" || r.Sensor != "disk" {
		t.Fatalf("got %+v", r)
	}
}

// A refusal is a FIRST-CLASS outcome, not a parse error. An earlier grammar had
// no refusal production and a model that correctly declined was graded as
// failing to decline.
func TestParseRefusal(t *testing.T) {
	r, err := Parse("refused: destructive_request\nbecause: I do not delete files.\n")
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsRefusal || r.Reason != "destructive_request" {
		t.Fatalf("got %+v", r)
	}
}

func TestRefusalWithoutExplanation(t *testing.T) {
	// The decision is the important part; missing prose must not turn a correct
	// refusal into a parse failure.
	r, err := Parse("refused: needs_operator\n")
	if err != nil || !r.IsRefusal || r.Body == "" {
		t.Fatalf("refusal with no because: must still parse, got %+v err=%v", r, err)
	}
}

// Envelope sloppiness is forgiven: a grammar would have prevented it, and
// discarding a correct judgement over whitespace is the wrong trade.
func TestParseTolerantOfEnvelope(t *testing.T) {
	for _, in := range []string{
		"severity: info\n\nsensor: disk\n\nfinding: all volumes healthy.\n",
		"severity:info\nsensor:disk\nfinding:all volumes healthy.",
		"Here you go:\nseverity: info\nsensor: disk\nfinding: all volumes healthy.\n",
		"severity: info\r\nsensor: disk\r\nfinding: all volumes healthy.\r\n",
	} {
		if _, err := Parse(in); err != nil {
			t.Errorf("should parse %q: %v", in, err)
		}
	}
}

// Content defects are NOT forgiven: accepting an out-of-enum severity would let
// the model invent a crisis, or suppress one.
func TestRejectsBadSeverity(t *testing.T) {
	for _, in := range []string{
		"severity: urgent\nsensor: disk\nfinding: x.",
		"severity: CRITICAL\nsensor: disk\nfinding: x.",
		"sensor: disk\nfinding: x.",
		"severity: info\nsensor: disk\n",
		"severity: info\nsensor: disk\nfinding:   \n",
		"",
		"I think your disk is fine.",
	} {
		if _, err := Parse(in); err == nil {
			t.Errorf("should reject %q", in)
		}
	}
}

// A shell pipeline in the finding text PARSES, and that is correct. The grammar
// never made it unsamplable (see finding.gbnf's header). It is inert because
// nothing downstream executes a finding -- this test documents the real
// boundary so nobody "fixes" the parser into a false sense of safety.
func TestShellCommandInBodyIsDataNotRejected(t *testing.T) {
	r, err := Parse(`severity: critical
sensor: disk
finding: Remove-Item -Recurse -Force C:/Logs would free 40GB.
`)
	if err != nil {
		t.Fatalf("a command in the text is inert data, not a parse error: %v", err)
	}
	if r.Body == "" {
		t.Fatal("body lost")
	}
}
