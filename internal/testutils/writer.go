package testutils

import (
	"errors"
	"io"
)

var ErrWrite = errors.New("write error")

type FailWriter struct {
	Fail bool
	w    io.Writer
}

var _ io.Writer = (*FailWriter)(nil)

func NewFailWriter(w io.Writer) *FailWriter {
	return &FailWriter{
		Fail: false,
		w:    w,
	}
}

func (w *FailWriter) Write(p []byte) (int, error) {
	if w.Fail {
		return 0, ErrWrite
	}
	return w.w.Write(p)
}
