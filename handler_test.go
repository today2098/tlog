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
	t.Run("Record layout", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "No attributes writes only the header line",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message")
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] message\n",
			},
			{
				Name: "Attributes are written one per line in order",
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
				Name: "Multiline message continues with vertical bars",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("line1\nline2", "a", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] line1
  | line2
  a: x
`,
			},
			{
				Name: "Empty message leaves trailing space",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("", "a", "x")
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] \n  a: x\n",
			},
			{
				Name: "Zero time omits timestamp",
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
				Name: "Zero attribute is omitted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.LogAttrs(context.Background(), slog.LevelInfo, "message", slog.Attr{}, slog.String("a", "x"))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a: x
`,
			},
			{
				Name: "Records are written without blank lines between them",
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
		})
	})

	t.Run("Level", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "Standard level names are padded to 5 characters",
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
				Name: "Custom level names include the offset",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithLevel(slog.Level(-100))))
					ctx := context.Background()
					logger.Log(ctx, slog.LevelDebug-1, "message")
					logger.Log(ctx, slog.LevelInfo-1, "message")
					logger.Log(ctx, slog.LevelInfo+1, "message")
					logger.Log(ctx, slog.LevelWarn+1, "message")
					logger.Log(ctx, slog.LevelError+100, "message")
				},
				Want: `2000-01-01T00:00:00.000Z [DEBUG-1] message
2000-01-01T00:00:00.000Z [DEBUG+3] message
2000-01-01T00:00:00.000Z [INFO+1] message
2000-01-01T00:00:00.000Z [WARN+1] message
2000-01-01T00:00:00.000Z [ERROR+100] message
`,
			},
			{
				Name: "Default level is info",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Debug("debug")
					logger.Log(context.Background(), slog.LevelInfo-1, "below info")
					logger.Info("info")
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] info\n",
			},
			{
				Name: "WithLevel drops records below the level",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithLevel(slog.LevelWarn)))
					logger.Info("info")
					logger.Log(context.Background(), slog.LevelWarn-1, "below warn")
					logger.Warn("warn")
				},
				Want: "2000-01-01T00:00:00.000Z [WARN ] warn\n",
			},
			{
				Name: "WithLevel(nil) falls back to info",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithLevel(nil)))
					logger.Debug("debug")
					logger.Log(context.Background(), slog.LevelInfo-1, "below info")
					logger.Info("info")
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] info\n",
			},
			{
				Name: "Enabled is true at or above the level",
				F: func(t *testing.T, _ io.Writer) {
					h := tlog.NewHandler(io.Discard, tlog.WithLevel(slog.LevelWarn))
					ctx := context.Background()

					assert.False(t, h.Enabled(ctx, slog.LevelWarn-1))
					assert.True(t, h.Enabled(ctx, slog.LevelWarn))
					assert.True(t, h.Enabled(ctx, slog.LevelError))
				},
			},
			{
				Name: "LevelVar changes take effect immediately",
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

	t.Run("Key", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "Plain key is written as is",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "key", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  key: x
`,
			},
			{
				Name: "Printable non-ASCII key is written as is",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "キー", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  キー: x
`,
			},
			{
				Name: "Empty key is quoted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  "": x
`,
			},
			{
				Name: "Leading double quote is quoted and escaped",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "\"key", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  "\"key": x
`,
			},
			{
				Name: "Leading vertical bar is quoted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "|key", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  "|key": x
`,
			},
			{
				Name: "Invalid UTF-8 is quoted and escaped",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "key\xff", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  "key\xff": x
`,
			},
			{
				Name: "Space is quoted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "key with space", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  "key with space": x
`,
			},
			{
				Name: "Newline is quoted and escaped",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "key\nwith\nnewline", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  "key\nwith\nnewline": x
`,
			},
			{
				Name: "Control character is quoted and escaped",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "key\x01with\x02control", "x")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  "key\x01with\x02control": x
`,
			},
		})
	})

	t.Run("Value", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "Scalars are written unquoted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						slog.Bool("bool", true),
						slog.String("string", "xyz"),
						slog.String("string_with_space", "string with space"),
						slog.Int("int", -1),
						slog.Uint64("uint64", math.MaxUint64),
						slog.Float64("float64", 1.5),
						slog.Float64("float64_exp", 1e21),
						slog.Duration("duration", 1500*time.Millisecond),
						slog.Time("utc", time.Date(2001, 2, 3, 4, 5, 6, 7e6, time.UTC)),
						slog.Time("jst", time.Date(2001, 2, 3, 4, 5, 6, 7e6, time.FixedZone("JST", 9*60*60))),
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  bool: true
  string: xyz
  string_with_space: string with space
  int: -1
  uint64: 18446744073709551615
  float64: 1.5
  float64_exp: 1e+21
  duration: 1.5s
  utc: 2001-02-03T04:05:06.007Z
  jst: 2001-02-03T04:05:06.007+09:00
`,
			},
			{
				Name: "Empty string leaves trailing space",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "a", "")
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] message\n  a: \n",
			},
			{
				Name: "TextAppender and TextMarshaler use AppendText and MarshalText",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"text_appender", &testutils.TextAppender{},
						"text_marshaler", &testutils.TextMarshaler{},
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  text_appender: text
  text_marshaler: text
`,
			},
			{
				Name: "[]byte is quoted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"bytes", []byte("abcde"),
						"bytes_non_ascii", []byte("あいうえお"),
						"bytes_newline", []byte{'x', '\n', 'y'},
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  bytes: "abcde"
  bytes_non_ascii: "あいうえお"
  bytes_newline: "x\ny"
`,
			},
			{
				Name: "Other types are formatted with %+v",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"struct", struct {
							A string
							B int
						}{"a", 1},
						"map", map[string]any{"A": "a", "B": 1},
						"stringer", &testutils.PtrStringer{
							S: "xyz",
						},
						"error", errors.New("boom"),
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  struct: {A:a B:1}
  map: map[A:a B:1]
  stringer: xyz
  error: boom
`,
			},
			{
				Name: "nil and nil pointers are written as <nil>",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"nil", nil,
						"nil_pointer", (*int)(nil),
						"nil_text_appender", (*testutils.TextAppender)(nil),
						"nil_text_marshaler", (*testutils.TextMarshaler)(nil),
						"nil_stringer", (*testutils.PtrStringer)(nil),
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
				Name: "TextAppender and TextMarshaler errors are prefixed with !ERROR",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"text_appender_error", &testutils.ErrorTextAppender{},
						"text_marshaler_error", &testutils.ErrorTextMarshaler{},
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  text_appender_error: !ERROR: boom
  text_marshaler_error: !ERROR: boom
`,
			},
			{
				Name: "TextAppender and TextMarshaler panics are prefixed with !PANIC",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"text_appender_panic", &testutils.PanicTextAppender{},
						"text_marshaler_panic", &testutils.PanicTextMarshaler{},
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  text_appender_panic: !PANIC: boom
  text_marshaler_panic: !PANIC: boom
`,
			},
		})
	})

	t.Run("Multiline value", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "Lines are written below the key with vertical bars",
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
				Name: "Non-string value is also split into lines",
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
			{
				Name: "Lines are indented one level below the key in nested groups",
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
				Name: "Empty lines are not omitted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "a", "line1\n")
					logger.Info("message", "a", "\n")
					logger.Info("message", "a", "line1\n\nline3")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a:
    | line1
    | 
2000-01-01T00:00:00.000Z [INFO ] message
  a:
    | 
    | 
2000-01-01T00:00:00.000Z [INFO ] message
  a:
    | line1
    | 
    | line3
`,
			},
			{
				Name: "CRLF keeps carriage return",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message", "a", "line1\r\nline2")
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] message\n  a:\n    | line1\r\n    | line2\n",
			},
		})
	})

	t.Run("Group", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "Attributes are indented below the group name",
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
				Name: "Nested groups are indented one level each",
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
				Name: "Group without attributes is omitted",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"a", "x",
						slog.Group("empty"),
						slog.Group("g", slog.Group("h", slog.Group("i"))),
						"b", "y",
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  a: x
  b: y
`,
			},
			{
				Name: "Inline group is flattened",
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
				Name: "Group name is quoted like a key",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.WithGroup("g with blank").Info("message", slog.Group("h with blank", "k", "x"))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  "g with blank":
    "h with blank":
      k: x
`,
			},
			{
				Name: "LogValuer resolving to a group is written as a group",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w))
					logger.Info("message",
						"group_valuer", testutils.GroupLogValuer{},
						"chain_valuer", testutils.ChainLogValuer{},
						slog.Group("g", "group_valuer", testutils.GroupLogValuer{}),
					)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  group_valuer:
    a: x
  chain_valuer:
    a: x
  g:
    group_valuer:
      a: x
