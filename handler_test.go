package tlog_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/slogtest"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/today2098/tlog"
	"github.com/today2098/tlog/internal/parser"
	"github.com/today2098/tlog/internal/testutils"
)

func TestHandler(t *testing.T) {
	t.Run("1. Record layout", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "1-1. No attributes",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message")
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] message\n",
			},
			{
				Name: "1-2. One attribute",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "a", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a: x
`,
			},
			{
				Name: "1-3. Multiple attributes keep order",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "a", "x", "b", "y", "c", "z")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a: x
  b: y
  c: z
`,
			},
			{
				Name: "1-4. Multiple records",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message1", "a", "x")
					logger.Info("message2", "b", "y")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message1
  a: x
2000-01-01T00:00:00.000Z [INFO ] message2
  b: y
`,
			},
			{
				Name: "1-5. Zero time omits timestamp",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					r := slog.NewRecord(time.Time{}, slog.LevelInfo, "message", 0)
					r.AddAttrs(slog.String("a", "x"))
					require.NoError(t, logger.Handler().Handle(context.Background(), r))
				},
				Want: `[INFO ] message
  a: x
`,
			},
			{
				Name: "1-6. Empty message",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("", "a", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] 
  a: x
`,
			},
			{
				Name: "1-7. Multiline message is written as is",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("line1\nline2", "a", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] line1
line2
  a: x
`,
			},
		})
	})

	t.Run("2. Levels", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "2-1. Standard levels",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithLevel(slog.LevelDebug)))
					logger.Debug("message")
					logger.Info("message")
					logger.Warn("message")
					logger.Error("message")
				},
				Want: `2000-01-01T00:00:00.000Z [DEBUG] message
2000-01-01T00:00:00.000Z [INFO ] message
2000-01-01T00:00:00.000Z [WARN ] message
2000-01-01T00:00:00.000Z [ERROR] message
`,
			},
			{
				Name: "2-2. Custom levels exceed the padded width",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithLevel(slog.LevelDebug)))
					ctx := context.Background()
					logger.Log(ctx, slog.LevelDebug+2, "message")
					logger.Log(ctx, slog.LevelInfo+2, "message")
					logger.Log(ctx, slog.LevelWarn+2, "message")
					logger.Log(ctx, slog.LevelError+4, "message")
				},
				Want: `2000-01-01T00:00:00.000Z [DEBUG+2] message
2000-01-01T00:00:00.000Z [INFO+2] message
2000-01-01T00:00:00.000Z [WARN+2] message
2000-01-01T00:00:00.000Z [ERROR+4] message
`,
			},
			{
				Name: "2-3. Default level is Info",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Debug("debug")
					logger.Log(context.Background(), slog.LevelInfo-1, "below info")
					logger.Info("info")
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] info\n",
			},
			{
				Name: "2-4. WithLevel filters lower levels",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithLevel(slog.LevelWarn)))
					logger.Info("info")
					logger.Log(context.Background(), slog.LevelWarn-1, "below warn")
					logger.Warn("warn")
				},
				Want: "2000-01-01T00:00:00.000Z [WARN ] warn\n",
			},
			{
				Name: "2-5. WithLevel nil is Info",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithLevel(nil)))
					logger.Debug("debug")
					logger.Log(context.Background(), slog.LevelInfo-1, "below info")
					logger.Info("info")
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] info\n",
			},
			{
				Name: "2-6. Enabled reports the boundary",
				F: func(t *testing.T, _ io.Writer) {
					logger := slog.New(tlog.NewHandler(io.Discard, tlog.WithLevel(slog.LevelWarn)))
					ctx := context.Background()
					h := logger.Handler()
					assert.False(t, h.Enabled(ctx, slog.LevelWarn-1))
					assert.True(t, h.Enabled(ctx, slog.LevelWarn))
					assert.True(t, h.Enabled(ctx, slog.LevelError))
				},
			},
			{
				Name: "2-7. LevelVar is followed after change",
				F: func(t *testing.T, w io.Writer) {
					var level slog.LevelVar
					logger := slog.New(tlog.NewHandler(w, tlog.WithLevel(&level)))

					logger.Debug("debug1")
					level.Set(slog.LevelDebug)
					logger.Debug("debug2")
					level.Set(slog.LevelWarn)
					logger.Info("info1")
					level.Set(slog.LevelInfo)
					logger.Info("info2")
				},
				Want: `2000-01-01T00:00:00.000Z [DEBUG] debug2
2000-01-01T00:00:00.000Z [INFO ] info2
`,
			},
		})
	})

	t.Run("3. Value kinds", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "3-1. Scalar kinds",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						slog.Bool("bool", true),
						slog.String("string", "xyz"),
						slog.Int("int", -1),
						slog.Uint64("uint64", math.MaxUint64),
						slog.Float64("float64", 1.5),
						slog.Float64("float64_exp", 1e21),
						slog.Duration("duration", 1500*time.Millisecond),
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  bool: true
  string: xyz
  int: -1
  uint64: 18446744073709551615
  float64: 1.5
  float64_exp: 1e+21
  duration: 1.5s
`,
			},
			{
				Name: "3-2. Time keeps its location and ignores WithTimeLayout",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithTimeLayout(time.Kitchen)))
					logger.Info("message",
						slog.Time("utc", time.Date(2001, 2, 3, 4, 5, 6, 7e6, time.UTC)),
						slog.Time("jst", time.Date(2001, 2, 3, 4, 5, 6, 7e6, time.FixedZone("JST", 9*60*60))),
					)
				},
				Want: `12:00AM [INFO ] message
  utc: 2001-02-03T04:05:06.007Z
  jst: 2001-02-03T04:05:06.007+09:00
`,
			},
			{
				Name: "3-3. Bytes are quoted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "bytes", []byte("hi"), "bytes_newline", []byte("x\ny"))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  bytes: "hi"
  bytes_newline: "x\ny"
`,
			},
			{
				Name: "3-4. Error",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "err", errors.New("boom"))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  err: boom
`,
			},
			{
				Name: "3-5. Nil values",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"nil", nil,
						"nil_pointer", (*int)(nil),
						"nil_text_appender", (*testutils.TextAppender)(nil),
						"nil_text_marshaler", (*testutils.TextMarshaler)(nil),
						"nil_stringer", (*testutils.StringerPtr)(nil),
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  nil: <nil>
  nil_pointer: <nil>
  nil_text_appender: <nil>
  nil_text_marshaler: <nil>
  nil_stringer: <nil>
`,
			},
			{
				Name: "3-6. TextAppender, TextMarshaler",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"text_appender", &testutils.TextAppender{},
						"text_appender_error", &testutils.TextAppenderE{},
						"text_appender_panic", &testutils.TextAppenderP{},
						"text_marshaler", &testutils.TextMarshaler{},
						"text_marshaler_error", &testutils.TextMarshalerE{},
						"text_marshaler_panic", &testutils.TextMarshalerP{},
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  text_appender: text
  text_appender_error: !ERROR: boom
  text_appender_panic: !PANIC: boom
  text_marshaler: text
  text_marshaler_error: !ERROR: boom
  text_marshaler_panic: !PANIC: boom
`,
			},
			{
				Name: "3-7. Stringer, struct and map",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"stringer", &testutils.StringerPtr{
							S: "string",
						},
						"panic_stringer", testutils.StringerP{},
						"struct", struct {
							A int
							B string
						}{1, "x"},
						"map", map[string]any{"a": 1, "b": "x"},
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  stringer: string
  panic_stringer: %!v(PANIC=String method: boom)
  struct: {A:1 B:x}
  map: map[a:1 b:x]
`,
			},
			{
				Name: "3-8. LogValuer",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "string_valuer", testutils.StringLogValuer{})
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  string_valuer: x
`,
			},
			{
				Name: "3-9. Empty string value leaves trailing space",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "a", "")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a: 
