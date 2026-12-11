// Package grammar holds the GBNF that shapes the ghost's output.
//
// It is its own package because go:embed cannot reach across a directory
// boundary with "..", and the .gbnf file is worth keeping where it is: its
// header comment is the primary record of a retracted security claim and
// belongs next to the grammar it describes, not buried in a Go file.
package grammar

import _ "embed"

// Finding is internal/grammar/finding.gbnf.
//
// READ THAT FILE before using this. Summary: the grammar guarantees the output
// parses into named fields. It does NOT make dangerous text unsamplable -- a
// constrained model emitted a complete PowerShell pipeline inside the text
// field. The boundary is that nothing downstream executes a finding.
//
//go:embed finding.gbnf
var Finding string

// JSONChar is one character (or escape) inside a grammar-guided JSON string.
const JSONChar = `char ::= [^"\\\x00-\x1F] | "\\" (["\\/bfnrt] | "u" [0-9a-fA-F]{4})`
