package parse

import (
	"errors"
	"reflect"
	"testing"
)

// These tests define the tokenizer contract. Two ideas carry the design:
// quoting is resolved during tokenization (quote marks never escape this
// package), and operators are typed tokens emitted ONLY when unquoted, so
// a quoted ">" or "|" reaches the parser as plain data. Study "operators
// self-delimit" and the quoted-operator cases; they are the reason this
// tokenizer exists at all.

func w(text string) Token  { return Token{Text: text, Kind: TokenWord} }
func op(text string) Token { return Token{Text: text, Kind: TokenOp} }

func TestTokenize(t *testing.T) {
	tests := []struct {
		name string
		line string
		want []Token
	}{
		{name: "plain words unchanged", line: "ls -l /tmp", want: []Token{w("ls"), w("-l"), w("/tmp")}},
		{name: "empty line yields no tokens", line: "   ", want: nil},

		{name: "double quotes keep spaces", line: `echo "hello world"`, want: []Token{w("echo"), w("hello world")}},
		{name: "single quotes keep spaces", line: "echo 'hello world'", want: []Token{w("echo"), w("hello world")}},

		{name: "single quotes are fully literal", line: `echo 'a \" b'`, want: []Token{w("echo"), w(`a \" b`)}},
		{name: "double quote inside single quotes", line: `echo 'say "hi"'`, want: []Token{w("echo"), w(`say "hi"`)}},
		{name: "single quote inside double quotes", line: `echo "it's"`, want: []Token{w("echo"), w("it's")}},

		{name: "backslash escapes space outside quotes", line: `cat my\ file.txt`, want: []Token{w("cat"), w("my file.txt")}},
		{name: "backslash escapes quote outside quotes", line: `echo \"hi\"`, want: []Token{w("echo"), w(`"hi"`)}},
		{name: "backslash escapes double quote inside double quotes", line: `echo "a \" b"`, want: []Token{w("echo"), w(`a " b`)}},
		{name: "backslash escapes backslash inside double quotes", line: `echo "a \\ b"`, want: []Token{w("echo"), w(`a \ b`)}},
		{name: "other backslashes stay literal inside double quotes", line: `echo "a\tb"`, want: []Token{w("echo"), w(`a\tb`)}},

		{name: "adjacent quoted parts concatenate", line: `echo a'b c'd`, want: []Token{w("echo"), w("ab cd")}},
		{name: "adjacent mixed quotes concatenate", line: `echo "a"'b'`, want: []Token{w("echo"), w("ab")}},
		{name: "empty quotes yield an empty token", line: "echo ''", want: []Token{w("echo"), w("")}},
		{name: "empty double quotes mid-word are invisible", line: `echo a""b`, want: []Token{w("echo"), w("ab")}},

		{name: "redirect out is an operator", line: "echo hi > out.txt", want: []Token{w("echo"), w("hi"), op(">"), w("out.txt")}},
		{name: "redirect in is an operator", line: "cat < in.txt", want: []Token{w("cat"), op("<"), w("in.txt")}},
		{name: "append is one operator not two", line: "echo hi >> log", want: []Token{w("echo"), w("hi"), op(">>"), w("log")}},
		{name: "pipe is an operator", line: "ls | wc", want: []Token{w("ls"), op("|"), w("wc")}},
		{name: "operators self-delimit without spaces", line: "echo hi>out.txt", want: []Token{w("echo"), w("hi"), op(">"), w("out.txt")}},
		{name: "operator at line start self-delimits", line: ">out.txt echo", want: []Token{op(">"), w("out.txt"), w("echo")}},

		{name: "quoted redirect is data", line: `echo ">"`, want: []Token{w("echo"), w(">")}},
		{name: "quoted pipe is data", line: `echo "a | b"`, want: []Token{w("echo"), w("a | b")}},
		{name: "escaped redirect is data", line: `echo \> file`, want: []Token{w("echo"), w(">"), w("file")}},
		{name: "operator glued to quoted word still splits", line: `echo "hi">out`, want: []Token{w("echo"), w("hi"), op(">"), w("out")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Tokenize(tt.line)
			if err != nil {
				t.Fatalf("Tokenize(%q) returned error: %v", tt.line, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Tokenize(%q) = %#v, want %#v", tt.line, got, tt.want)
			}
		})
	}
}

func TestTokenizeUnclosedQuoteFails(t *testing.T) {
	for _, line := range []string{`echo "unclosed`, "echo 'unclosed", `echo trailing\`} {
		t.Run(line, func(t *testing.T) {
			_, err := Tokenize(line)
			if !errors.Is(err, ErrUnterminated) {
				t.Errorf("Tokenize(%q) error = %v, want ErrUnterminated", line, err)
			}
		})
	}
}
