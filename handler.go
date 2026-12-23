// Package tlog provides a [slog.Handler] that formats log records
// as human-readable text, using indentation to show the nesting
// of attributes groups.
package tlog

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"sync"
)

const (
	defaultLevel      = slog.LevelInfo
	defaultTimeLayout = "2006-01-02T15:04:05.000Z07:00"
)

// Handler is a [slog.Handler] that writes [slog.Record] to an [io.Writer]
// as human-readable text, indenting attributes according to the nesting depth
// of their groups.
//
// The implementation follows the [slog-handler-guide].
//
// [slog-handler-guide]: https://go.dev/s/slog-handler-guide
type Handler struct {
	level        slog.Leveler
	timeLayout   string
	addSource    bool
	indentUnit   string
	preformatted []byte
	nGroups      int
	groups       []string
	mu           *sync.Mutex
	w            io.Writer
	out          *bufio.Writer
	buf          []byte
}

var _ slog.Handler = (*Handler)(nil)

// HandlerOption is a function that configures a [Handler].
type HandlerOption func(*Handler)

// NewHandler creates a [Handler] that writes to w with the given [HandlerOption].
func NewHandler(w io.Writer, opts ...HandlerOption) *Handler {
	h := &Handler{
		level:        defaultLevel,
		timeLayout:   defaultTimeLayout,
		addSource:    false,
		indentUnit:   "  ",
		preformatted: make([]byte, 0),
		nGroups:      0,
		groups:       make([]string, 0),
		mu:           &sync.Mutex{},
		w:            w,
		out:          bufio.NewWriter(w),
		buf:          make([]byte, 0, 1024),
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
		preformatted: slices.Clip(h.preformatted),
		nGroups:      h.nGroups,
		groups:       slices.Clip(h.groups),
		mu:           h.mu,
		w:            h.w,
		out:          h.out,
		buf:          h.buf,
	}
}

// WithAttrs returns a new [Handler] whose attributes consist of h's attributes
// followed by attrs.
func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}

	h2 := h.clone()

	seen := false
	preWrite := func(w io.Writer) error {
		if seen {
			return nil
		}
		seen = true

		for _, group := range h2.groups {
			if err := writeKeyOnly(w, group, h2.indentUnit, h2.nGroups+1); err != nil {
				return err
			}
			h2.nGroups++
		}

		h2.groups = slices.Clip(h2.groups[:0])
		return nil
	}

	buf := bytes.NewBuffer(h2.preformatted)
	depth := h2.nGroups + len(h2.groups) + 1
	b := make([]byte, 0, 1024)
	for _, attr := range attrs {
		if err := writeAttr(buf, b, attr, h2.indentUnit, depth, preWrite); err != nil {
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

// Handle formats its argument [slog.Record] as text, indenting attributes
// according to their group nesting.
func (h *Handler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if err := h.handle(h.out, r, h.buf); err != nil {
		h.out.Reset(h.w)
		return err
	}

	if err := h.out.Flush(); err != nil {
		h.out.Reset(h.w)
		return err
	}

	return nil
}

func (h *Handler) handle(w io.Writer, r slog.Record, buf []byte) error {
	// Timestamp
	if !r.Time.IsZero() {
		colorTimestamp.SetWriter(w)

		if _, err := w.Write(r.Time.AppendFormat(buf[:0], h.timeLayout)); err != nil {
			colorTimestamp.UnsetWriter(w)
			return err
		}

		colorTimestamp.UnsetWriter(w)

		if _, err := io.WriteString(w, " "); err != nil {
			return err
		}
	}

	// Source
	if h.addSource {
		src := r.Source()
		if src != nil {
			colorSource.SetWriter(w)

			if _, err := io.WriteString(w, src.File); err != nil {
				colorSource.UnsetWriter(w)
				return err
			}

			if _, err := io.WriteString(w, ":"); err != nil {
				colorSource.UnsetWriter(w)
				return err
			}

			buf = strconv.AppendInt(buf[:0], int64(src.Line), 10)
			if _, err := w.Write(buf); err != nil {
				colorSource.UnsetWriter(w)
				return err
			}

			colorSource.UnsetWriter(w)

			if _, err := io.WriteString(w, " "); err != nil {
				return err
			}
		}
	}

	// Level
	if err := writeLevel(w, buf, r.Level); err != nil {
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
	preWrite := func(w io.Writer) error {
		if seen {
			return nil
		}
		seen = true

		for i, group := range h.groups {
			if err := writeKeyOnly(w, group, h.indentUnit, h.nGroups+i+1); err != nil {
				return err
			}
		}

		return nil
	}

	var writeAttrErr error
	depth := h.nGroups + len(h.groups) + 1
	r.Attrs(func(a slog.Attr) bool {
		if err := writeAttr(w, buf, a, h.indentUnit, depth, preWrite); err != nil {
			writeAttrErr = err
			return false
		}
		return true
	})

	return writeAttrErr
}
