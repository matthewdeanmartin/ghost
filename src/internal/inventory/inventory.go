// Package inventory compares the running membership of explicitly managed Compose projects.
package inventory

import (
	"fmt"
	"sort"
	"strings"
)

const Immich = "immich"
const Books = "ghost-books"

type Snapshot struct {
	Project  string         `json:"project"`
	Expected map[string]int `json:"expected"`
	Running  map[string]int `json:"running"`
	Unknown  string         `json:"unknown,omitempty"`
}

func (p Snapshot) Known() bool { return p.Unknown == "" && p.Expected != nil && p.Running != nil }

// Differences describes the observed membership in service-name order.
func (p Snapshot) Differences() string {
	var rows []string
	counts := map[string]int{}
	for k := range p.Running {
		counts[k] = p.Expected[k]
	}
	for k, n := range p.Expected {
		counts[k] = n
	}
	for k, n := range counts {
		if p.Running[k] != n {
			rows = append(rows, fmt.Sprintf("%s: expected %d, running %d", k, n, p.Running[k]))
		}
	}
	sort.Strings(rows)
	return strings.Join(rows, "; ")
}
