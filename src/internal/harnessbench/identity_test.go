package harnessbench

import (
	"reflect"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/life"
)

func TestInventedDays(t *testing.T) {
	a, err := inventDays(2, 14)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := inventDays(2, 14)
	other, _ := inventDays(3, 14)
	if !reflect.DeepEqual(a, b) || reflect.DeepEqual(a, other) {
		t.Fatal("a seed must give the same fortnight, and another seed a different one")
	}
	kinds := map[string]int{}
	for i, d := range a {
		if len(d.moments) == 0 || d.receipt == "" {
			t.Errorf("nothing happened on day %d", i+1)
		}
		for _, m := range d.moments {
			kinds[m.Kind]++
			if m.Day != d.date || !strings.Contains(m.Text, " ") {
				t.Errorf("%+v", m)
			}
		}
	}
	if kinds[life.Bloom] == 0 || kinds[life.Water] == 0 || kinds[life.Right]+kinds[life.Wrong] < 5 {
		t.Error("too little to remember", kinds)
	}
}
