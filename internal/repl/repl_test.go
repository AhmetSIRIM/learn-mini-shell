package repl

import (
	"strings"
	"testing"
)

// The REPL is tested through plain io.Reader/io.Writer seams instead of a
// real terminal: strings.Reader plays the user, strings.Builder records
// what the shell said. This keeps the loop testable without a PTY.

func runShell(t *testing.T, input string) (stdout, stderr string) {
	t.Helper()
	var out, errOut strings.Builder
	if err := Run(strings.NewReader(input), &out, &errOut); err != nil {
		t.Fatalf("Run returned unexpected error: %v", err)
	}
	return out.String(), errOut.String()
}

func TestRunPrintsPromptAndExitsOnEOF(t *testing.T) {
	stdout, _ := runShell(t, "")
	if stdout != "minish> " {
		t.Errorf("stdout = %q, want a single prompt before EOF", stdout)
	}
}

func TestRunRepromptsAfterEachLine(t *testing.T) {
	stdout, _ := runShell(t, "\n\n")
	if got, want := strings.Count(stdout, "minish> "), 3; got != want {
		t.Errorf("prompt shown %d times, want %d (initial + one per line)", got, want)
	}
}

func TestRunSkipsBlankLinesSilently(t *testing.T) {
	_, stderr := runShell(t, "   \n")
	if stderr != "" {
		t.Errorf("stderr = %q, want empty for blank input", stderr)
	}
}

func TestRunReportsUnknownCommandOnStderr(t *testing.T) {
	_, stderr := runShell(t, "definitely-not-a-command --flag\n")
	want := "minish: command not found: definitely-not-a-command\n"
	if stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}

func TestRunExecutesExternalCommand(t *testing.T) {
	stdout, stderr := runShell(t, "echo hello world\n")
	if !strings.Contains(stdout, "hello world\n") {
		t.Errorf("stdout = %q, want the child's output interleaved with prompts", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty on success", stderr)
	}
}

func TestRunPassesQuotedArgumentsThroughIntact(t *testing.T) {
	stdout, _ := runShell(t, "echo 'a | b'\n")
	if !strings.Contains(stdout, "a | b\n") {
		t.Errorf("stdout = %q, want the quoted pipe delivered as one argument", stdout)
	}
}

func TestRunStaysSilentOnNonZeroExit(t *testing.T) {
	_, stderr := runShell(t, "sh -c 'exit 3'\n")
	if stderr != "" {
		t.Errorf("stderr = %q, want empty: the child owns its own failure output", stderr)
	}
}

func TestRunReportsUnterminatedQuoteAndKeepsGoing(t *testing.T) {
	_, stderr := runShell(t, "echo \"unclosed\nnope\n")
	if !strings.Contains(stderr, "unterminated") {
		t.Errorf("stderr = %q, want an unterminated-quote diagnostic", stderr)
	}
	if !strings.Contains(stderr, "command not found: nope") {
		t.Errorf("stderr = %q, want the loop to survive a parse error", stderr)
	}
}

func TestRunTreatsQuotedWhitespaceAsOneArgument(t *testing.T) {
	_, stderr := runShell(t, "\"definitely not\" a command\n")
	want := "minish: command not found: definitely not\n"
	if stderr != want {
		t.Errorf("stderr = %q, want %q (quoted space must stay inside the token)", stderr, want)
	}
}

func TestRunContinuesAfterUnknownCommand(t *testing.T) {
	_, stderr := runShell(t, "nope-one\nnope-two\n")
	if got, want := strings.Count(stderr, "command not found"), 2; got != want {
		t.Errorf("reported %d errors, want %d (loop must survive a failed command)", got, want)
	}
}
