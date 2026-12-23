package tlog_test

import (
	"bytes"
	"io"
	"log/slog"
	"maps"
	"testing"
	"testing/slogtest"

	"github.com/stretchr/testify/require"
	"github.com/today2098/tlog"
	"github.com/today2098/tlog/internal/parser"
)

func TestHandler_Slogtest(t *testing.T) {
	tests := []struct {
		name       string
		newHandler func(*bytes.Buffer) func(*testing.T) slog.Handler
		result     func(*bytes.Buffer) func(*testing.T) map[string]any
	}{
		{
			name: "No options",
			newHandler: func(buf *bytes.Buffer) func(t *testing.T) slog.Handler {
				return func(t *testing.T) slog.Handler {
					t.Helper()
					return tlog.NewHandler(buf)
				}
			},
			result: func(buf *bytes.Buffer) func(*testing.T) map[string]any {
				return func(t *testing.T) map[string]any {
					t.Helper()

					t.Logf("Actual written:\n%s\n", buf.String())

					parsed, err := parser.Parse(buf)
					require.NoError(t, err)
					require.NotEmpty(t, parsed)

					prefix, ok := parsed[0][parser.KeyPrefix]
					if ok {
						parsed[0][slog.TimeKey] = prefix
						delete(parsed[0], parser.KeyPrefix)
					}

					attrs, ok := parsed[0][parser.KeyAttrs]
					if ok {
						require.IsType(t, map[string]any{}, attrs)
						delete(parsed[0], parser.KeyAttrs)
						maps.Copy(parsed[0], attrs.(map[string]any))
					}

					return parsed[0]
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			slogtest.Run(t, tt.newHandler(&buf), tt.result(&buf))
		})
	}
}

func BenchmarkHandler(b *testing.B) {
	b.Run("slog.TextHandler", func(b *testing.B) {
		h := slog.NewTextHandler(io.Discard, nil)
		l := slog.New(h)
		b.ResetTimer()
		for b.Loop() {
			l.Info("message",
				"key", "value",
				"key2", 3,
				slog.Group("g", slog.String("key", "value")),
			)
		}
	})

	b.Run("slog.JSONHandler", func(b *testing.B) {
		h := slog.NewJSONHandler(io.Discard, nil)
		l := slog.New(h)
		b.ResetTimer()
		for b.Loop() {
			l.Info("message",
				"key", "value",
				"key2", 3,
				slog.Group("g", slog.String("key", "value")),
			)
		}
	})

	b.Run("tlog.Handler", func(b *testing.B) {
		h := tlog.NewHandler(io.Discard)
		l := slog.New(h)
		b.ResetTimer()
		for b.Loop() {
			l.Info("message",
				"key", "value",
				"key2", 3,
				slog.Group("g", slog.String("key", "value")),
			)
		}
	})

	b.Run("One attribute", func(b *testing.B) {
		h := tlog.NewHandler(io.Discard)
		l := slog.New(h)
		b.ResetTimer()
		for b.Loop() {
			l.Info("message", "key", "value")
		}
	})

	b.Run("String attribute with multiline", func(b *testing.B) {
		h := tlog.NewHandler(io.Discard)
		l := slog.New(h)
		b.ResetTimer()
		for b.Loop() {
			l.Info("message", "key", `line1
line2`)
		}
	})

	b.Run("Group attribute", func(b *testing.B) {
		h := tlog.NewHandler(io.Discard)
		l := slog.New(h)
		b.ResetTimer()
		for b.Loop() {
			l.Info("message", slog.Group("group", "key", "value"))
		}
	})

	b.Run("WithAttrs", func(b *testing.B) {
		h := tlog.NewHandler(io.Discard).WithAttrs([]slog.Attr{slog.String("key", "value")})
		l := slog.New(h)
		b.ResetTimer()
		for b.Loop() {
			l.Info("message", "key", "value")
		}
	})

	b.Run("WithGroup", func(b *testing.B) {
		h := tlog.NewHandler(io.Discard).WithGroup("group")
		l := slog.New(h)
		b.ResetTimer()
		for b.Loop() {
			l.Info("message", "key", "value")
		}
	})
}
