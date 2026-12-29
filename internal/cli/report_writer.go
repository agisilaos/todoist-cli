package cli

import "io"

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
