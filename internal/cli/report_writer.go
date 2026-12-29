package cli

import (
	"errors"
	"io"
)

// reportWriter retains the first failure across a multi-line report.
type reportWriter struct {
	dest io.Writer
	err  error
}

func (w *reportWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	n, err := w.dest.Write(p)
	if err == nil && n != len(p) {
		err = io.ErrShortWrite
	}
	w.err = err
	return n, err
}

var errStdout = errors.New("could not write to stdout; verify any changes before retrying")

// stdoutWriter stops at the first failed write. A writer error may include
// private data, so only expose a fixed diagnostic to command handlers.
type stdoutWriter struct{ reportWriter }

func (w *stdoutWriter) Write(p []byte) (int, error) {
	n, err := w.reportWriter.Write(p)
	if err != nil {
		return n, errStdout
	}
	return n, nil
}
