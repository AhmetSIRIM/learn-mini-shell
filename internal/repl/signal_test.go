package repl

import (
	"os"
	"os/signal"
	"syscall"
	"testing"
	"time"
)

// The strongest possible assertion: deliver a real SIGINT to ourselves.
// If the shield does not work, the whole test binary dies here, which is
// exactly what would happen to the shell on Ctrl-C.
func TestIgnoreInterruptsShieldsTheShellFromSIGINT(t *testing.T) {
	IgnoreInterrupts()
	defer signal.Reset(syscall.SIGINT)

	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatalf("could not signal self: %v", err)
	}
	// Delivery is asynchronous; give the runtime a moment.
	time.Sleep(100 * time.Millisecond)
}
