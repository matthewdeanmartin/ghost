package runlock

import (
	"errors"
	"testing"
)

func TestSecondAcquireIsHeld(t *testing.T) {
	dir := t.TempDir()
	a, err := Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Acquire(dir)
	if !errors.Is(err, ErrHeld) {
		t.Fatalf("second Acquire = %v, want ErrHeld", err)
	}
	if err := a.Release(); err != nil {
		t.Fatal(err)
	}
	// After release the lock must be takeable again. This is the property a
	// "does the file exist" lock gets wrong: it would stay held forever.
	b, err := Acquire(dir)
	if err != nil {
		t.Fatalf("after release: %v", err)
	}
	b.Release()
}

// The lock file is left on disk deliberately -- deleting it races with another
// process opening it -- so its mere presence must not block acquisition.
func TestLeftoverFileDoesNotBlock(t *testing.T) {
	dir := t.TempDir()
	a, _ := Acquire(dir)
	a.Release()
	for i := 0; i < 3; i++ {
		l, err := Acquire(dir)
		if err != nil {
			t.Fatalf("attempt %d: %v", i, err)
		}
		l.Release()
	}
}
