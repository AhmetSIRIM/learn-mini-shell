package builtin

import (
	"strings"
	"testing"
)

func TestLookupFindsRegisteredBuiltins(t *testing.T) {
	for _, name := range []string{"echo", "pwd"} {
		if _, ok := Lookup(name); !ok {
			t.Errorf("Lookup(%q) = false, want the builtin to be registered", name)
		}
	}
}

func TestLookupRejectsUnknownNames(t *testing.T) {
	if _, ok := Lookup("ls"); ok {
		t.Error("Lookup(ls) = true, want external commands to fall through to PATH")
	}
}

func TestEchoJoinsArgsWithSingleSpaces(t *testing.T) {
	var out strings.Builder
	echoFn, _ := Lookup("echo")
	if err := echoFn([]string{"echo", "hello", "world"}, &out, &out); err != nil {
		t.Fatalf("echo returned error: %v", err)
	}
	if got, want := out.String(), "hello world\n"; got != want {
		t.Errorf("echo output = %q, want %q", got, want)
	}
}

func TestEchoWithNoArgsPrintsBareNewline(t *testing.T) {
	var out strings.Builder
	echoFn, _ := Lookup("echo")
	if err := echoFn([]string{"echo"}, &out, &out); err != nil {
		t.Fatalf("echo returned error: %v", err)
	}
	if got, want := out.String(), "\n"; got != want {
		t.Errorf("echo output = %q, want %q", got, want)
	}
}

func TestPwdPrintsWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	var out strings.Builder
	pwdFn, _ := Lookup("pwd")
	if err := pwdFn([]string{"pwd"}, &out, &out); err != nil {
		t.Fatalf("pwd returned error: %v", err)
	}
	// t.TempDir may sit behind a symlink on macOS (/tmp -> /private/tmp),
	// so compare against what the OS reports, not the raw TempDir string.
	if !strings.HasSuffix(strings.TrimSpace(out.String()), strings.TrimPrefix(dir, "/private")) {
		t.Errorf("pwd output = %q, want it to end with %q", out.String(), dir)
	}
}
