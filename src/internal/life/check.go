package life

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Check catches what has an exact answer: a figure nobody gave it, or text copied
// word for word. It does not judge the writing. Lists of forbidden words used to
// try, and they passed a page that called a lost 36 GB a relief while refusing
// good ones for saying "diary entry". Whether a page is true, or sounds like
// somebody, is for a reader: models/harnessbench/identity_judge.py.
func Check(page, source, charter string, earlier []string) error {
	switch {
	case len(strings.Fields(page)) < 5:
		return errors.New("a page needs a sentence")
	case strings.ContainsAny(page, "\r\n"):
		return errors.New("a page is one paragraph")
	}
	for _, n := range pageNumber.FindAllString(page, -1) {
		if !slices.ContainsFunc(pageNumber.FindAllString(source, -1), func(k string) bool { return sameNumber(n, k) }) {
			return errors.New("the page has a figure that was not measured")
		}
	}
	if recites(page, charter) {
		return errors.New("the page recites the charter")
	}
	for _, line := range strings.Split(source, "\n") {
		if Alike(page, line) > 0.85 {
			return errors.New("the page only repeats what it was told")
		}
	}
	for i, e := range earlier {
		if i == 20 {
			break
		}
		if Alike(page, e) > 0.6 {
			return errors.New("the page repeats an earlier one")
		}
	}
	return nil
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

// Alike is the share of words two pages have in common, 0 to 1.
func Alike(a, b string) float64 {
	words := func(s string) map[string]bool {
		if _, body, ok := strings.Cut(s, "): "); ok && strings.HasPrefix(s, "Ghost (") {
			s = body
		}
		m := map[string]bool{}
		for _, w := range strings.Fields(strings.ToLower(s)) {
			if w = strings.Trim(w, ".,;:!?\"'()"); w != "" {
				m[w] = true
			}
		}
		return m
	}
	x, y := words(a), words(b)
	both := 0
	for w := range x {
		if y[w] {
			both++
		}
	}
	if len(x)+len(y) == 0 {
		return 0
	}
	return float64(both) / float64(len(x)+len(y)-both)
}

// recites finds 40 characters of the charter in a page.
func recites(page, charter string) bool {
	flat := func(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }
	p, c := flat(page), flat(charter)
	for i := 0; i+40 <= len(p); i++ {
		if strings.Contains(c, p[i:i+40]) {
			return true
		}
	}
	return false
}
