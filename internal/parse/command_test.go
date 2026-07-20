package parse

import (
	"reflect"
	"testing"
)

func mustTokenize(t *testing.T, line string) []Token {
	t.Helper()
	tokens, err := Tokenize(line)
	if err != nil {
		t.Fatalf("Tokenize(%q) failed: %v", line, err)
	}
	return tokens
}

func TestParseCommand(t *testing.T) {
	tests := []struct {
		name string
		line string
		want Command
	}{
		{
			name: "plain command has no redirects",
			line: "ls -l",
			want: Command{Argv: []string{"ls", "-l"}},
		},
		{
			name: "output redirect is lifted out of argv",
			line: "echo hi > out.txt",
			want: Command{Argv: []string{"echo", "hi"}, OutPath: "out.txt"},
		},
		{
			name: "append redirect sets the append flag",
			line: "echo hi >> log.txt",
			want: Command{Argv: []string{"echo", "hi"}, OutPath: "log.txt", AppendOut: true},
		},
		{
			name: "input redirect is lifted out of argv",
			line: "wc -l < data.txt",
			want: Command{Argv: []string{"wc", "-l"}, InPath: "data.txt"},
		},
		{
			name: "redirects can appear before the command",
			line: "> out.txt echo hi",
			want: Command{Argv: []string{"echo", "hi"}, OutPath: "out.txt"},
		},
		{
			name: "input and output combine",
			line: "sort < in.txt > out.txt",
			want: Command{Argv: []string{"sort"}, InPath: "in.txt", OutPath: "out.txt"},
		},
		{
			name: "last output redirect wins",
			line: "echo hi > first.txt > second.txt",
			want: Command{Argv: []string{"echo", "hi"}, OutPath: "second.txt"},
		},
		{
			name: "quoted operator stays in argv",
			line: `echo ">" arrow`,
			want: Command{Argv: []string{"echo", ">", "arrow"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCommand(mustTokenize(t, tt.line))
			if err != nil {
				t.Fatalf("ParseCommand(%q) returned error: %v", tt.line, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseCommand(%q) = %#v, want %#v", tt.line, got, tt.want)
			}
		})
	}
}

func TestParseCommandRejectsBrokenSyntax(t *testing.T) {
	tests := []struct {
		name string
		line string
	}{
		{name: "redirect without target", line: "echo hi >"},
		{name: "redirect target is an operator", line: "echo hi > >"},
		{name: "redirect with no command", line: "> out.txt"},
		{name: "pipe must never reach ParseCommand", line: "ls | wc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseCommand(mustTokenize(t, tt.line)); err == nil {
				t.Errorf("ParseCommand(%q) = nil error, want a syntax error", tt.line)
			}
		})
	}
}
