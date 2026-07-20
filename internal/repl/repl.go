// Package repl drives the shell's read-eval-print loop.
package repl

import (
	"bufio"
	"fmt"
	"io"

	"github.com/AhmetSIRIM/learn-mini-shell/internal/parse"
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
		// Nothing can execute yet; milestones 3 and 4 fill this in with
		// external commands and builtins. Until then every command "fails"
		// the way an unknown command will keep failing forever.
		fmt.Fprintf(errOut, "minish: command not found: %s\n", tokens[0])
	}
}
