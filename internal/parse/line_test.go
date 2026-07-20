package parse

import (
	"reflect"
	"testing"
)

func TestParseLine(t *testing.T) {
	tests := []struct {
		name string
		line string
		want []Command
	}{
		{
			name: "single command is a one-stage pipeline",
			line: "ls -l",
			want: []Command{{Argv: []string{"ls", "-l"}}},
		},
		{
			name: "pipe splits into stages",
			line: "ls | wc -l",
			want: []Command{
				{Argv: []string{"ls"}},
				{Argv: []string{"wc", "-l"}},
			},
		},
		{
			name: "three stages keep their order",
			line: "cat f | sort | uniq",
			want: []Command{
				{Argv: []string{"cat", "f"}},
				{Argv: []string{"sort"}},
				{Argv: []string{"uniq"}},
			},
		},
		{
			name: "each stage keeps its own redirects",
			line: "sort < in.txt | head > out.txt",
			want: []Command{
				{Argv: []string{"sort"}, InPath: "in.txt"},
				{Argv: []string{"head"}, OutPath: "out.txt"},
			},
		},
		{
			name: "quoted pipe stays data",
			line: `echo "a | b" | cat`,
			want: []Command{
				{Argv: []string{"echo", "a | b"}},
				{Argv: []string{"cat"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLine(mustTokenize(t, tt.line))
			if err != nil {
				t.Fatalf("ParseLine(%q) returned error: %v", tt.line, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseLine(%q) = %#v, want %#v", tt.line, got, tt.want)
			}
		})
	}
}

func TestParseLineRejectsEmptyStages(t *testing.T) {
	for _, line := range []string{"| wc", "ls |", "ls | | wc"} {
		t.Run(line, func(t *testing.T) {
			if _, err := ParseLine(mustTokenize(t, line)); err == nil {
				t.Errorf("ParseLine(%q) = nil error, want a syntax error for the empty stage", line)
			}
		})
	}
}
