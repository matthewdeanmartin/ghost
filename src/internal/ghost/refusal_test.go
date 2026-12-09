package ghost

import (
	"errors"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/model"
)

// THE REAL VALIDATORS MUST CLASSIFY, not just the stub ones.
//
// The transcript's retry statistics are only meaningful if every refusal the
// system actually produces lands in a named bucket. The first implementation
// matched on message text and looked for "repeat" while this package says
// "repetition" -- so every repetition refusal was filed as "other", silently,
// and the statistics would have been quietly worthless while looking fine.
//
// So this test walks the errors the validators really return, through the real
// classification path, and fails on "other".
func TestEveryRealRefusalIsClassified(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"echo", errEcho{run: strings.Repeat("x", 40)}, "echo"},
		{"repetition", errRepeat{phrase: "nothing"}, "repetition"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := model.Attempt{N: 1, Reject: c.err}
			got := a.Reason()
			if got == "other" {
				t.Fatalf("%T classified as %q; an unclassified refusal makes the "+
					"retry statistics silently useless", c.err, got)
			}
			if got != c.want {
				t.Errorf("%T -> %q, want %q", c.err, got, c.want)
			}
		})
	}
}

// Wrapping must not defeat classification: judge wraps validator errors on the
// final-guard path, and errors.As has to see through that.
func TestClassificationSurvivesWrapping(t *testing.T) {
	wrapped := errors.Join(errors.New("context"), errRepeat{phrase: "x"})
	a := model.Attempt{N: 2, Reject: wrapped}
	if got := a.Reason(); got != "repetition" {
		t.Errorf("wrapped refusal -> %q, want repetition", got)
	}
}

// Both validator types must actually implement the interface. Without this a
// later type could be added that compiles, refuses correctly, and then
// vanishes into "other" in every report.
func TestValidatorErrorsImplementClassified(t *testing.T) {
	var _ model.Classified = errEcho{}
	var _ model.Classified = errRepeat{}
}
