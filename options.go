package tlog

import (
	"log/slog"
	"strings"
)

// WithLevel specifies the minimum level of the records to log. If level is
// nil, [slog.LevelInfo] is used.
//
// The default is [slog.LevelInfo].
func WithLevel(level slog.Leveler) HandlerOption {
	return func(h *Handler) {
		if level == nil {
			h.level = defaultLevel
			return
		}
		h.level = level
	}
}

// AddSource specifies whether to write the source position (file:line)
// of the log statement.
//
// The default is false.
func AddSource(enabled bool) HandlerOption {
	return func(h *Handler) {
		h.addSource = enabled
	}
}

// WithIndent specifies the number of spaces per nesting level.
// If indent is less than one, one space is used.
//
// The default is two spaces.
func WithIndent(indent int) HandlerOption {
	return func(h *Handler) {
		if indent < 1 {
			indent = 1
		}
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
