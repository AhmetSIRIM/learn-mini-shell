package builtin

import (
	"fmt"
	"io"
	"strings"
)

// echo exists as a builtin mostly for speed (no fork for the most common
// command) and consistency; unlike cd it would also work as an external.
// TODO: the -n flag and escape handling; real echo is famously
//  unportable, which is why printf is the recommended tool in scripts.
func echo(argv []string, out, _ io.Writer) error {
	_, err := fmt.Fprintln(out, strings.Join(argv[1:], " "))
	return err
}
