package run

import (
	"io"
	"os"

	"github.com/AhmetSIRIM/learn-mini-shell/internal/parse"
)

// Stdio opens the files a Command asks for and returns the effective
// stdio plus a cleanup that closes whatever was opened. The parser only
// RECORDED the redirects; the evaluator performs them, so a syntax-valid
// line with an unopenable file fails here, at run time, the same split
// real shells have.
//
// 0644 and truncate-vs-append come straight from what `>` and `>>` mean
// in sh; the umask trims the mode bits at creation.
func Stdio(cmd parse.Command, in io.Reader, out io.Writer) (io.Reader, io.Writer, func(), error) {
	var opened []*os.File
	cleanup := func() {
		for _, f := range opened {
			f.Close()
		}
	}
	if cmd.InPath != "" {
		f, err := os.Open(cmd.InPath)
		if err != nil {
			return nil, nil, nil, err
		}
		opened = append(opened, f)
		in = f
	}
	if cmd.OutPath != "" {
		flags := os.O_WRONLY | os.O_CREATE
		if cmd.AppendOut {
			flags |= os.O_APPEND
		} else {
			flags |= os.O_TRUNC
		}
		f, err := os.OpenFile(cmd.OutPath, flags, 0o644)
		if err != nil {
			cleanup()
			return nil, nil, nil, err
		}
		opened = append(opened, f)
		out = f
	}
	return in, out, cleanup, nil
}
