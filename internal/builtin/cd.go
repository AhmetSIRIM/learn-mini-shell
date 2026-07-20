package builtin

import (
	"errors"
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
		return chdir(home)
	case 2:
		return chdir(argv[1])
	default:
		return fmt.Errorf("cd: too many arguments")
	}
}

// chdir rephrases the raw *PathError ("chdir /x: ...") into the shell's
// vocabulary: the user typed cd, not chdir, and sh agrees ("cd: /x: No
// such file or directory"). errors.Unwrap peels the syscall wrapper so
// the reason is not stated twice.
func chdir(dir string) error {
	err := os.Chdir(dir)
	if err == nil {
		return nil
	}
	reason := err
	if unwrapped := errors.Unwrap(err); unwrapped != nil {
		reason = unwrapped
	}
	return fmt.Errorf("cd: %s: %v", dir, reason)
}