`,
			},
			{
				Name: "3-10. Empty key is written",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  : x
`,
			},
		})
	})

	t.Run("4. Multiline values", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "4-1. String with newline",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "key", "line1\nline2", "next", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  key:
    | line1
    | line2
  next: x
`,
			},
			{
				Name: "4-2. In nested groups",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", slog.Group("g", slog.Group("h", "a", "line1\nline2")))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  g:
    h:
      a:
        | line1
        | line2
`,
			},
			{
				Name: "4-3. Trailing newline writes an empty line",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "a", "line1\n")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a:
    | line1
    | 
`,
			},
			{
				Name: "4-4. Only newline",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "a", "\n")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a:
    | 
    | 
`,
			},
			{
				Name: "4-5. CRLF keeps carriage return",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "a", "line1\r\nline2")
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] message\n  a:\n    | line1\r\n    | line2\n",
			},
			{
				Name: "4-6. Any value formatted with newline",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "err", errors.Join(errors.New("line1"), errors.New("line2")))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  err:
    | line1
    | line2
`,
			},
		})
	})

	t.Run("5. Groups", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "5-1. Basic group",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "before", "x", slog.Group("group", "key", "s", "next", "t"), "after", "y")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  before: x
  group:
    key: s
    next: t
  after: y
`,
			},
			{
				Name: "5-2. Nested groups",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", slog.Group("g", "a", "x", slog.Group("h", slog.Group("i", "b", "y"))))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  g:
    a: x
    h:
      i:
        b: y
`,
			},
			{
				Name: "5-3. Empty group is omitted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "a", "x", slog.Group("empty"), "b", "y")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a: x
  b: y
`,
			},
			{
				Name: "5-4. Group of empty groups is omitted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", slog.Group("g", slog.Group("h", slog.Group("i"))))
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] message\n",
			},
			{
				Name: "5-5. Zero attribute is omitted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.LogAttrs(context.Background(), slog.LevelInfo, "message", slog.Attr{}, slog.String("a", "x"))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a: x
`,
			},
			{
				Name: "5-6. Inline group is flattened",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", slog.Group("", "a", "x"), slog.Group("g", slog.Group("", "b", "y")))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a: x
  g:
    b: y
`,
			},
			{
				Name: "5-7. LogValuer",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"group_valuer", testutils.GroupLogValuer{},
						"chain_valuer", testutils.ChainLogValuer{},
						slog.Group("g",
							"string_valuer", testutils.StringLogValuer{},
							"group_valuer", testutils.GroupLogValuer{},
							"chain_valuer", testutils.ChainLogValuer{},
						),
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  group_valuer:
    a: x
  chain_valuer:
    a: x
  g:
    string_valuer: x
    group_valuer:
      a: x
    chain_valuer:
      a: x
`,
			},
		})
	})

	t.Run("6. WithAttrs and WithGroup", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "6-1. WithAttrs",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w).WithAttrs([]slog.Attr{slog.Int("a", 1), slog.Int("b", 2)})
					logger := slog.New(h)
					logger.Info("message1")
					logger.Info("message2", "aa", 3)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message1
  a: 1
  b: 2
2000-01-01T00:00:00.000Z [INFO ] message2
  a: 1
  b: 2
  aa: 3
`,
			},
			{
				Name: "6-2. WithGroup",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w).WithGroup("g")
					logger := slog.New(h)
					logger.Info("message", "a", 1)
					logger.Info("message2", slog.Group("h", "aa", 2))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  g:
    a: 1
