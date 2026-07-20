// Command minish is a minimal interactive shell built for learning.
package main

import (
	"fmt"
	"os"

	"github.com/AhmetSIRIM/learn-mini-shell/internal/repl"
)

// main only binds the real terminal to the loop; all logic lives in
// internal packages so it stays reachable by tests.
func main() {
	if err := repl.Run(os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "minish: %v\n", err)
		os.Exit(1)
	}
}
