package quiet

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// LoadCatalogue reads spec/catalogue.json.
//
// VALIDATED ON LOAD, not on use. A candidate with no preconditions would match
// every machine and be suggested to everyone, which is the difference between
// a recommendation and an advertisement. A candidate with no cost note is a
// wish. Both are rejected here, where the error names the offending entry,
// rather than silently producing a bad suggestion six weeks later.
func LoadCatalogue(path string) ([]Candidate, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Candidates []Candidate `json:"candidates"`
	}
	if jerr := json.Unmarshal(raw, &doc); jerr != nil {
		return nil, fmt.Errorf("catalogue %s: %w", path, jerr)
	}
	if len(doc.Candidates) == 0 {
		return nil, fmt.Errorf("catalogue %s: no candidates", path)
	}
	ids := map[string]bool{}
	for i, c := range doc.Candidates {
		switch {
		case strings.TrimSpace(c.ID) == "":
			return nil, fmt.Errorf("catalogue entry %d has no id", i)
		case ids[c.ID]:
			// A duplicate id breaks the cooldown silently: one entry's
			// suppression would mute the other.
			return nil, fmt.Errorf("catalogue: duplicate id %q", c.ID)
		case strings.TrimSpace(c.What) == "":
			return nil, fmt.Errorf("catalogue %s: no description", c.ID)
		case strings.TrimSpace(c.Because) == "":
			return nil, fmt.Errorf("catalogue %s: no justification", c.ID)
		case strings.TrimSpace(c.Cost) == "":
			return nil, fmt.Errorf("catalogue %s: no cost note; a suggestion "+
				"without a cost is a wish", c.ID)
		case len(c.NeedsProcess) == 0 && len(c.NeedsInterest) == 0:
			return nil, fmt.Errorf("catalogue %s: no preconditions, so it would "+
				"match every machine -- that is an advertisement, not a suggestion", c.ID)
		}
		ids[c.ID] = true
	}
	return doc.Candidates, nil
}