2000-01-01T00:00:00.000Z [INFO ] message2
  g:
    h:
      aa: 2
`,
			},
			{
				Name: "6-3. WithGroup without attributes omits the group",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w).WithGroup("g")
					logger := slog.New(h)
					logger.Info("message1")
					logger.Info("message2", slog.Group("empty"))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message1
2000-01-01T00:00:00.000Z [INFO ] message2
`,
			},
			{
				Name: "6-4. WithGroup, WithAttrs, WithGroup",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w).WithGroup("g").WithAttrs([]slog.Attr{slog.Int("a", 1)}).WithGroup("h")
					logger := slog.New(h)
					logger.Info("message1")
					logger.Info("message2", "aa", 2)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message1
  g:
    a: 1
2000-01-01T00:00:00.000Z [INFO ] message2
  g:
    a: 1
    h:
      aa: 2
`,
			},
			{
				Name: "6-5. Two WithGroup, two WithAttrs",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w).WithGroup("g").WithGroup("h").WithAttrs([]slog.Attr{slog.Int("a", 1)}).WithAttrs([]slog.Attr{slog.Int("b", 2)})
					logger := slog.New(h)
					logger.Info("message")
					logger.Info("message", "aa", 3)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  g:
    h:
      a: 1
      b: 2
2000-01-01T00:00:00.000Z [INFO ] message
  g:
    h:
      a: 1
      b: 2
      aa: 3
`,
			},
			{
				Name: "6-6. Same handler logs repeatedly",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w).WithGroup("g").WithAttrs([]slog.Attr{slog.Int("a", 1)})
					logger := slog.New(h)
					logger.Info("message1", "aa", 2)
					logger.Info("message2", "bb", 3)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message1
  g:
    a: 1
    aa: 2
