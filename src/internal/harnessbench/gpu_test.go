package harnessbench

import (
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/gpureview"
)

func TestGPUFixtureRouting(t *testing.T) {
	for _, tc := range gpuCases() {
		t.Run(tc.name, func(t *testing.T) {
			_, review := tc.payload.Classify()
			if review != tc.review {
				t.Fatalf("asked model = %t, want %t", review, tc.review)
			}
			if !review {
				return
			}
			prompt := gpureview.Messages(tc.payload.Window.Evidence())[1].Content
			if !strings.Contains(prompt, "comparable replies") || strings.Contains(prompt, "battery") || strings.Contains(prompt, tc.rubric) {
				t.Fatal(prompt)
			}
		})
	}
}
