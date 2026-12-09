// Package charter changes buddha_nature.md in the one way the ghost may ask
// for: adding a sentence the operator approved (S19).
package charter

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

// Learned is the section approved additions go under.
const Learned = "## What I have learned"

// MaxAddition bounds one proposed sentence.
const MaxAddition = 300

// Hash identifies a charter's exact text, so an amendment proposed against
// one version is never applied to another.
func Hash(text string) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:])
}

// Amend returns text with add as a new bullet at the end of the Learned
// section, creating the section at the end of the file if it is missing.
func Amend(text, add string) (string, error) {
	add = strings.Join(strings.Fields(add), " ")
	if add == "" {
		return "", errors.New("nothing to add")
	}
	if len(add) > MaxAddition {
		return "", errors.New("longer than a sentence or two")
	}
	if strings.HasPrefix(add, "#") {
		return "", errors.New("an addition may not be a heading")
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	at := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == Learned {
			at = i
		}
	}
	if at < 0 {
		return strings.TrimRight(text, "\n") + "\n\n" + Learned + "\n\n- " + add + "\n", nil
	}
	end := len(lines)
	for i := at + 1; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "#") {
			end = i
			break
		}
	}
	// After the section's last non-blank line.
	ins := end
	for ins > at+1 && strings.TrimSpace(lines[ins-1]) == "" {
		ins--
	}
	out := append([]string{}, lines[:ins]...)
	out = append(out, "- "+add)
	out = append(out, lines[ins:]...)
	return strings.Join(out, "\n") + "\n", nil
}
