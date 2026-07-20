package parse

import (
	"errors"
	"reflect"
	"testing"
)

// These tests define the quoting contract before the implementation exists.
// The cases to study closely are "adjacent quoted parts concatenate" and
// "empty quotes yield an empty token": both are real POSIX semantics that
// naive split-then-strip-quotes implementations get wrong.

func TestTokenize(t *testing.T) {
	tests := []struct {
		name string
		line string
		want []string
	}{
		{name: "plain words unchanged", line: "ls -l /tmp", want: []string{"ls", "-l", "/tmp"}},
		{name: "empty line yields no tokens", line: "   ", want: nil},

		{name: "double quotes keep spaces", line: `echo "hello world"`, want: []string{"echo", "hello world"}},
		{name: "single quotes keep spaces", line: "echo 'hello world'", want: []string{"echo", "hello world"}},
		{name: "quoted pipe is data not operator", line: `echo "a | b"`, want: []string{"echo", "a | b"}},

		{name: "single quotes are fully literal", line: `echo 'a \" b'`, want: []string{"echo", `a \" b`}},
		{name: "double quote inside single quotes", line: `echo 'say "hi"'`, want: []string{"echo", `say "hi"`}},
		{name: "single quote inside double quotes", line: `echo "it's"`, want: []string{"echo", "it's"}},

		{name: "backslash escapes space outside quotes", line: `cat my\ file.txt`, want: []string{"cat", "my file.txt"}},
		{name: "backslash escapes quote outside quotes", line: `echo \"hi\"`, want: []string{"echo", `"hi"`}},
		{name: "backslash escapes double quote inside double quotes", line: `echo "a \" b"`, want: []string{"echo", `a " b`}},
		{name: "backslash escapes backslash inside double quotes", line: `echo "a \\ b"`, want: []string{"echo", `a \ b`}},
		{name: "other backslashes stay literal inside double quotes", line: `echo "a\tb"`, want: []string{"echo", `a\tb`}},

		{name: "adjacent quoted parts concatenate", line: `echo a'b c'd`, want: []string{"echo", "ab cd"}},
		{name: "adjacent mixed quotes concatenate", line: `echo "a"'b'`, want: []string{"echo", "ab"}},
		{name: "empty quotes yield an empty token", line: "echo ''", want: []string{"echo", ""}},
		{name: "empty double quotes mid-word are invisible", line: `echo a""b`, want: []string{"echo", "ab"}},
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
