package finding

import "testing"

// The response field exists because a structured decision needs a structured
// slot. Without one the model crammed the id into the prose:
//
//	"C: is low with only 9.2% free space. below the 15% warning threshold.
//	 available responses: describe_only. no destructive options offered."
func TestParsesResponseID(t *testing.T) {
	r, err := Parse("severity: warning\nsensor: disk\nresponse: describe_only\nfinding: C: is low.\n")
	if err != nil {
		t.Fatal(err)
	}
	if r.Response != "describe_only" {
		t.Errorf("response = %q, want describe_only", r.Response)
	}
	if r.Body != "C: is low." {
		t.Errorf("body = %q; the id must not leak into the prose", r.Body)
	}
}

// Optional: a sensor with no runbook entry still produces a valid finding.
func TestResponseIsOptional(t *testing.T) {
	r, err := Parse("severity: info\nsensor: disk\nfinding: fine.\n")
	if err != nil {
		t.Fatal(err)
	}
	if r.Response != "" {
		t.Errorf("response = %q, want empty", r.Response)
	}
}

func TestResponseMustLookLikeAnIdentifier(t *testing.T) {
	// Prose on the response line is not an id, so it must simply not match --
	// and the finding must still parse, because the prose may be fine.
	r, err := Parse("severity: info\nsensor: disk\nresponse: I think describe only\nfinding: fine.\n")
	if err != nil {
		t.Fatal(err)
	}
	if r.Response != "" {
		t.Errorf("response = %q; free prose is not an identifier", r.Response)
	}
}
