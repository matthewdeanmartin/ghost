// Package flat describes a JSON payload as "key: value" lines: what the model
// is given when no prompt builder knows a sensor, and what the admin site
// shows a person (S41). Moved out of internal/ghost so both share one shape.
package flat

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Flatten describes a JSON payload as indented "key: value" lines.
//
// It is the fallback for a sensor that has no prompt builder yet, and it
// exists because the operator reads what the model was given:
//
//	"If we are giving the bot json we're giving me json because I have to
//	 read conversations."
//
// The shape is the one reflect.Facts.Table settled on for letters: labels once,
// values beside them, no braces or quotes. Lists are capped so a sensor that
// returns hundreds of items cannot fill the context window by accident, and the
// cap is STATED in the output -- a silent truncation would be a measurement
// that lies about its own size (DESIGN.md, "Storage").
//
// Strings are fenced: a payload is sensor output, and sensor output can hold
// text someone else chose.
func Flatten(raw string) string {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		// Not JSON at all: say so rather than pass something unreadable on.
		return "  (this sensor's measurement could not be read)\n"
	}
	var b strings.Builder
	walk(&b, "", v)
	if b.Len() == 0 {
		return "  (no measurements)\n"
	}
	return b.String()
}

// flattenListCap is how many list items are shown before "and N more".
const flattenListCap = 5

func walk(b *strings.Builder, path string, v any) {
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			walk(b, join(path, k), x[k])
		}
	case []any:
		if len(x) == 0 {
			fmt.Fprintf(b, "  %s: none\n", label(path))
			return
		}
		if allScalar(x) {
			parts := make([]string, 0, flattenListCap)
			for i, e := range x {
				if i == flattenListCap {
					break
				}
				parts = append(parts, scalar(e))
			}
			fmt.Fprintf(b, "  %s: %s%s\n", label(path), strings.Join(parts, ", "), more(len(x)))
			return
		}
		for i, e := range x {
			if i == flattenListCap {
				fmt.Fprintf(b, "  %s: and %d more\n", label(path), len(x)-flattenListCap)
				break
			}
			fmt.Fprintf(b, "  %s: %s\n", label(path), inline(e))
		}
	default:
		if path == "" {
			path = "value"
		}
		fmt.Fprintf(b, "  %s: %s\n", label(path), scalar(x))
	}
}

// inline renders one list element on one line: "name x, size 3".
func inline(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return scalar(v)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, label(k)+" "+scalar(m[k]))
	}
	return strings.Join(parts, ", ")
}

func scalar(v any) string {
	switch x := v.(type) {
	case nil:
		return "unknown"
	case bool:
		if x {
			return "yes"
		}
		return "no"
	case float64:
		if x == float64(int64(x)) {
			return fmt.Sprintf("%d", int64(x))
		}
		return fmt.Sprintf("%.1f", x)
	case string:
		return Fence(x)
	case map[string]any, []any:
		// Nested structure inside a list item: summarised, not dumped.
		return "(details on the admin site)"
	}
	return fmt.Sprint(v)
}

func allScalar(xs []any) bool {
	for _, x := range xs {
		switch x.(type) {
		case map[string]any, []any:
			return false
		}
	}
	return true
}

func more(n int) string {
	if n <= flattenListCap {
		return ""
	}
	return fmt.Sprintf(", and %d more", n-flattenListCap)
}

func join(path, k string) string {
	if path == "" {
		return k
	}
	return path + " " + k
}

// label turns json_field_names into words.
func label(s string) string { return strings.ReplaceAll(s, "_", " ") }

// Fence wraps a value that came from outside the ghost's control. See
// ghost.fence, which is this.
func Fence(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	if len(s) > 80 {
		s = s[:80] + "..."
	}
	return "<" + s + ">"
}
