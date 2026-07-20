package builtin

import (
	"fmt"
	"io"
	"strconv"
)

// ExitRequest is the other MUST-be-a-builtin lesson, expressed as an
// error: exit cannot os.Exit here because deferred cleanup and the repl's
// contract live above this frame. The request travels up the ordinary
// error path and only main, which owns the process, turns it into a real
// exit code.
type ExitRequest struct {
	Code int
}

func (e ExitRequest) Error() string {
	return fmt.Sprintf("exit %d", e.Code)
}

// exit parses the optional status code and asks the loop to stop. A bad
// argument is a plain error, the shell keeps running; matching sh, which
// only exits on a valid (or absent) code.
func exit(argv []string, _, _ io.Writer) error {
	if len(argv) == 1 {
		return ExitRequest{Code: 0}
	}
	code, err := strconv.Atoi(argv[1])
	if err != nil {
		return fmt.Errorf("exit: %s: numeric argument required", argv[1])
	}
	return ExitRequest{Code: code}
}
