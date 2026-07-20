// Package builtin implements the commands the shell runs in-process.
package builtin

import "io"

// Builtin runs in the SHELL's process. argv includes the command name at
// argv[0], mirroring the external-command convention so dispatch code
// treats both worlds the same.
type Builtin func(argv []string, out, errOut io.Writer) error

// registry maps a command name to its in-process implementation.
//
// A flat map beats an interface-per-builtin here: four functions with one
// shared signature do not earn a type hierarchy. If builtins ever need
// state (aliases, shell options), that is the moment to reconsider.
var registry = map[string]Builtin{
	"cd":   cd,
	"echo": echo,
	"exit": exit,
	"pwd":  pwd,
}

// Lookup reports whether name is a builtin. Dispatch order matters: the
// shell must check builtins BEFORE PATH, both for correctness (cd must not
// spawn a child) and because that is the precedence POSIX specifies.
func Lookup(name string) (Builtin, bool) {
	b, ok := registry[name]
	return b, ok
}
