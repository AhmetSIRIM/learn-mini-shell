package builtin

import (
	"fmt"
	"io"
	"os"
)

// pwd prints the shell's own working directory. It pairs with cd: cd
// mutates process-global state, pwd observes it.
func pwd(argv []string, out, _ io.Writer) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, dir)
	return err
}