2000-01-01T00:00:00.000Z [INFO ] message2
  g:
    a: 1
    bb: 3
`,
			},
			{
				Name: "6-7. WithAttrs of only empty groups keeps the group pending",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w).WithGroup("g").WithAttrs([]slog.Attr{slog.Group("empty")})
					logger := slog.New(h)
					logger.Info("message1")
					logger.Info("message2", "a", 1)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message1
2000-01-01T00:00:00.000Z [INFO ] message2
  g:
    a: 1
`,
			},
			{
				Name: "6-8. Sibling handlers from WithAttrs are independent",
				F: func(t *testing.T, w io.Writer) {
					g := tlog.NewHandler(w).WithGroup("g")
					a := g.WithAttrs([]slog.Attr{slog.Int("a", 1)})
					b := g.WithAttrs([]slog.Attr{slog.Int("b", 2)})

					slog.New(a).Info("message1")
					slog.New(b).Info("message2")
					slog.New(g).Info("message3", "c", 3)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message1
  g:
    a: 1
2000-01-01T00:00:00.000Z [INFO ] message2
  g:
    b: 2
2000-01-01T00:00:00.000Z [INFO ] message3
  g:
    c: 3
`,
			},
			{
				Name: "6-9. Sibling handlers from WithGroup are independent",
				F: func(t *testing.T, w io.Writer) {
					g := tlog.NewHandler(w).WithAttrs([]slog.Attr{slog.Int("a", 0)}).WithGroup("g")
					h := g.WithGroup("h")
					i := g.WithGroup("i")

					slog.New(h).Info("message1", "aa", 1)
					slog.New(i).Info("message2", "bb", 2)
					slog.New(g).Info("message3", "cc", 3)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message1
  a: 0
  g:
    h:
      aa: 1
2000-01-01T00:00:00.000Z [INFO ] message2
  a: 0
  g:
    i:
      bb: 2
2000-01-01T00:00:00.000Z [INFO ] message3
  a: 0
  g:
    cc: 3
`,
			},
			{
				Name: "6-10. WithAttrs resolves groups and LogValuer",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w).WithAttrs([]slog.Attr{
						slog.Group("g", "a", "x"),
						slog.Any("group_valuer", testutils.GroupLogValuer{}),
						slog.Any("string_valuer", testutils.StringLogValuer{}),
					})
					logger := slog.New(h)
					logger.Info("message")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  g:
    a: x
  group_valuer:
    a: x
  string_valuer: x
`,
			},
			{
				Name: "6-11. WithAttrs empty and WithGroup empty return the same handler",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w)
					assert.Same(t, h, h.WithAttrs(nil))
					assert.Same(t, h, h.WithAttrs([]slog.Attr{}))
					assert.Same(t, h, h.WithGroup(""))
				},
			},
			{
				Name: "6-12. Logger.With and Logger.WithGroup",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.With("a", 1).WithGroup("g").With("b", 2).Info("message", "c", 3)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a: 1
  g:
    b: 2
    c: 3
`,
			},
		})
	})

	t.Run("7. Options", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "7-1. WithTimeLayout",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithTimeLayout(time.Kitchen)))
					logger.Info("message")
				},
				Want: "12:00AM [INFO ] message\n",
			},
			{
				Name: "7-2. WithTimeLayout empty leaves leading space",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithTimeLayout("")))
					logger.Info("message")
				},
				Want: " [INFO ] message\n",
			},
			{
				Name: "7-3. WithIndent 4",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithIndent(4)))
					logger.Info("message", slog.Group("g", "a", "line1\nline2"))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
    g:
        a:
            | line1
            | line2
