package parse

import (
	"errors"
	"strings"
)

// ErrUnterminated reports a line that ends inside a quote or after a
// trailing backslash. A real shell would switch to a continuation prompt
// and keep reading; we surface an error instead to keep the loop one line
// deep.
// TODO: continuation prompts (PS2) as a deeper exercise.
var ErrUnterminated = errors.New("unterminated quote or escape")

// Tokenize splits a command line into tokens with POSIX-flavored quoting:
// single quotes are fully literal, double quotes keep spaces but allow
// backslash to escape a double quote or a backslash, and a bare backslash
// escapes the next character.
//
// This is a hand-rolled state machine on purpose: quoting is THE lesson of
// this milestone, and a lexer generator would hide it. The key insight for
// later milestones: only this function may decide what is data and what is
// an operator, because a quoted pipe character is data.
//
// Design choice worth studying: quoting is resolved here, so quote marks
// never reach the caller. That means `echo "a"` and `echo a` are already
// identical at this boundary, and empty quotes must still produce an empty
// token (hasToken tracks that case, a plain strings.Builder cannot).
func Tokenize(line string) ([]string, error) {
	var tokens []string
	var current strings.Builder
	hasToken := false

	const (
		unquoted = iota
		inSingle
		inDouble
	)
	state := unquoted
	escaped := false

	for _, r := range line {
		switch {
		case escaped:
			// Inside double quotes POSIX only lets backslash escape a few
			// characters; for the others the backslash itself is kept.
			if state == inDouble && r != '"' && r != '\\' {
				current.WriteRune('\\')
			}
			current.WriteRune(r)
			escaped = false
		case state == inSingle:
			if r == '\'' {
				state = unquoted
			} else {
				current.WriteRune(r)
			}
		case state == inDouble:
			switch r {
			case '"':
				state = unquoted
			case '\\':
				escaped = true
			default:
				current.WriteRune(r)
			}
		case r == '\\':
			escaped = true
			hasToken = true
		case r == '\'':
			state = inSingle
			hasToken = true
		case r == '"':
			state = inDouble
			hasToken = true
		case r == ' ' || r == '\t':
			if hasToken {
				tokens = append(tokens, current.String())
				current.Reset()
				hasToken = false
			}
		default:
			current.WriteRune(r)
			hasToken = true
		}
	}

	if escaped || state != unquoted {
		return nil, ErrUnterminated
	}
	if hasToken {
		tokens = append(tokens, current.String())
	}
	return tokens, nil
}
