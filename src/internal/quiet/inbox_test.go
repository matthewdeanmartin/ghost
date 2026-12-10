package quiet

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// A proposal a person reads is capped at 40; S28's autonomous tidy passes
// its own daily limit, or it moves 39 files a day out of hundreds.
func TestInboxCap(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 60; i++ {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("a%02d.zip", i)), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ max, want int }{{0, maxMovesPerProposal}, {100, 60}, {50, 50}} {
		res, err := (Inbox{Dirs: []string{dir}, MaxMoves: tc.max}).Run(context.Background())
		if err != nil || len(res.Moves) != tc.want {
			t.Fatalf("MaxMoves %d: %d moves, want %d (%v)", tc.max, len(res.Moves), tc.want, err)
		}
	}
}
