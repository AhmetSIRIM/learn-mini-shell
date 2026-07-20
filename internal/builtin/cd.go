package builtin

import (
	"fmt"
	"io"
	"os"
)

// cd is the canonical MUST-be-a-builtin: a working directory belongs to a
// process, and a child changing its own cwd evaporates when the child
// exits. Only code running in the shell's process can move the shell.
// TODO: cd - (previous directory) and CDPATH as deeper exercises.
func cd(argv []string, _, _ io.Writer) error {
	switch len(argv) {
	case 1:
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("cd: cannot resolve home: %w", err)
		}
		return os.Chdir(home)
	case 2:
		return os.Chdir(argv[1])
	default:
		return fmt.Errorf("cd: too many arguments")
	}
}