`,
			},
			{
				Name: "7-4. WithIndent 0 flattens nesting",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithIndent(0)))
					logger.Info("message", slog.Group("g", "a", "x"))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
g:
a: x
`,
			},
			{
				Name: "7-5. WithIndent applies to WithAttrs and WithGroup",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w, tlog.WithIndent(1)).WithGroup("g").WithAttrs([]slog.Attr{slog.Int("a", 1)}).WithGroup("h")
					logger := slog.New(h)
					logger.Info("message", "b", 2)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
 g:
  a: 1
  h:
   b: 2
`,
			},
			{
				Name: "7-6. AddSource true",
				F: func(t *testing.T, w io.Writer) {
					var buf bytes.Buffer
					logger := slog.New(tlog.NewHandler(&buf, tlog.AddSource(true), tlog.WithTimeLayout(time.Kitchen)))

					_, file, line, ok := runtime.Caller(0)
					require.True(t, ok)
					logger.Info("message", "a", "x")

					Want := fmt.Sprintf("12:00AM %s:%d [INFO ] message\n  a: x\n", file, line+2)

					t.Logf("Actual written:\n%s\n", buf.String())
					assert.Equal(t, Want, buf.String())
				},
			},
			{
				Name: "7-7. AddSource false",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.AddSource(false)))
					logger.Info("message")
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] message\n",
			},
			{
				Name: "7-8. AddSource without PC omits source",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.AddSource(true)))
					r := slog.NewRecord(time.Now(), slog.LevelInfo, "message", 0)
					require.NoError(t, logger.Handler().Handle(context.Background(), r))
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] message\n",
			},
			{
				Name: "7-9. JoinHandlerOptions applies in order",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w,
						tlog.JoinHandlerOptions(tlog.WithIndent(4), tlog.WithLevel(slog.LevelWarn)),
						tlog.WithIndent(1),
					))
					logger.Info("info")
					logger.Warn("warn", slog.Group("g", "a", "x"))
				},
				Want: `2000-01-01T00:00:00.000Z [WARN ] warn
 g:
  a: x
