package chat

import (
	"github.com/matthewdeanmartin/ghost/internal/store"
	"strings"
	"testing"
)

func TestIncompleteStreamKeepsPartialWithoutReportingSuccess(t *testing.T) {
	var turn store.ChatTurn
	published := 0
	err := consume(strings.NewReader("data: "+`{"choices":[{"delta":{"content":"one"}}]}`+"\n"), &turn, func() { published++ })
	if err == nil || turn.Answer != "one" || published != 1 {
		t.Fatalf("%v %+v %d", err, turn, published)
	}
}
