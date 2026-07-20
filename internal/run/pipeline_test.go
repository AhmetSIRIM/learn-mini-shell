package run

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AhmetSIRIM/learn-mini-shell/internal/parse"
)

func stage(argv ...string) parse.Command {
	return parse.Command{Argv: argv}
}

func TestPipelineConnectsTwoStages(t *testing.T) {
	var out, errOut strings.Builder
	err := Pipeline([]parse.Command{
		stage("echo", "hello"),
		stage("tr", "a-z", "A-Z"),
	}, strings.NewReader(""), &out, &errOut)
	if err != nil {
		t.Fatalf("Pipeline returned error: %v", err)
	}
	if got, want := out.String(), "HELLO\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

func TestPipelineChainsThreeStages(t *testing.T) {
	var out, errOut strings.Builder
	err := Pipeline([]parse.Command{
		stage("printf", `b\na\nb\n`),
		stage("sort"),
		stage("uniq"),
	}, strings.NewReader(""), &out, &errOut)
	if err != nil {
		t.Fatalf("Pipeline returned error: %v", err)
	}
	if got, want := out.String(), "a\nb\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

// The stages must run CONCURRENTLY: yes writes forever, so a sequential
// evaluator would never reach head and hang. head exiting closes the read
// end, yes dies of SIGPIPE, and the pipeline still succeeds because only
// the LAST stage's status counts (bash's default, without pipefail).
func TestPipelineStreamsBetweenConcurrentStages(t *testing.T) {
	var out, errOut strings.Builder
	err := Pipeline([]parse.Command{
		stage("yes"),
		stage("head", "-n", "3"),
	}, strings.NewReader(""), &out, &errOut)
	if err != nil {
		t.Fatalf("Pipeline returned error: %v", err)
	}
	if got, want := out.String(), "y\ny\ny\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

func TestPipelineStatusIsTheLastStages(t *testing.T) {
	var out, errOut strings.Builder
	err := Pipeline([]parse.Command{
		stage("sh", "-c", "exit 3"),
		stage("cat"),
	}, strings.NewReader(""), &out, &errOut)
	if err != nil {
		t.Errorf("error = %v, want nil: a failing NON-last stage must not fail the pipeline", err)
	}

	err = Pipeline([]parse.Command{
		stage("echo", "hi"),
		stage("sh", "-c", "exit 3"),
	}, strings.NewReader(""), &out, &errOut)
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 3 {
		t.Errorf("error = %v, want the last stage's ExitError with code 3", err)
	}
}

func TestPipelineFailsFastWhenAStageIsMissing(t *testing.T) {
	var out, errOut strings.Builder
	err := Pipeline([]parse.Command{
		stage("echo", "hi"),
		stage("definitely-not-a-command"),
	}, strings.NewReader(""), &out, &errOut)
	if !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("error = %v, want exec.ErrNotFound before anything starts", err)
	}
	if !strings.Contains(err.Error(), "definitely-not-a-command") {
		t.Errorf("error = %v, want it to name the missing stage", err)
	}
}

func TestPipelineHonorsPerStageRedirects(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "diverted.txt")
	var out, errOut strings.Builder
	err := Pipeline([]parse.Command{
		{Argv: []string{"echo", "hi"}, OutPath: target},
		stage("cat"),
	}, strings.NewReader(""), &out, &errOut)
	if err != nil {
		t.Fatalf("Pipeline returned error: %v", err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("redirect target missing: %v", err)
	}
	if got, want := string(data), "hi\n"; got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
	if out.String() != "" {
		t.Errorf("stdout = %q, want empty: the redirect diverted the pipe, cat saw EOF", out.String())
	}
}
