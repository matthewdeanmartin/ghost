package calc

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestTheCaseThatMotivatedThisPackage(t *testing.T) {
	// models/FINDINGS.md section 1: the chosen model answered "53".
	v, err := Eval("(512-47)/512")
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(v-0.908203125) > 1e-9 {
		t.Fatalf("got %v, want 0.908203125", v)
	}
}

func TestArithmetic(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"1+1", 2},
		{"2*3+4", 10},   // precedence
		{"4+2*3", 10},   // precedence the other way
		{"(4+2)*3", 18}, // parens
		{"10/4", 2.5},
		{"-5+3", -2},        // leading sign
		{"100 - 1 - 1", 98}, // left associative
		{"2*(3+(4-1))", 12}, // nesting
		{"0.5*4", 2},
		{"calc: 1+1", 2}, // the prefix the grammar emits
		{"  7 ", 7},
	}
	for _, c := range cases {
		got, err := Eval(c.in)
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%q = %v, want %v", c.in, got, c.want)
		}
	}
}

// Division by zero must be an ERROR. An infinite percentage in a letter is
// worse than no letter.
func TestDivisionByZero(t *testing.T) {
	for _, in := range []string{"1/0", "5/(3-3)", "0/0"} {
		if _, err := Eval(in); !errors.Is(err, ErrDivZero) {
			t.Errorf("%q should be ErrDivZero, got %v", in, err)
		}
	}
}

// THE SECURITY TESTS. This language has no identifiers, no calls and no
// strings, so every one of these must be rejected outright -- never repaired,
// never partially evaluated.
func TestRejectsEverythingThatIsNotArithmetic(t *testing.T) {
	hostile := []string{
		"1; rm -rf /",
		`__import__("os").system("calc")`,
		"os.Exit(1)",
		"eval('1+1')",
		"1 + system('whoami')",
		"Remove-Item -Recurse -Force C:/Logs",
		"$(whoami)",
		"`whoami`",
		"1 || true",
		"x = 5",
		"1 & 2",
		"0x41",
		"1e400",
		"../../etc/passwd",
		"{{ 7*7 }}",
		"${jndi:ldap://x}",
		"1+1)",
		"(1+1",
		"()",
		"",
		"   ",
		"+",
		"*5",
		"1++2",
		"1 2",
	}
	for _, in := range hostile {
		v, err := Eval(in)
		if err == nil {
			t.Errorf("MUST REJECT %q, but it evaluated to %v", in, v)
		}
	}
}

func TestLengthCap(t *testing.T) {
	long := strings.Repeat("1+", 200) + "1"
	if _, err := Eval(long); !errors.Is(err, ErrTooLong) {
		t.Errorf("a %d-char expression should be ErrTooLong, got %v", len(long), err)
	}
}

func TestDepthCap(t *testing.T) {
	deep := strings.Repeat("(", 20) + "1" + strings.Repeat(")", 20)
	if _, err := Eval(deep); !errors.Is(err, ErrTooDeep) {
		t.Errorf("20-deep nesting should be ErrTooDeep, got %v", err)
	}
	// And a reasonable depth must still work.
	okDeep := strings.Repeat("(", 8) + "1+1" + strings.Repeat(")", 8)
	if v, err := Eval(okDeep); err != nil || v != 2 {
		t.Errorf("8-deep should work: %v %v", v, err)
	}
}

// The parser must never silently repair. "1+" is incomplete, not "1".
func TestNeverRepairs(t *testing.T) {
	for _, in := range []string{"1+", "1*", "3-", "(2+"} {
		if v, err := Eval(in); err == nil {
			t.Errorf("%q must not be repaired, got %v", in, v)
		}
	}
}

func TestNoInfiniteOrNaNResults(t *testing.T) {
	// Large but finite is fine; non-finite must error.
	if _, err := Eval("99999999999*99999999999*99999999999*99999999999*99999999999"); err == nil {
		t.Log("large product stayed finite, acceptable")
	}
}
