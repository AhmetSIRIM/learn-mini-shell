// Command minish is a minimal interactive shell built for learning.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/AhmetSIRIM/learn-mini-shell/internal/builtin"
	"github.com/AhmetSIRIM/learn-mini-shell/internal/repl"
)

// main only binds the real terminal to the loop; all logic lives in
// internal packages so it stays reachable by tests. It is also the only
// place allowed to call os.Exit: an ExitRequest raised by the exit
// builtin unwinds the loop as an error and is granted here, where the
// process is owned.
func main() {
	repl.IgnoreInterrupts()
	err := repl.Run(os.Stdin, os.Stdout, os.Stderr)
	var req builtin.ExitRequest
	if errors.As(err, &req) {
		os.Exit(req.Code)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "minish: %v\n", err)
		os.Exit(1)
	}
}
