package life

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// A page is the ghost's, and nobody is harmed by a bad one. So Go refuses only a
// reply with no words in it. A figure nobody supplied gets a note in the margin,
// as a letter from the caretaker does. A page that repeats an old one stands.
// Whether a page is true, or sounds like somebody, is for a reader:
// models/harnessbench/identity_judge.py.

// Usable is a page as one paragraph, or an error when there is nothing to keep.
func Usable(raw string) (string, error) {
	page := strings.Join(strings.Fields(raw), " ")
	if !strings.ContainsFunc(page, unicode.IsLetter) {
		return "", errors.New("the page has no words")
	}
	return page, nil
}

// Margin is Go's note beside figures that are in none of the text the ghost
// was given, or "".
func Margin(page, source string) string {
	var loose []string
	known := pageNumber.FindAllString(source, -1)
	for _, n := range pageNumber.FindAllString(page, -1) {
		if !slices.Contains(loose, n) && !slices.ContainsFunc(known, func(k string) bool { return sameNumber(n, k) }) {
			loose = append(loose, n)
		}
	}
	if len(loose) == 0 {
		return ""
	}
	return "Go could not find this in the day's record: " + strings.Join(loose, ", ") + "."
}

var pageNumber = regexp.MustCompile(`\d+(?:\.\d+)?`)

// sameNumber allows a figure to be said more roughly than it was measured.
func sameNumber(said, known string) bool {
	if said == known {
		return true
	}
	if strings.Contains(said, ".") {
		return false
	}
	var v float64
	if _, err := fmt.Sscanf(known, "%g", &v); err != nil {
		return false
	}
	return fmt.Sprintf("%.0f", v) == said || fmt.Sprintf("%d", int(v)) == said
}
