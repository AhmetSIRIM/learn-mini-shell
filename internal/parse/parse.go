// Package parse turns a raw command line into tokens the shell can act on.
package parse

import "strings"

// Split breaks a line into whitespace-separated tokens.
//
// This is the naive first cut: it cannot tell a quoted space from a
// separator, so `echo "a b"` wrongly yields three tokens. Milestone 2
// replaces it with a quote-aware tokenizer; it exists in this form so the
// upgrade's diff shows exactly what naive splitting gets wrong.
func Split(line string) []string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return nil
	}
	return fields
}
