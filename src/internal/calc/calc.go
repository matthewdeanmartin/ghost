// Package calc evaluates arithmetic the ghost needs but the model cannot do.
//
// WHY THIS EXISTS. models/FINDINGS.md section 1: no model in the field both
// clears the hallucination gate and computes (512-47)/512 = 90.8% reliably.
// The chosen model answered "53". That is a property of the parameter class,
// not a model we failed to find.
//
// THE SAFEST CALCULATOR IS NO MODEL-DRIVEN CALCULATION AT ALL. Go computes
// every derived number before prompting -- sensor.Volume.UsedPct, the severity
// floor, the growth projection, the choice of which volume to mention. PREFER
// THAT. Always. This package is for the residual case where something genuinely
// unforeseen needs computing.
//
// WHY A GRAMMAR IS LEGITIMATE HERE, WHEN FINDINGS.md SAYS GRAMMARS ARE NOT A
// BOUNDARY: because this grammar's safety does not rest on the sampler. It
// rests on THIS EVALUATOR, which accepts numbers and four operators and
// nothing else. No identifiers, no function calls, no strings, no variables --
// so there is nothing to resolve, nothing to look up, and no sink. Even if the
// model emitted something outside the grammar, the parser below rejects it.
// The grammar makes the common case cheap; the parser makes it safe. Trust the
// thing you can audit.
//
// NEVER add identifiers, function calls, or a variable lookup to this language.
// Any one of them turns it back into a code-execution sink and breaks CONTRIBUTING.md
// constraint #1.
package calc

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Grammar is the GBNF for a calculator call. Deliberately tiny.
const Grammar = `root ::= "calc: " expr
expr ::= term (ws? [-+*/] ws? term)*
term ::= number | "(" ws? expr ws? ")"
number ::= "-"? [0-9]+ ("." [0-9]+)?
ws ::= " "
`

// Limits. A 2B model asked for arithmetic can emit a very long expression; the
// caps mean a pathological one costs microseconds, not a stack.
const (
	MaxLen   = 256
	MaxDepth = 16
)

var (
	ErrTooLong   = errors.New("calc: expression longer than 256 characters")
	ErrTooDeep   = errors.New("calc: nesting deeper than 16")
	ErrDivZero   = errors.New("calc: division by zero")
	ErrEmpty     = errors.New("calc: empty expression")
	ErrNotNumber = errors.New("calc: not a number")
)

// Eval parses and evaluates an expression.
//
// It REJECTS anything it does not understand and never attempts to repair a
// malformed expression. A "helpful" fixup is how a parser acquires behaviour
// nobody specified.
func Eval(s string) (float64, error) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "calc:"))
	if len(s) > MaxLen {
		return 0, ErrTooLong
	}
	if s == "" {
		return 0, ErrEmpty
	}
	p := &parser{src: s}
	v, err := p.expr(0)
	if err != nil {
		return 0, err
	}
	p.skipWS()
	if p.pos != len(p.src) {
		return 0, fmt.Errorf("calc: unexpected %q at position %d", p.src[p.pos:], p.pos)
	}
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, fmt.Errorf("calc: result is not a finite number")
	}
	return v, nil
}

type parser struct {
	src string
	pos int
}

func (p *parser) skipWS() {
	for p.pos < len(p.src) && (p.src[p.pos] == ' ' || p.src[p.pos] == '\t') {
		p.pos++
	}
}

func (p *parser) peek() byte {
	if p.pos < len(p.src) {
		return p.src[p.pos]
	}
	return 0
}

// expr handles + and - at the lowest precedence.
func (p *parser) expr(depth int) (float64, error) {
	if depth > MaxDepth {
		return 0, ErrTooDeep
	}
	left, err := p.term(depth)
	if err != nil {
		return 0, err
	}
	for {
		p.skipWS()
		op := p.peek()
		if op != '+' && op != '-' {
			return left, nil
		}
		p.pos++
		right, err := p.term(depth)
		if err != nil {
			return 0, err
		}
		if op == '+' {
			left += right
		} else {
			left -= right
		}
	}
}

// term handles * and / at higher precedence.
func (p *parser) term(depth int) (float64, error) {
	left, err := p.factor(depth)
	if err != nil {
		return 0, err
	}
	for {
		p.skipWS()
		op := p.peek()
		if op != '*' && op != '/' {
			return left, nil
		}
		p.pos++
		right, err := p.factor(depth)
		if err != nil {
			return 0, err
		}
		if op == '*' {
			left *= right
			continue
		}
		if right == 0 {
			// Division by zero is an ERROR, not +Inf. An infinite percentage
			// in a letter is worse than no letter.
			return 0, ErrDivZero
		}
		left /= right
	}
}

func (p *parser) factor(depth int) (float64, error) {
	p.skipWS()
	if p.peek() == '(' {
		p.pos++
		v, err := p.expr(depth + 1)
		if err != nil {
			return 0, err
		}
		p.skipWS()
		if p.peek() != ')' {
			return 0, fmt.Errorf("calc: unclosed parenthesis at position %d", p.pos)
		}
		p.pos++
		return v, nil
	}
	return p.number()
}

func (p *parser) number() (float64, error) {
	p.skipWS()
	start := p.pos
	// Only a leading MINUS, matching the grammar's `number ::= "-"? [0-9]+`.
	//
	// An earlier version also accepted '+', which made "1++2" evaluate to 3 as
	// unary plus. Harmless arithmetically, but it meant the PARSER WAS MORE
	// PERMISSIVE THAN THE GRAMMAR -- and once that is true the grammar no
	// longer describes what is accepted, which defeats the point of having
	// both. The grammar is the spec; the parser matches it exactly.
	if p.peek() == '-' {
		p.pos++
	}
	digits := 0
	for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		p.pos++
		digits++
	}
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
			digits++
		}
	}
	if digits == 0 {
		// Name the offending text so a log line is useful, but do NOT try to
		// interpret it. An identifier here means the model tried to call
		// something, which is exactly what this language forbids.
		bad := p.src[start:]
		if len(bad) > 24 {
			bad = bad[:24] + "..."
		}
		return 0, fmt.Errorf("%w: %q", ErrNotNumber, bad)
	}
	return strconv.ParseFloat(p.src[start:p.pos], 64)
}
