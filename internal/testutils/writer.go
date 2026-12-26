package testutils

import (
	"bytes"
	"errors"
	"io"
)

var ErrWrite = errors.New("write error")

type FailWriter struct {
	Fail bool
	Buf  bytes.Buffer
}

var _ io.Writer = (*FailWriter)(nil)

func (w *FailWriter) Write(p []byte) (int, error) {
	if w.Fail {
		return 0, ErrWrite
	}
	return w.Buf.Write(p)
}

type ShortWriter struct {
	Short bool
	Buf   bytes.Buffer
}

func (w *ShortWriter) Write(p []byte) (int, error) {
	if w.Short {
		return min(len(p), len(p)/2+1), nil
	}
	return w.Buf.Write(p)
}
