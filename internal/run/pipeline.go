package run

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/AhmetSIRIM/learn-mini-shell/internal/parse"
)

// Pipeline runs stages concurrently with each stdout feeding the next
// stdin through an OS pipe. Concurrency is not an optimization here, it
// is the semantics: `yes | head` only terminates because head can exit
// while yes is still writing.
//
// The most instructive line in this file is the parent closing its pipe
// fds after starting the children. Every fd is duplicated into the child
// at fork time; if the parent kept its write ends open, readers would
// never see EOF and pipelines like `ls | wc` would hang forever. Shell
// bugs of exactly this shape are a classic.
//
// Status follows bash's default: only the last stage's error is
// returned, earlier failures (including SIGPIPE deaths, the normal fate
// of a producer whose consumer quit) are discarded.
// TODO: pipefail semantics and $PIPESTATUS as a deeper exercise.
// TODO (Assumption): stage lookup is fail-fast, nothing starts if any
//  argv[0] is missing; bash instead starts the healthy stages and lets
//  them run against a dead neighbor.
func Pipeline(stages []parse.Command, in io.Reader, out, errOut io.Writer) error {
	paths := make([]string, len(stages))
	for i, st := range stages {
		p, err := exec.LookPath(st.Argv[0])
		if err != nil {
			return fmt.Errorf("%s: %w", st.Argv[0], err)
		}
		paths[i] = p
	}

	cmds := make([]*exec.Cmd, len(stages))
	var parentFDs []*os.File
	closeParentFDs := func() {
		for _, f := range parentFDs {
			f.Close()
		}
		parentFDs = nil
	}
	defer closeParentFDs()

	stageIn := in
	for i, st := range stages {
		var stageOut io.Writer = out
		var nextIn *os.File
		if i < len(stages)-1 {
			r, w, err := os.Pipe()
			if err != nil {
				return err
			}
			parentFDs = append(parentFDs, r, w)
			stageOut, nextIn = w, r
		}
		// A stage's own redirect beats the pipe: `a > f | b` sends a's
		// output to the file while b reads instant EOF (the parent closes
		// the unused write end and no one else holds it).
		stdin, stdout, cleanup, err := Stdio(st, stageIn, stageOut)
		if err != nil {
			return err
		}
		defer cleanup()
		cmds[i] = &exec.Cmd{
			Path:   paths[i],
			Args:   st.Argv,
			Stdin:  stdin,
			Stdout: stdout,
			Stderr: errOut,
		}
		stageIn = nextIn
	}

	started := 0
	for _, cmd := range cmds {
		if err := cmd.Start(); err != nil {
			break
		}
		started++
	}
	// The children own duplicates of every pipe fd now; the parent's
	// copies must go, or readers never see EOF.
	closeParentFDs()

	var last error
	for i := 0; i < started; i++ {
		err := cmds[i].Wait()
		if i == len(cmds)-1 {
			last = err
		}
	}
	if started < len(cmds) {
		return fmt.Errorf("pipeline stage %s failed to start", cmds[started].Args[0])
	}
	return last
}
