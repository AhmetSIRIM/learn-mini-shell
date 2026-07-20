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

// TokenKind separates shell syntax from data. The split is decided HERE,
// during tokenization, because only the tokenizer still knows whether a
// character was quoted: a bare > is syntax, a quoted ">" is data, and
// after this package returns they would otherwise be indistinguishable.
type TokenKind int

const (
	// TokenWord is data: a command name, an argument, a redirect target.
	TokenWord TokenKind = iota
	// TokenOp is unquoted shell syntax: > >> < or |.
	TokenOp
)

// Token is one lexical unit of a command line, quoting already resolved.
type Token struct {
	Text string
	Kind TokenKind
}

// Tokenize splits a command line into typed tokens with POSIX-flavored
// quoting: single quotes are fully literal, double quotes keep spaces but
// allow backslash to escape a double quote or a backslash, and a bare
// backslash escapes the next character.
//
// Operators self-delimit like in a real shell lexer: `echo hi>out` splits
// into three tokens without any whitespace, because an unquoted > ends
// whatever word came before it. This is a hand-rolled state machine on
// purpose: quote-aware operator detection is THE lesson of the tokenizer,
// and a lexer generator would hide it.
func Tokenize(line string) ([]Token, error) {
	var tokens []Token
	var current strings.Builder
	hasWord := false

	flushWord := func() {
		if hasWord {
			tokens = append(tokens, Token{Text: current.String(), Kind: TokenWord})
			current.Reset()
			hasWord = false
		}
	}

	const (
		unquoted = iota
		inSingle
		inDouble
	)
	state := unquoted
	escaped := false

	runes := []rune(line)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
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
			hasWord = true
		case r == '\'':
			state = inSingle
			hasWord = true
		case r == '"':
			state = inDouble
			hasWord = true
		case r == '>' || r == '<' || r == '|':
			// An unquoted operator terminates the word before it; that is
			// what "self-delimiting" means and why no spaces are needed.
			flushWord()
			opText := string(r)
			if r == '>' && i+1 < len(runes) && runes[i+1] == '>' {
				opText = ">>"
				i++
			}
			tokens = append(tokens, Token{Text: opText, Kind: TokenOp})
		case r == ' ' || r == '\t':
			flushWord()
		default:
			current.WriteRune(r)
			hasWord = true
		}
	}

	if escaped || state != unquoted {
		return nil, ErrUnterminated
	}
	flushWord()
	return tokens, nil
}
