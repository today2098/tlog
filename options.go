package tlog

import (
	"log/slog"
	"strings"
)

// WithLevel specifies the minimum record level that will be logged.
//
// If level is nil, or if WithLevel is not used, the handler uses
// [slog.LevelInfo].
func WithLevel(level slog.Leveler) HandlerOption {
	return func(h *Handler) {
		if level == nil {
			h.level = defaultLevel
			return
		}
		h.level = level
	}
}

// AddSource specifies whether the handler computes the source code position
// of the log statement.
//
// If AddSource is not used, the source position is not written.
func AddSource(enabled bool) HandlerOption {
	return func(h *Handler) {
		h.addSource = enabled
	}
}

// WithIndent specifies the number of spaces per nesting level.
// Use at least one, or nesting is not visible in the output.
//
// Default is two spaces.
func WithIndent(indent int) HandlerOption {
	return func(h *Handler) {
		h.indentUnit = strings.Repeat(" ", indent)
	}
}

// JoinHandlerOptions combines opts into one [HandlerOption] that applies them
// in order.
func JoinHandlerOptions(opts ...HandlerOption) HandlerOption {
	return func(h *Handler) {
		for _, opt := range opts {
			opt(h)
		}
	}
}