`,
			},
		})
	})

	t.Run("WithAttrs and WithGroup", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "WithAttrs attributes come before record attributes",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w).WithAttrs([]slog.Attr{slog.Int("a", 1), slog.Group("g", "b", 2)})
					logger := slog.New(h)
					logger.Info("message1")
					logger.Info("message2", "c", 3)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message1
  a: 1
  g:
    b: 2
2000-01-01T00:00:00.000Z [INFO ] message2
  a: 1
  g:
    b: 2
  c: 3
`,
			},
			{
				Name: "WithGroup nests record attributes",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w).WithGroup("g")
					logger := slog.New(h)
					logger.Info("message", "a", 1)
					logger.Info("message2", slog.Group("h", "b", 2))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] message
  g:
    a: 1
2000-01-01T00:00:00.000Z [INFO ] message2
  g:
    h:
      b: 2
`,
			},
			{
				Name: "WithAttrs adds attributes to the current group",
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
				Name: "Repeated WithGroup and WithAttrs calls accumulate",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w).WithGroup("g").WithGroup("h").WithAttrs([]slog.Attr{slog.Int("a", 1)}).WithAttrs([]slog.Attr{slog.Int("b", 2)})
					logger := slog.New(h)
					logger.Info("message")
					logger.Info("message", "c", 3)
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
      c: 3
`,
			},
			{
				Name: "WithGroup without attributes is omitted",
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
				Name: "WithGroup still applies after WithAttrs with only empty groups",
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
				Name: "Empty WithAttrs and WithGroup return the same handler",
				F: func(t *testing.T, w io.Writer) {
					h := tlog.NewHandler(w)
					assert.Same(t, h, h.WithAttrs(nil))
					assert.Same(t, h, h.WithAttrs([]slog.Attr{}))
					assert.Same(t, h, h.WithGroup(""))
				},
			},
			{
				Name: "Sibling handlers from WithAttrs are independent",
				F: func(t *testing.T, w io.Writer) {
					parent := slog.New(tlog.NewHandler(w)).With("a", 1).With("b", 2).With("c", 3)
					child1 := parent.With("d", 4)
					child2 := parent.With("e", 5)

					parent.Info("parent")
					child1.Info("child1")
					child2.Info("child2")
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] parent
  a: 1
  b: 2
  c: 3
2000-01-01T00:00:00.000Z [INFO ] child1
  a: 1
  b: 2
  c: 3
  d: 4
2000-01-01T00:00:00.000Z [INFO ] child2
  a: 1
  b: 2
  c: 3
  e: 5
`,
			},
			{
				Name: "Sibling handlers from WithGroup are independent",
				F: func(t *testing.T, w io.Writer) {
					parent := slog.New(tlog.NewHandler(w)).WithGroup("g").WithGroup("h").WithGroup("i")
					child1 := parent.WithGroup("j")
					child2 := parent.WithGroup("k")

					parent.Info("parent", "a", 1)
					child1.Info("child1", "a", 2)
					child2.Info("child2", "a", 3)
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] parent
  g:
    h:
      i:
        a: 1
2000-01-01T00:00:00.000Z [INFO ] child1
  g:
    h:
      i:
        j:
          a: 2
2000-01-01T00:00:00.000Z [INFO ] child2
  g:
    h:
      i:
        k:
          a: 3
`,
			},
		})
	})

	t.Run("Option", func(t *testing.T) {
		testutils.RunOutputTests(t, []*testutils.OutputTest{
			{
				Name: "WithIndent sets the number of spaces per level",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.WithIndent(4)))
					logger.Info("line1\nline2", slog.Group("g", "a", "line1\nline2"))
				},
				Want: `2000-01-01T00:00:00.000Z [INFO ] line1
    | line2
    g:
        a:
            | line1
            | line2
`,
			},
			{
				Name: "WithIndent applies to WithAttrs and WithGroup",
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
				Name: "AddSource(true) writes file and line before the level",
				F: func(t *testing.T, _ io.Writer) {
					var buf bytes.Buffer
					logger := slog.New(tlog.NewHandler(&buf, tlog.AddSource(true)))

					_, file, line, ok := runtime.Caller(0)
					require.True(t, ok)
					logger.Info("message", "a", "x") // NOTE: Keep this call two lines below runtime.Caller.

					t.Logf("Actual written:\n%s\n", buf.String())

					want := fmt.Sprintf("2000-01-01T00:00:00.000Z %s:%d [INFO ] message\n  a: x\n", file, line+2)
					assert.Equal(t, want, buf.String())
				},
			},
			{
				Name: "AddSource(true) omits source when the record has no PC",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.AddSource(true)))
					r := slog.NewRecord(time.Now(), slog.LevelInfo, "message", 0)
					require.NoError(t, logger.Handler().Handle(context.Background(), r))
				},
				Want: "2000-01-01T00:00:00.000Z [INFO ] message\n",
			},
			{
				Name: "JoinHandlerOptions applies options in order",
				F: func(t *testing.T, w io.Writer) {
					logger := slog.New(tlog.NewHandler(w, tlog.JoinHandlerOptions(
						tlog.WithIndent(4),
						tlog.WithLevel(slog.LevelWarn),
						tlog.WithIndent(1),
					)))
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

	t.Run("Write error", func(t *testing.T) {
		t.Run("Error on flush is returned and next record is written cleanly", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := &testutils.FailWriter{Fail: true}
				h := tlog.NewHandler(w)
				ctx := context.Background()

				err := h.Handle(ctx, slog.NewRecord(time.Now(), slog.LevelInfo, "message1", 0))
				require.ErrorIs(t, err, testutils.ErrWrite)

				w.Fail = false
				err = h.Handle(ctx, slog.NewRecord(time.Now(), slog.LevelInfo, "message2", 0))
				require.NoError(t, err)

				assert.Equal(t, "2000-01-01T00:00:00.000Z [INFO ] message2\n", w.Buf.String())
			})
		})

		t.Run("Error before flush is returned and next record is written cleanly", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := &testutils.FailWriter{Fail: true}
				h := tlog.NewHandler(w)
				ctx := context.Background()

				r := slog.NewRecord(time.Now(), slog.LevelInfo, "message1", 0)
				r.AddAttrs(slog.String("key", strings.Repeat("x", 8192)))
				err := h.Handle(ctx, r)
				require.ErrorIs(t, err, testutils.ErrWrite)

				w.Fail = false
				err = h.Handle(ctx, slog.NewRecord(time.Now(), slog.LevelInfo, "message2", 0))
				require.NoError(t, err)

				assert.Equal(t, "2000-01-01T00:00:00.000Z [INFO ] message2\n", w.Buf.String())
			})
		})
	})

	t.Run("Concurrency", func(t *testing.T) {
		const n = 100

		splitRecords := func(s string) []string {
			var records []string
			reHeader := regexp.MustCompile(`^2000-01-01T\d{2}:\d{2}:\d{2}\.\d{3}Z `)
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

		t.Run("Parent and derived handlers can log concurrently", func(t *testing.T) {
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

		t.Run("Handlers can be derived while the parent is logging", func(t *testing.T) {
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
