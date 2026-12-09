package voice

import (
	"regexp"
	"strings"
)

// The mechanical parts of spec/PROMPT-RUBRIC.md. The judgement parts (does
// the model have a real choice?) are for a human reviewer; these are the
// parts a test can hold.

// BossyMarkers are the v1 register: rubric item 2.
var BossyMarkers = []string{"EXACTLY", "and nothing else", "must not", "Do not", "Never ", "You will ", "under no circumstances"}

// sentience matches claims AND disclaimers about inner life: rubric item 3.
// Nobody here can define sentience, so the model can no more disclaim it than
// it can disclaim flargibargiblob. A prompt that raises it, either way, makes
// it a topic, and a small model then talks about it.
var sentience = regexp.MustCompile(`(?i)\b(sentien\w*|conscious\w*|self-aware\w*|as an ai\b|an ai (language )?model|(just|only|merely) an? (language model|program|tool|machine)|language model|no (real |true )?feelings|have feelings|inner life|alive)\b`)

// SentienceTrope returns the first sentience trope in s, or "".
func SentienceTrope(s string) string {
	return strings.TrimSpace(sentience.FindString(s))
}
