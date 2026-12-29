package tlog

import (
	"bytes"
	"sync"
)

const maxBufferSize = 16 << 10 // 16 KiB

// formatBuffer holds the buffers used to format one record.
type formatBuffer struct {
	out     bytes.Buffer
	scratch []byte // temporary space for encoding
}

var formatBufferPool = sync.Pool{
	New: func() any {
		return &formatBuffer{scratch: make([]byte, 0, 1024)}
	},
}

func (b *formatBuffer) free() {
	if b.out.Cap() > maxBufferSize {
		return
	}
	b.out.Reset()
	formatBufferPool.Put(b)
}
