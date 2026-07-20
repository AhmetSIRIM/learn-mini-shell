package run

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// These tests spawn real processes on purpose: mocking os/exec would test
// the mock, not the wiring. They only rely on POSIX tools guaranteed on
// macOS and Linux (echo, cat, sh).

func TestExternalRunsCommandAndCapturesStdout(t *testing.T) {
	var out, errOut strings.Builder
	err := External([]string{"echo", "hello", "world"}, strings.NewReader(""), &out, &errOut)
	if err != nil {
		t.Fatalf("External(echo) returned error: %v", err)
	}
	if got, want := out.String(), "hello world\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

func TestExternalWiresStdinToChild(t *testing.T) {
	var out, errOut strings.Builder
	err := External([]string{"cat"}, strings.NewReader("piped in\n"), &out, &errOut)
	if err != nil {
		t.Fatalf("External(cat) returned error: %v", err)
	}
	if got, want := out.String(), "piped in\n"; got != want {
		t.Errorf("stdout = %q, want %q (stdin must reach the child)", got, want)
	}
}

func TestExternalReportsUnknownCommandAsErrNotFound(t *testing.T) {
	var out, errOut strings.Builder
	err := External([]string{"definitely-not-a-command"}, strings.NewReader(""), &out, &errOut)
	if !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("error = %v, want exec.ErrNotFound so callers can phrase the shell diagnostic", err)
	}
}

func TestExternalSurfacesNonZeroExitAsExitError(t *testing.T) {
	var out, errOut strings.Builder
	err := External([]string{"sh", "-c", "exit 3"}, strings.NewReader(""), &out, &errOut)
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("error = %v, want *exec.ExitError", err)
	}
	if got, want := exitErr.ExitCode(), 3; got != want {
		t.Errorf("exit code = %d, want %d", got, want)
	}
}
