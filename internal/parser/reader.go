package parser

import (
	"bufio"
	"io"
)

// reader reads the text of one record at a time.
type reader struct {
	r    *bufio.Reader
	buf  []byte
	line int
}

func newReader(r io.Reader) *reader {
	return &reader{
		r:    bufio.NewReader(r),
		buf:  make([]byte, 0, 1024),
		line: 0,
	}
}

func (r *reader) next() ([]byte, int, error) {
	r.buf = r.buf[:0]
	line := r.line + 1

	for {
		chunk, err := r.r.ReadSlice('\n')
		r.buf = append(r.buf, chunk...)
		if err == bufio.ErrBufferFull {
			continue
		}
		if err == io.EOF {
			if len(r.buf) > 0 {
				r.line++
				break
			}
			return nil, 0, io.EOF
		}
		if err != nil {
			return nil, 0, err
		}
		r.line++

		b, err := r.r.Peek(1)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, err
		}
		if b[0] != ' ' {
			break
		}
	}

	return r.buf, line, nil
}
