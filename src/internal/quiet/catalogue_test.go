package quiet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The real catalogue must load. A broken catalogue disables suggestions
// silently at runtime (deliberately -- fault detection must not depend on this
// file parsing), so without this test a typo would mute the feature with no
// error anywhere.
func TestRealCatalogueLoads(t *testing.T) {
	cs, err := LoadCatalogue(filepath.Join("..", "..", "..", "spec", "catalogue.json"))
	if err != nil {
		t.Fatalf("the shipped catalogue does not load: %v", err)
	}
	if len(cs) < 4 {
		t.Errorf("only %d candidates; the engine has little to work with", len(cs))
	}
	for _, c := range cs {
		// A justification that talks about the IDEA rather than the MACHINE is
		// the failure mode that makes a suggestion engine feel like an advert.
		// Not fully checkable, but "popular" and "everyone" are reliable tells.
		for _, tell := range []string{"popular", "everyone uses", "the best", "you should"} {
			if strings.Contains(strings.ToLower(c.Because), tell) {
				t.Errorf("%s: justification says %q; it must reference THIS machine, "+
					"not the idea's popularity", c.ID, tell)
			}
		}
	}
}

func TestCatalogueRejectsAnAdvertisement(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "c.json")
	// No preconditions: would match every machine.
	body := `{"candidates":[{"id":"x","what":"a thing","because":"it is good",` +
		`"cost":"some effort"}]}`
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadCatalogue(p)
	if err == nil {
		t.Fatal("a candidate with no preconditions loaded; it would be suggested to everyone")
	}
	if !strings.Contains(err.Error(), "advertisement") {
		t.Errorf("error should explain why: got %v", err)
	}
}

func TestCatalogueRejectsADuplicateID(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "c.json")
	one := `{"id":"x","what":"w","because":"b","cost":"c","needs_interest":["q"]}`
	if err := os.WriteFile(p, []byte(`{"candidates":[`+one+`,`+one+`]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCatalogue(p); err == nil {
		t.Fatal("duplicate ids loaded; one entry's cooldown would mute the other")
	}
}

func TestCatalogueRejectsAWishWithNoCost(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "c.json")
	body := `{"candidates":[{"id":"x","what":"w","because":"b","needs_interest":["q"]}]}`
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCatalogue(p); err == nil {
		t.Fatal("a candidate with no cost note loaded; that is a wish, not a suggestion")
	}
}
