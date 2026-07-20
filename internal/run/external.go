// Package run executes commands on behalf of the shell.
package run

import (
	"io"
	"os/exec"
)

// External resolves argv[0] on PATH and runs it with the given stdio.
//
// LookPath is called explicitly even though exec.Command would do it
// internally: the shell must distinguish "no such command" (a lookup
// failure the shell phrases itself) from "the command ran and failed"
// (the child already wrote its own stderr). The Cmd is built as a struct
// literal so Args keeps the name the user typed as argv[0], the Unix
// convention exec.Command(path, ...) would silently replace with the
// absolute path.
// TODO: under the hood this is fork/exec via syscall.StartProcess; tracing
//  that path is a good exercise.
func External(argv []string, stdin io.Reader, stdout, stderr io.Writer) error {
	path, err := exec.LookPath(argv[0])
	if err != nil {
		return err
	}
	cmd := &exec.Cmd{
		Path:   path,
		Args:   argv,
		Stdin:  stdin,
		Stdout: stdout,
		Stderr: stderr,
	}
	return cmd.Run()
}
