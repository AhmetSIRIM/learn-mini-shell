package repl

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AhmetSIRIM/learn-mini-shell/internal/builtin"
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

func TestRunRedirectsStdoutToFile(t *testing.T) {
	t.Chdir(t.TempDir())
	stdout, stderr := runShell(t, "echo hello > out.txt\n")
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if strings.Contains(stdout, "hello") {
		t.Errorf("stdout = %q, want the output diverted away from the terminal", stdout)
	}
	data, err := os.ReadFile("out.txt")
	if err != nil {
		t.Fatalf("out.txt was not created: %v", err)
	}
	if got, want := string(data), "hello\n"; got != want {
		t.Errorf("out.txt = %q, want %q", got, want)
	}
}

func TestRunTruncatesOnPlainRedirectAndAppendsOnDouble(t *testing.T) {
	t.Chdir(t.TempDir())
	runShell(t, "echo one > f.txt\necho two > f.txt\necho three >> f.txt\n")
	data, err := os.ReadFile("f.txt")
	if err != nil {
		t.Fatalf("f.txt was not created: %v", err)
	}
	if got, want := string(data), "two\nthree\n"; got != want {
		t.Errorf("f.txt = %q, want %q (> truncates, >> appends)", got, want)
	}
}

func TestRunRedirectsFileToStdin(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("in.txt", []byte("from a file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr := runShell(t, "cat < in.txt\n")
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.Contains(stdout, "from a file\n") {
		t.Errorf("stdout = %q, want the file's content via the child's stdin", stdout)
	}
}

func TestRunRedirectionAppliesToBuiltins(t *testing.T) {
	t.Chdir(t.TempDir())
	runShell(t, "pwd > where.txt\n")
	data, err := os.ReadFile("where.txt")
	if err != nil {
		t.Fatalf("where.txt was not created: %v", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		t.Error("where.txt is empty, want builtins to honor redirection like externals")
	}
}

func TestRunReportsMissingInputFileAndSurvives(t *testing.T) {
	t.Chdir(t.TempDir())
	_, stderr := runShell(t, "cat < nope.txt\nnope-cmd\n")
	if !strings.Contains(stderr, "nope.txt") {
		t.Errorf("stderr = %q, want a diagnostic naming the missing file", stderr)
	}
	if !strings.Contains(stderr, "command not found: nope-cmd") {
		t.Errorf("stderr = %q, want the loop to survive a redirect failure", stderr)
	}
}

func TestRunEvaluatesAPipeline(t *testing.T) {
	stdout, stderr := runShell(t, "echo hello | tr a-z A-Z\n")
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.Contains(stdout, "HELLO\n") {
		t.Errorf("stdout = %q, want the pipeline's final output", stdout)
	}
}

func TestRunPipelineWithRedirectsAtBothEnds(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("in.txt", []byte("b\na\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, stderr := runShell(t, "sort < in.txt | tr a-z A-Z > out.txt\n")
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	data, err := os.ReadFile("out.txt")
	if err != nil {
		t.Fatalf("out.txt missing: %v", err)
	}
	if got, want := string(data), "A\nB\n"; got != want {
		t.Errorf("out.txt = %q, want %q", got, want)
	}
}

func TestRunReportsMissingPipelineStageAndSurvives(t *testing.T) {
	_, stderr := runShell(t, "echo hi | definitely-not-a-command\nnope\n")
	if !strings.Contains(stderr, "definitely-not-a-command") {
		t.Errorf("stderr = %q, want the missing stage named", stderr)
	}
	if !strings.Contains(stderr, "command not found: nope") {
		t.Errorf("stderr = %q, want the loop to survive a pipeline failure", stderr)
	}
}

func TestRunBuiltinsAreNotAvailableInsidePipelines(t *testing.T) {
	_, stderr := runShell(t, "exit | cat\n")
	if !strings.Contains(stderr, "exit") {
		t.Errorf("stderr = %q, want a diagnostic for exit inside a pipeline", stderr)
	}
}

func TestRunExitBuiltinStopsTheLoopWithCode(t *testing.T) {
	var out, errOut strings.Builder
	err := Run(strings.NewReader("exit 5\necho after\n"), &out, &errOut)
	var req builtin.ExitRequest
	if !errors.As(err, &req) {
		t.Fatalf("Run error = %v, want an ExitRequest bubbling out of the loop", err)
	}
	if req.Code != 5 {
		t.Errorf("Code = %d, want 5", req.Code)
	}
	if strings.Contains(out.String(), "after") {
		t.Error("commands after exit still ran; exit must stop the loop immediately")
	}
}

func TestRunCdBuiltinAffectsLaterCommands(t *testing.T) {
	target := t.TempDir()
	t.Chdir(t.TempDir())
	stdout, stderr := runShell(t, "cd "+target+"\npwd\n")
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	resolved, _ := filepath.EvalSymlinks(target)
	if !strings.Contains(stdout, resolved) {
		t.Errorf("stdout = %q, want pwd to report %q (cd must persist across the loop)", stdout, resolved)
	}
}

func TestRunFailedCdIsReportedAndSurvived(t *testing.T) {
	_, stderr := runShell(t, "cd /definitely/not/a/dir\nnope\n")
	if !strings.Contains(stderr, "minish: ") || !strings.Contains(stderr, "command not found: nope") {
		t.Errorf("stderr = %q, want a cd diagnostic followed by a living loop", stderr)
	}
}

func TestRunBuiltinEchoWinsOverExternalEcho(t *testing.T) {
	// PATH is emptied so an external echo cannot exist; if the builtin is
	// not consulted first, this becomes command-not-found.
	t.Setenv("PATH", "")
	stdout, stderr := runShell(t, "echo builtin wins\n")
	if !strings.Contains(stdout, "builtin wins\n") || stderr != "" {
		t.Errorf("stdout = %q, stderr = %q; want the builtin to answer without PATH", stdout, stderr)
	}
}
