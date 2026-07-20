package parse

import (
	"reflect"
	"testing"
)

// Milestone 1 deliberately ships the naive whitespace split so milestone 2
// can show WHY it is wrong: quotes are not respected yet, and the tests
// here document only the behavior that will survive the upgrade.
func TestSplit(t *testing.T) {
	tests := []struct {
		name string
		line string
		want []string
	}{
		{name: "simple command with args", line: "ls -l /tmp", want: []string{"ls", "-l", "/tmp"}},
		{name: "collapses runs of spaces", line: "echo   hello    world", want: []string{"echo", "hello", "world"}},
		{name: "trims leading and trailing whitespace", line: "  pwd  ", want: []string{"pwd"}},
		{name: "tabs count as separators", line: "cat\tfile.txt", want: []string{"cat", "file.txt"}},
		{name: "empty line yields no tokens", line: "", want: nil},
		{name: "whitespace-only line yields no tokens", line: "   \t  ", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Split(tt.line)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Split(%q) = %#v, want %#v", tt.line, got, tt.want)
			}
		})
	}
}
