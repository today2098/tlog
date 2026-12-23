package tlog

import (
	"log/slog"
	"strings"
)

// WithLevel specifies the minimum record level that will be logged.
// If level is nil, or if WithLevel is not used, the handler uses [slog.LevelInfo].
func WithLevel(level slog.Leveler) HandlerOption {
	return func(h *Handler) {
		if level == nil {
			h.level = defaultLevel
			return
		}
		h.level = level
	}
}

// WithTimeLayout specifies the layout for the timestamp in the log.
// Default is "2006-01-02T15:04:05.000Z07:00".
func WithTimeLayout(layout string) HandlerOption {
	return func(h *Handler) {
		h.timeLayout = layout
	}
}

// AddSource causes the handler to compute the source code position
// of the log statement.
func AddSource(enabled bool) HandlerOption {
	return func(h *Handler) {
		h.addSource = enabled
	}
}

// WithIndent specifies the number of spaces to use for indentation. Default is two.
func WithIndent(indent int) HandlerOption {
	return func(h *Handler) {
		h.indentUnit = strings.Repeat(" ", indent)
	}
}

// JoinHandlerOptions combines multiple [HandlerOption] into one.
func JoinHandlerOptions(opts ...HandlerOption) HandlerOption {
	return func(h *Handler) {
		for _, opt := range opts {
			opt(h)
		}
	}
}
