package builtin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCdChangesTheShellsOwnDirectory(t *testing.T) {
	target := t.TempDir()
	t.Chdir(t.TempDir())

	cdFn, ok := Lookup("cd")
	if !ok {
		t.Fatal("cd is not registered as a builtin")
	}
	var out strings.Builder
	if err := cdFn([]string{"cd", target}, &out, &out); err != nil {
		t.Fatalf("cd returned error: %v", err)
	}

	got, _ := os.Getwd()
	want, _ := filepath.EvalSymlinks(target)
	if got != want {
		t.Errorf("Getwd() = %q, want %q (cd must mutate the shell process itself)", got, want)
	}
}

func TestCdWithNoArgsGoesHome(t *testing.T) {
	t.Chdir(t.TempDir())
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory in this environment")
	}

	cdFn, _ := Lookup("cd")
	var out strings.Builder
	if err := cdFn([]string{"cd"}, &out, &out); err != nil {
		t.Fatalf("cd returned error: %v", err)
	}
	got, _ := os.Getwd()
	want, _ := filepath.EvalSymlinks(home)
	if got != want {
		t.Errorf("Getwd() = %q, want home %q", got, want)
	}
}

func TestCdIntoMissingDirectoryFails(t *testing.T) {
	cdFn, _ := Lookup("cd")
	var out strings.Builder
	err := cdFn([]string{"cd", "/definitely/not/a/dir"}, &out, &out)
	if err == nil {
		t.Fatal("cd into a missing directory returned nil, want an error the repl can report")
	}
	// The user typed cd, not chdir; the diagnostic must speak the shell's
	// vocabulary (sh says "cd: /x: No such file or directory").
	if !strings.HasPrefix(err.Error(), "cd: /definitely/not/a/dir: ") {
		t.Errorf("error = %q, want the cd: <path>: <reason> shape", err)
	}
}
