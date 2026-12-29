package caretaker

import (
	"strings"
	"testing"
)

func TestHouseCharterReplacesTheLaptop(t *testing.T) {
	text, err := Charter("", true)
	if err != nil {
		t.Fatal(err)
	}
	for _, old := range []string{"laptop.", "It has no duties", "graphics chip", "weights are small", "You do the paperwork"} {
		if strings.Contains(text, old) {
			t.Errorf("still says %q", old)
		}
	}
	if plain, _ := Charter("", false); plain != seed {
		t.Fatal("the laptop's charter changed")
	}
}
