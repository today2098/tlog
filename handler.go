// Package tlog provides a [slog.Handler] that formats log records as human-readable text,
// using indentation to show the nesting of attributes groups.
package tlog

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"log/slog"
	"slices"
	"sync"
	"time"
)

const defaultLevel = slog.LevelInfo

// Handler is a [slog.Handler] that writes [slog.Record] to an [io.Writer] as human-readable text,
// indenting attributes according to the nesting depth of their groups.
//
// The implementation follows the [slog-handler-guide].
//
// [slog-handler-guide]: https://go.dev/s/slog-handler-guide
type Handler struct {
	level        slog.Leveler
	timeLayout   string
	addSource    bool
	indentUnit   string
	strict       bool
	preformatted []byte
	nGroups      int
	groups       []string
	mu           *sync.Mutex
	w            io.Writer
	out          *bufio.Writer
}

var _ slog.Handler = (*Handler)(nil)

// HandlerOption is a function that configures a [Handler].
type HandlerOption func(*Handler)

// NewHandler creates a [Handler] that writes to w with the given [HandlerOption].
func NewHandler(w io.Writer, opts ...HandlerOption) *Handler {
	h := &Handler{
		level:        defaultLevel,
		timeLayout:   time.RFC3339,
		addSource:    false,
		indentUnit:   "  ",
		strict:       false,
		preformatted: make([]byte, 0),
		nGroups:      0,
		groups:       make([]string, 0),
		mu:           &sync.Mutex{},
		w:            w,
		out:          bufio.NewWriter(w),
	}

	for _, opt := range opts {
		opt(h)
	}

	return h
}

func (h *Handler) clone() *Handler {
	return &Handler{
		level:        h.level,
		timeLayout:   h.timeLayout,
		addSource:    h.addSource,
		indentUnit:   h.indentUnit,
		strict:       h.strict,
		preformatted: slices.Clip(h.preformatted),
		nGroups:      h.nGroups,
		groups:       slices.Clip(h.groups),
		mu:           h.mu,
		w:            h.w,
		out:          h.out,
	}
}

// WithAttrs returns a new [Handler] whose attributes consistof h's attributes followed by attrs.
func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}

	h2 := h.clone()

	seen := false
	preWrite := func(w io.Writer) (int, error) {
		if seen {
			return 0, nil
		}
		seen = true

		for _, group := range h2.groups {
			if _, err := writeKeyOnly(w, group, h2.indentUnit, h2.nGroups+1); err != nil {
				return 0, err
			}
			h2.nGroups++
		}

		h2.groups = slices.Clip(h2.groups[:0])
		return 0, nil
	}

	buf := bytes.NewBuffer(h2.preformatted)
	depth := h2.nGroups + len(h2.groups) + 1
	for _, attr := range attrs {
		if _, err := writeAttr(buf, attr, h2.indentUnit, depth, preWrite); err != nil {
			_, _ = writeError(buf, err, h2.indentUnit, depth)
			break
		}
	}
	h2.preformatted = slices.Clip(buf.Bytes())

	return h2
}

func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}

	h2 := h.clone()
	h2.groups = slices.Clip(append(h2.groups, name))
	return h2
}

// Enabled reports whether the handler handles records at the given level.
// The handler ignores records whose level is lower.
func (h *Handler) Enabled(_ context.Context, l slog.Level) bool {
	return l >= h.level.Level()
}

// Handle formats its argument [slog.Record] as text, indenting attributes according to their group nesting.
func (h *Handler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if err := h.handle(h.out, r); err != nil {
		h.out.Reset(h.w)
		return err
	}

	if err := h.out.Flush(); err != nil {
		h.out.Reset(h.w)
		return err
	}

	return nil
}

func (h *Handler) handle(w io.Writer, r slog.Record) error {
	// Timestamp
	if !r.Time.IsZero() {
		if _, err := colorTimestamp.Fprint(w, r.Time.Format(h.timeLayout)); err != nil {
			return err
		}

		if _, err := io.WriteString(w, " "); err != nil {
			return err
		}
	}

	// Source
	src := r.Source()
	if h.addSource && src != nil {
		if _, err := colorSource.Fprintf(w, "%s:%d", src.File, src.Line); err != nil {
			return err
		}

		if _, err := io.WriteString(w, " "); err != nil {
			return err
		}
	}

	// Level
	if _, err := writeLevel(w, r.Level); err != nil {
		return err
	}

	if _, err := io.WriteString(w, " "); err != nil {
		return err
	}

	// Message
	if _, err := io.WriteString(w, r.Message); err != nil {
		return err
	}

	if _, err := io.WriteString(w, "\n"); err != nil {
		return err
	}

	// Preformatted
	if _, err := w.Write(h.preformatted); err != nil {
		return err
	}

	// Attributes
	if r.NumAttrs() == 0 {
		return nil
	}

	seen := false
	preWrite := func(w io.Writer) (int, error) {
		if seen {
			return 0, nil
		}
		seen = true

		n := 0
		for i, group := range h.groups {
			m, err := writeKeyOnly(w, group, h.indentUnit, h.nGroups+i+1)
			if err != nil {
				return 0, err
			}
			n += m
		}

		return n, nil
	}

	var writeAttrErr error
	depth := h.nGroups + len(h.groups) + 1
	r.Attrs(func(a slog.Attr) bool {
		if _, err := writeAttr(w, a, h.indentUnit, depth, preWrite); err != nil {
			writeAttrErr = err
			return false
		}
		return true
	})

	return writeAttrErr
}
