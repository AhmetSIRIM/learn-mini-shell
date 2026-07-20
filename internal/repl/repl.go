// Package repl drives the shell's read-eval-print loop.
package repl

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/exec"

	"github.com/AhmetSIRIM/learn-mini-shell/internal/builtin"
	"github.com/AhmetSIRIM/learn-mini-shell/internal/parse"
	"github.com/AhmetSIRIM/learn-mini-shell/internal/run"
)

const prompt = "minish> "

// Run reads command lines from in until EOF, echoing a prompt to out and
// diagnostics to errOut.
//
// The loop takes io interfaces instead of *os.File so tests can drive it
// with strings; the terminal is wired up only in main. A failed command
// never kills the loop, that is the shell contract: report and re-prompt.
// TODO: bufio.Scanner caps a line at 64KiB (bufio.MaxScanTokenSize) and
//  reports ErrTooLong past that; go deeper on Scanner.Buffer if huge
//  pasted lines ever matter.
func Run(in io.Reader, out, errOut io.Writer) error {
	scanner := bufio.NewScanner(in)
	for {
		fmt.Fprint(out, prompt)
		if !scanner.Scan() {
			return scanner.Err()
		}
		tokens, err := parse.Tokenize(scanner.Text())
		if err != nil {
			// Parse errors follow the same contract as failed commands:
			// report on stderr, keep the loop alive.
			fmt.Fprintf(errOut, "minish: %v\n", err)
			continue
		}
		if len(tokens) == 0 {
			continue
		}
		argv, ok := wordsOnly(tokens, errOut)
		if !ok {
			continue
		}
		if err := dispatch(argv, in, out, errOut); err != nil {
			return err
		}
	}
}

// dispatch runs one parsed command and turns its failure into the right
// user-facing message. The child shares the shell's stdin: in main that is
// os.Stdin itself (an *os.File, inherited as a real fd, correct tty
// behavior); in tests it is whatever reader drives the loop.
// TODO (Assumption): the Scanner may have buffered input beyond the current
//  line, so a child reading stdin from a pipe can miss it; real POSIX
//  shells read non-seekable stdin byte by byte to avoid exactly this. Fine
//  on a terminal, documented instead of fixed.
// wordsOnly lowers tokens to a plain argv, rejecting operator tokens: the
// tokenizer already recognizes shell syntax the evaluator cannot honor
// yet, and pretending an unquoted > is an argument would corrupt data.
func wordsOnly(tokens []parse.Token, errOut io.Writer) ([]string, bool) {
	argv := make([]string, 0, len(tokens))
	for _, tok := range tokens {
		if tok.Kind == parse.TokenOp {
			fmt.Fprintf(errOut, "minish: %s: operator not supported\n", tok.Text)
			return nil, false
		}
		argv = append(argv, tok.Text)
	}
	return argv, true
}

// The only non-nil return is builtin.ExitRequest, which must unwind the
// loop; every other failure is consumed here so the loop survives.
func dispatch(argv []string, in io.Reader, out, errOut io.Writer) error {
	// Builtins win before PATH is even consulted: POSIX precedence, and
	// the only correct choice for cd (a child chdir evaporates with the
	// child; macOS even ships an external /usr/bin/cd that "works" and
	// changes nothing, exactly the bug this ordering prevents).
	if b, ok := builtin.Lookup(argv[0]); ok {
		err := b(argv, out, errOut)
		var req builtin.ExitRequest
		if errors.As(err, &req) {
			return req
		}
		if err != nil {
			fmt.Fprintf(errOut, "minish: %v\n", err)
		}
		return nil
	}

	err := run.External(argv, in, out, errOut)
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		// Success says nothing; that silence is the Unix way.
	case errors.Is(err, exec.ErrNotFound):
		fmt.Fprintf(errOut, "minish: command not found: %s\n", argv[0])
	case errors.As(err, &exitErr):
		// A non-zero exit is the child's story, already told on its own
		// stderr. The shell would only track it as $?.
		// TODO: exit status tracking ($?) once the shell grows variables.
	default:
		fmt.Fprintf(errOut, "minish: %v\n", err)
	}
	return nil
}
