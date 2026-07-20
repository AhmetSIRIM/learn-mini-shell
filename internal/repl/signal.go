package repl

import (
	"os"
	"os/signal"
	"syscall"
)

// IgnoreInterrupts makes the shell survive Ctrl-C while its children
// still die from it. The terminal sends SIGINT to the whole foreground
// process group, and minish creates no process groups, so shell and
// child receive it together.
//
// The mechanism matters: signal.Notify (catch and drop), NOT
// signal.Ignore. A SIG_IGN disposition survives exec and the children
// would inherit immunity, making Ctrl-C unable to stop even a runaway
// cat; a caught handler is reset to default in the child by exec, so
// the child stays mortal. The channel is buffered and never drained on
// purpose: the runtime's send is non-blocking, extra signals just drop.
// TODO: job control. Real shells put each pipeline in its own process
//  group (setpgid), hand it the terminal via tcsetpgrp, and juggle
//  SIGTSTP/SIGCONT for fg/bg; without that minish cannot offer Ctrl-Z,
//  fg, bg, or &.
func IgnoreInterrupts() {
	signal.Notify(make(chan os.Signal, 1), syscall.SIGINT)
}
