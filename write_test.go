package tlog

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/today2098/tlog/internal/testutils"
)

func Test_writeLevel(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		buf     []byte
		level   slog.Level
		want    string
		wantErr bool
	}{
		{
			name:    "DEBUG",
			buf:     []byte("..."),
			level:   slog.LevelDebug,
			want:    "[DEBUG]",
			wantErr: false,
		},
		{
			name:    "INFO",
			buf:     []byte("..."),
			level:   slog.LevelInfo,
			want:    "[INFO ]",
			wantErr: false,
		},
		{
			name:    "WARN",
			buf:     []byte("..."),
			level:   slog.LevelWarn,
			want:    "[WARN ]",
			wantErr: false,
		},
		{
			name:    "ERROR",
			buf:     []byte("..."),
			level:   slog.LevelError,
			want:    "[ERROR]",
			wantErr: false,
		},
		{
			name:    "DEBUG-1",
			buf:     []byte("..."),
			level:   slog.LevelDebug - 1,
			want:    "[DEBUG-1]",
			wantErr: false,
		},
		{
			name:    "INFO-1",
			buf:     []byte("..."),
			level:   slog.LevelInfo - 1,
			want:    "[DEBUG+3]",
			wantErr: false,
		},
		{
			name:    "INFO+1",
			buf:     []byte("..."),
			level:   slog.LevelInfo + 1,
			want:    "[INFO+1]",
			wantErr: false,
		},
		{
			name:    "ERROR+100",
			buf:     []byte("..."),
			level:   slog.LevelError + 100,
			want:    "[ERROR+100]",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeLevel(&buf, tt.buf, tt.level)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written: %q\n", buf.String())
			t.Logf("Actual bytes: %d\n", buf.Len())

			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func Test_writeAttr(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b          []byte
		attr       slog.Attr
		indentUnit string
		depth      int
		preWrite   func(io.Writer, []byte) error
		want       string
		wantErr    bool
	}{
		{
			name: "Any attribute",
			b:    []byte("..."),
			attr: slog.Any("k", struct {
				A string
				B int
			}{"a", 1}),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(_ io.Writer, _ []byte) error { return nil },
			want:       "  k: {A:a B:1}\n",
			wantErr:    false,
		},
		{
			name:       "Bool attribute",
			b:          []byte("..."),
			attr:       slog.Bool("k", true),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(_ io.Writer, _ []byte) error { return nil },
			want:       "  k: true\n",
			wantErr:    false,
		},
		{
			name:       "Duration attribute",
			b:          []byte("..."),
			attr:       slog.Duration("k", 1500*time.Millisecond),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(_ io.Writer, _ []byte) error { return nil },
			want:       "  k: 1.5s\n",
			wantErr:    false,
		},
		{
			name:       "Float64 attribute",
			b:          []byte("..."),
			attr:       slog.Float64("k", 1.5),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(_ io.Writer, _ []byte) error { return nil },
			want:       "  k: 1.5\n",
			wantErr:    false,
		},
		{
			name:       "Int64 attribute",
			b:          []byte("..."),
			attr:       slog.Int64("k", -1),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(_ io.Writer, _ []byte) error { return nil },
			want:       "  k: -1\n",
			wantErr:    false,
		},
		{
			name:       "String attribute",
			b:          []byte("..."),
			attr:       slog.String("k", "string"),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(_ io.Writer, _ []byte) error { return nil },
			want:       "  k: string\n",
			wantErr:    false,
		},
		{
			name:       "String attribute with newline",
			b:          []byte("..."),
			attr:       slog.String("k", "string\nwith newline"),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(_ io.Writer, _ []byte) error { return nil },
			want:       "  k:\n    | string\n    | with newline\n",
			wantErr:    false,
		},
		{
			name:       "Time attribute",
			b:          []byte("..."),
			attr:       slog.Time("k", time.Date(2001, 2, 3, 4, 5, 6, 7e6, time.UTC)),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(_ io.Writer, _ []byte) error { return nil },
			want:       "  k: 2001-02-03T04:05:06.007Z\n",
			wantErr:    false,
		},
		{
			name:       "Uint64 attribute",
			b:          []byte("..."),
			attr:       slog.Uint64("k", math.MaxUint64),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(_ io.Writer, _ []byte) error { return nil },
			want:       "  k: 18446744073709551615\n",
			wantErr:    false,
		},
		{
			name:       "Group attribute",
			b:          []byte("..."),
			attr:       slog.Group("g", slog.String("a", "x"), slog.Int("b", 1)),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(_ io.Writer, _ []byte) error { return nil },
			want:       "  g:\n    a: x\n    b: 1\n",
			wantErr:    false,
		},
		{
			name:       "Write by preWrite",
			b:          []byte("..."),
			attr:       slog.String("k", "v"),
			indentUnit: "  ",
			depth:      1,
			preWrite: func(w io.Writer, b []byte) error {
				_, err := io.WriteString(w, "pre-written\n")
				return err
			},
			want:    "pre-written\n  k: v\n",
			wantErr: false,
		},
		{
			// NOTE: Empty attributes should be ignored.
			name:       "Empty attribute",
			b:          []byte("..."),
			attr:       slog.Attr{},
			indentUnit: "  ",
			depth:      1,
			preWrite: func(w io.Writer, _ []byte) error {
				_, err := io.WriteString(w, "pre-written:\n")
				return err
			},
			want:    "",
			wantErr: false,
		},
		{
			name:       "Empty group attribute",
			b:          []byte("..."),
			attr:       slog.Group("g"),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(_ io.Writer, _ []byte) error { return nil },
			want:       "",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeAttr(&buf, tt.b, tt.attr, tt.indentUnit, tt.depth, tt.preWrite)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written:\n%s\n", buf.String())
			t.Logf("Actual bytes: %d\n", buf.Len())

			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func Test_writeKeyOnly(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b       []byte
		key     string
		indent  string
		depth   int
		want    string
		wantErr bool
	}{
		{
			name:   "Depth 1",
			b:      []byte("..."),
			key:    "k",
			indent: "  ",
			depth:  1,
			want: `  k:
`,
			wantErr: false,
		},
		{
			name:   "Depth 2",
			b:      []byte("..."),
			key:    "k2",
			indent: "  ",
			depth:  2,
			want: `    k2:
`,
			wantErr: false,
		},
		{
			name:   "Space in key",
			b:      []byte("..."),
			key:    "k with space",
			indent: "  ",
			depth:  1,
			want: `  "k with space":
`,
			wantErr: false,
		},
		{
			name: "Newline in key",
			b:    []byte("..."),
			key: `k with
newline`,
			indent: "  ",
			depth:  1,
			want: `  "k with\nnewline":
`,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeKeyOnly(&buf, tt.b, tt.key, tt.indent, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written:\n%s\n", buf.String())
			t.Logf("Actual bytes: %d\n", buf.Len())

			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func Test_writeKeyAndValue(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b          []byte
		key        string
		value      any
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "encoding.TextAppender",
			b:          []byte("..."),
			key:        "k",
			value:      &testutils.TextAppender{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: text\n",
			wantErr:    false,
		},
		{
			name:       "encoding.TextAppender with nil",
			b:          []byte("..."),
			key:        "k",
			value:      (*testutils.TextAppender)(nil),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: <nil>\n",
			wantErr:    false,
		},
		{
			name:       "encoding.TextAppender with error",
			b:          []byte("..."),
			key:        "k",
			value:      &testutils.TextAppenderE{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: !ERROR: boom\n",
			wantErr:    false,
		},
		{
			name:       "encoding.TextAppender with panic",
			b:          []byte("..."),
			key:        "k",
			value:      &testutils.TextAppenderP{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: !PANIC: boom\n",
			wantErr:    false,
		},
		{
			name:       "encoding.TextMarshaler",
			b:          []byte("..."),
			key:        "k",
			value:      &testutils.TextMarshaler{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: text\n",
			wantErr:    false,
		},
		{
			name:       "encoding.TextMarshaler with nil",
			b:          []byte("..."),
			key:        "k",
			value:      (*testutils.TextMarshaler)(nil),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: <nil>\n",
			wantErr:    false,
		},
		{
			name:       "encoding.TextMarshaler with error",
			b:          []byte("..."),
			key:        "k",
			value:      &testutils.TextMarshalerE{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: !ERROR: boom\n",
			wantErr:    false,
		},
		{
			name:       "encoding.TextMarshaler with panic",
			b:          []byte("..."),
			key:        "k",
			value:      &testutils.TextMarshalerP{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: !PANIC: boom\n",
			wantErr:    false,
		},
		{
			name:       "[]byte is quoted",
			b:          []byte("..."),
			key:        "k",
			value:      []byte{'b', 'y', 't', 'e', 's'},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: \"bytes\"\n",
			wantErr:    false,
		},
		{
			name:       "[]byte with control character",
			b:          []byte("..."),
			key:        "k",
			value:      []byte{'a', 'b', 'c', '\x00', 'd'},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: \"abc\\x00d\"\n",
			wantErr:    false,
		},
		{
			name:       "fmt.Stringer",
			b:          []byte("..."),
			key:        "k",
			value:      &testutils.StringerPtr{S: "stringer"},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: stringer\n",
			wantErr:    false,
		},
		{
			name:       "fmt.Stringer with panic",
			b:          []byte("..."),
			key:        "k",
			value:      testutils.StringerP{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: %!v(PANIC=String method: boom)\n",
			wantErr:    false,
		},
		{
			name:       "error",
			b:          []byte("..."),
			key:        "k",
			value:      errors.New("some error"),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: some error\n",
			wantErr:    false,
		},
		{
			name:       "nil",
			b:          []byte("..."),
			key:        "k",
			value:      nil,
			indentUnit: "  ",
			depth:      1,
			want:       "  k: <nil>\n",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeKeyAndValue(&buf, tt.b, tt.key, tt.value, tt.indentUnit, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written:\n%s\n", buf.String())
			t.Logf("Actual bytes: %d\n", buf.Len())

			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func Test_writeKeyOnlyToLine(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		key     []byte
		indent  string
		depth   int
		want    string
		wantErr bool
	}{

		{
			name:    "Depth 1",
			key:     []byte("k"),
			indent:  "  ",
			depth:   1,
			want:    "  k:\n",
			wantErr: false,
		},
		{
			name:    "Depth 2",
			key:     []byte("k2"),
			indent:  "  ",
			depth:   2,
			want:    "    k2:\n",
			wantErr: false,
		},
		{
			name:    "Depth 10",
			key:     []byte("k"),
			indent:  " ",
			depth:   10,
			want:    "          k:\n",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeKeyOnlyToLine(&buf, tt.key, tt.indent, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written: %q\n", buf.String())
			t.Logf("Actual bytes: %d\n", buf.Len())

			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func Test_writeToLine(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		key        []byte
		value      []byte
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "Depth 1",
			key:        []byte("k"),
			value:      []byte("v"),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: v\n",
			wantErr:    false,
		},
		{
			name:       "Depth 2",
			key:        []byte("k2"),
			value:      []byte("v2"),
			indentUnit: "  ",
			depth:      2,
			want:       "    k2: v2\n",
			wantErr:    false,
		},
		{
			name:       "Depth 10",
			key:        []byte("k"),
			value:      []byte("v"),
			indentUnit: " ",
			depth:      10,
			want:       "          k: v\n",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeToLine(&buf, tt.key, tt.value, tt.indentUnit, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written: %q\n", buf.String())
			t.Logf("Actual bytes: %d\n", buf.Len())

			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func Test_writeToMultiLine(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		key        []byte
		value      []byte
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "Depth 1",
			key:        []byte("k"),
			value:      []byte("line1\nline2"),
			indentUnit: "  ",
			depth:      1,
			want:       "  k:\n    | line1\n    | line2\n",
			wantErr:    false,
		},
		{
			name:       "Depth 2",
			key:        []byte("k2"),
			value:      []byte("line1\nline2"),
			indentUnit: "  ",
			depth:      2,
			want:       "    k2:\n      | line1\n      | line2\n",
			wantErr:    false,
		},
		{
			name:       "Depth 10",
			key:        []byte("k"),
			value:      []byte("line1\nline2"),
			indentUnit: " ",
			depth:      10,
			want:       "          k:\n           | line1\n           | line2\n",
			wantErr:    false,
		},
		{
			name:       "Trailing newline",
			key:        []byte("k"),
			value:      []byte("line1\nline2\n"),
			indentUnit: "  ",
			depth:      1,
			want:       "  k:\n    | line1\n    | line2\n    | \n",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeToMultiLine(&buf, tt.key, tt.value, tt.indentUnit, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written: %q\n", buf.String())
			t.Logf("Actual bytes: %d\n", buf.Len())

			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func Test_writeIndent(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		unit    string
		depth   int
		want    string
		wantErr bool
	}{
		{
			name:    "Depth 1",
			unit:    "  ",
			depth:   1,
			want:    "  ",
			wantErr: false,
		},
		{
			name:    "Depth 2",
			unit:    "  ",
			depth:   2,
			want:    "    ",
			wantErr: false,
		},
		{
			name:    "Depth 10",
			unit:    " ",
			depth:   10,
			want:    "          ",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeIndent(&buf, tt.unit, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written: %q\n", buf.String())
			t.Logf("Actual bytes: %d\n", buf.Len())

			assert.Equal(t, tt.want, buf.String())
		})
	}
}