`,
			},
		})
	})

	t.Run("8. Write errors", func(t *testing.T) {
		t.Run("8-1. Error on flush is returned and the handler recovers", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := &testutils.FailWriter{Fail: true}
				logger := slog.New(tlog.NewHandler(w))
				ctx := context.Background()

				err := logger.Handler().Handle(ctx, slog.NewRecord(time.Now(), slog.LevelInfo, "message1", 0))
				require.ErrorIs(t, err, testutils.ErrWrite)

				w.Fail = false
				err = logger.Handler().Handle(ctx, slog.NewRecord(time.Now(), slog.LevelInfo, "message2", 0))
				require.NoError(t, err)

				assert.Equal(t, "2000-01-01T00:00:00.000Z [INFO ] message2\n", w.Buf.String())
			})
		})

		t.Run("8-2. Error in the middle of a large record is returned and the handler recovers", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := &testutils.FailWriter{Fail: true}
				logger := slog.New(tlog.NewHandler(w))
				ctx := context.Background()

				r := slog.NewRecord(time.Now(), slog.LevelInfo, "message1", 0)
				r.AddAttrs(slog.String("key", strings.Repeat("x", 8192)))
				err := logger.Handler().Handle(ctx, r)
				require.ErrorIs(t, err, testutils.ErrWrite)

				w.Fail = false
				err = logger.Handler().Handle(ctx, slog.NewRecord(time.Now(), slog.LevelInfo, "message2", 0))
				require.NoError(t, err)

				assert.Equal(t, "2000-01-01T00:00:00.000Z [INFO ] message2\n", w.Buf.String())
			})
		})

		t.Run("8-3. Short write is an error", func(t *testing.T) {
			w := &testutils.ShortWriter{Short: true}
			h := tlog.NewHandler(w)
			err := h.Handle(context.Background(), slog.NewRecord(time.Now(), slog.LevelInfo, "message", 0))
			require.ErrorIs(t, err, io.ErrShortWrite)
			assert.Equal(t, "", w.Buf.String())
		})
	})

	t.Run("9. Concurrency", func(t *testing.T) {
		const n = 100

		splitRecords := func(s string) []string {
			var records []string
			reHeader := regexp.MustCompile(`^2000-01-01T[0-9:.]+Z `)
			for line := range strings.Lines(s) {
				if reHeader.MatchString(line) || len(records) == 0 {
					records = append(records, line)
					continue
				}
				records[len(records)-1] += line
			}
			return records
		}

		t.Run("9-1. Same handler", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var buf bytes.Buffer
				logger := slog.New(tlog.NewHandler(&buf))

				want := make([]string, 0, n)
				var wg sync.WaitGroup
				for i := range n {
					want = append(want, fmt.Sprintf("2000-01-01T00:00:00.000Z [INFO ] message\n  i: %d\n", i))
					wg.Go(func() {
						logger.Info("message", "i", i)
					})
				}
				wg.Wait()

				t.Logf("Actual written:\n%s\n", buf.String())
				assert.ElementsMatch(t, want, splitRecords(buf.String()))
			})
		})

		t.Run("9-2. Parent and derived handlers", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var buf bytes.Buffer
				parent := slog.New(tlog.NewHandler(&buf))
				child := parent.WithGroup("g").With("a", "x")

				var Want []string
				var wg sync.WaitGroup
				for i := range n {
					if i%2 == 0 {
						Want = append(Want, fmt.Sprintf("2000-01-01T00:00:00.000Z [INFO ] parent\n  i: %d\n", i))
						wg.Go(func() {
							parent.Info("parent", "i", i)
						})
					} else {
						Want = append(Want, fmt.Sprintf("2000-01-01T00:00:00.000Z [INFO ] child\n  g:\n    a: x\n    i: %d\n", i))
						wg.Go(func() {
							child.Info("child", "i", i)
						})
					}
				}
				wg.Wait()

				t.Logf("Actual written:\n%s\n", buf.String())
				assert.ElementsMatch(t, Want, splitRecords(buf.String()))
			})
		})

		t.Run("9-3. WithAttrs while logging", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var buf bytes.Buffer
				parent := slog.New(tlog.NewHandler(&buf).WithGroup("g"))

				var Want []string
				var wg sync.WaitGroup
				for i := range n {
					if i%2 == 0 {
						Want = append(Want, fmt.Sprintf("2000-01-01T00:00:00.000Z [INFO ] parent\n  g:\n    i: %d\n", i))
						wg.Go(func() {
							parent.Info("parent", "i", i)
						})
					} else {
						Want = append(Want, fmt.Sprintf("2000-01-01T00:00:00.000Z [INFO ] child\n  g:\n    k: %d\n", i))
						wg.Go(func() {
							parent.With("k", i).Info("child")
						})
					}
				}
				wg.Wait()

				t.Logf("Actual written:\n%s\n", buf.String())
				assert.ElementsMatch(t, Want, splitRecords(buf.String()))
			})
		})
	})
}

func TestHandler_Slogtest(t *testing.T) {
	tests := []struct {
		Name       string
		newHandler func(*bytes.Buffer) func(*testing.T) slog.Handler
		result     func(*bytes.Buffer) func(*testing.T) map[string]any
	}{
		{
			Name: "No options",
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
		t.Run(tt.Name, func(t *testing.T) {
			var buf bytes.Buffer
			slogtest.Run(t, tt.newHandler(&buf), tt.result(&buf))
		})
	}
}

func BenchmarkHandler(b *testing.B) {
	b.Run("No attributes", func(b *testing.B) {
		f := func(b *testing.B, h slog.Handler) {
			l := slog.New(h)
			b.ResetTimer()
			for b.Loop() {
				l.Info("message")
			}
		}
		b.Run("slog.TextHandler", func(b *testing.B) {
			h := slog.NewTextHandler(io.Discard, nil)
			f(b, h)
		})
		b.Run("slog.JSONHandler", func(b *testing.B) {
			h := slog.NewJSONHandler(io.Discard, nil)
			f(b, h)
		})
		b.Run("tlog.Handler", func(b *testing.B) {
			h := tlog.NewHandler(io.Discard)
			f(b, h)
		})
	})

	b.Run("One attribute", func(b *testing.B) {
		f := func(b *testing.B, h slog.Handler) {
			l := slog.New(h)
			b.ResetTimer()
			for b.Loop() {
				l.Info("message", "a", "x")
			}
		}
		b.Run("slog.TextHandler", func(b *testing.B) {
			h := slog.NewTextHandler(io.Discard, nil)
			f(b, h)
		})
		b.Run("slog.JSONHandler", func(b *testing.B) {
			h := slog.NewJSONHandler(io.Discard, nil)
			f(b, h)
		})
		b.Run("tlog.Handler", func(b *testing.B) {
			h := tlog.NewHandler(io.Discard)
			f(b, h)
		})
	})

	b.Run("Group attribute", func(b *testing.B) {
		f := func(b *testing.B, h slog.Handler) {
			l := slog.New(h)
			b.ResetTimer()
			for b.Loop() {
				l.Info("message", slog.Group("g", "a", "x"))
			}
		}
		b.Run("slog.TextHandler", func(b *testing.B) {
			h := slog.NewTextHandler(io.Discard, nil)
			f(b, h)
		})
		b.Run("slog.JSONHandler", func(b *testing.B) {
			h := slog.NewJSONHandler(io.Discard, nil)
			f(b, h)
		})
		b.Run("tlog.Handler", func(b *testing.B) {
			h := tlog.NewHandler(io.Discard)
			f(b, h)
		})
	})

	b.Run("String attribute with newline", func(b *testing.B) {
		f := func(b *testing.B, h slog.Handler) {
			l := slog.New(h)
			b.ResetTimer()
			for b.Loop() {
				l.Info("message", "key", "line1\nline2")
			}
		}
		b.Run("slog.TextHandler", func(b *testing.B) {
			h := slog.NewTextHandler(io.Discard, nil)
			f(b, h)
		})
		b.Run("slog.JSONHandler", func(b *testing.B) {
			h := slog.NewJSONHandler(io.Discard, nil)
			f(b, h)
		})
		b.Run("tlog.Handler", func(b *testing.B) {
			h := tlog.NewHandler(io.Discard)
			f(b, h)
		})
	})

	b.Run("WithAttrs", func(b *testing.B) {
		f := func(b *testing.B, h slog.Handler) {
			l := slog.New(h)
			b.ResetTimer()
			for b.Loop() {
				l.Info("message", "c", "y")
			}
		}
		b.Run("slog.TextHandler", func(b *testing.B) {
			h := slog.NewTextHandler(io.Discard, nil).WithAttrs([]slog.Attr{slog.String("a", "x"), slog.Int("b", 2)})
			f(b, h)
		})
		b.Run("slog.JSONHandler", func(b *testing.B) {
			h := slog.NewJSONHandler(io.Discard, nil).WithAttrs([]slog.Attr{slog.String("a", "x"), slog.Int("b", 2)})
			f(b, h)
		})
		b.Run("tlog.Handler", func(b *testing.B) {
			h := tlog.NewHandler(io.Discard).WithAttrs([]slog.Attr{slog.String("a", "x"), slog.Int("b", 2)})
			f(b, h)
		})
	})

	b.Run("WithGroup", func(b *testing.B) {
		f := func(b *testing.B, h slog.Handler) {
			l := slog.New(h)
			b.ResetTimer()
			for b.Loop() {
				l.Info("message", "a", "x")
			}
		}
		b.Run("slog.TextHandler", func(b *testing.B) {
			h := slog.NewTextHandler(io.Discard, nil).WithGroup("g")
			f(b, h)
		})
		b.Run("slog.JSONHandler", func(b *testing.B) {
			h := slog.NewJSONHandler(io.Discard, nil).WithGroup("g")
			f(b, h)
		})
		b.Run("tlog.Handler", func(b *testing.B) {
			h := tlog.NewHandler(io.Discard).WithGroup("g")
			f(b, h)
		})
	})
}
