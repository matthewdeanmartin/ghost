package main_test

// The Angular UI's safety rules (S16), checked from Go so `make check` holds
// them without Node. They read ../ui/src only: a bounded walk of our own
// source, never node_modules.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func uiSources(t *testing.T) map[string]string {
	t.Helper()
	root := filepath.Join("..", "ui", "src")
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !(strings.HasSuffix(p, ".ts") || strings.HasSuffix(p, ".html")) || strings.HasSuffix(p, ".spec.ts") ||
			strings.HasSuffix(filepath.ToSlash(p), "app/testing.ts") { // test helpers, never in the bundle
			return nil
		}
		b, err := os.ReadFile(p)
		out[filepath.ToSlash(p)] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("no UI sources found")
	}
	return out
}

// Only the conversation-map pipe may bypass Angular's sanitizer, and it may
// only ever be handed the Go-drawn map.
func TestUIHasOneSanitizerBypass(t *testing.T) {
	pipeUse := regexp.MustCompile(`\|\s*goMap`)
	for p, src := range uiSources(t) {
		if strings.Contains(src, "bypassSecurityTrust") && !strings.HasSuffix(p, "shared/pipes.ts") {
			t.Errorf("%s bypasses the sanitizer; only shared/pipes.ts (goMap) may", p)
		}
		for _, line := range strings.Split(src, "\n") {
			if pipeUse.MatchString(line) && !strings.Contains(line, "mapSvg |") {
				t.Errorf("%s: goMap used on something other than mapSvg: %s", p, strings.TrimSpace(line))
			}
		}
		for _, bad := range []string{"outerHTML", "insertAdjacentHTML", "document.write", "eval(", "new Function("} {
			if strings.Contains(src, bad) {
				t.Errorf("%s uses %s", p, bad)
			}
		}
	}
}

// Every request goes through api/api.ts, so the write surface stays visible.
func TestUIRequestsOnlyInAPI(t *testing.T) {
	for p, src := range uiSources(t) {
		if strings.HasSuffix(p, "app/api/api.ts") || strings.HasSuffix(p, "app.config.ts") {
			continue
		}
		for _, bad := range []string{"HttpClient", "httpResource", "fetch(", "XMLHttpRequest", "'/api/", "\"/api/", "`/api/"} {
			if strings.Contains(src, bad) {
				t.Errorf("%s uses %s; requests belong in app/api/api.ts", p, bad)
			}
		}
	}
}
