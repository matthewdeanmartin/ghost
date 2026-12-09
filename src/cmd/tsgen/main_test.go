package main

import (
	"strings"
	"testing"
)

// Generate panics on any type it can't express exactly, so this is also the
// test that the API has no `any` in it.
func TestGenerateCoversTheAPI(t *testing.T) {
	ts := string(Generate())
	for _, want := range []string{
		"export interface WakingDetail {",
		"  utterances: Utterance[];",
		"  stats: Record<string, number>;",
		"  rationaleHash: string;",
		`export const WRITE_HEADER = "X-Ghost-Write";`,
	} {
		if !strings.Contains(ts, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(ts, ": any") || strings.Contains(ts, "<any") {
		t.Error("generated an any")
	}
}
