package tlog

import (
	"bytes"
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
			buf:     []byte{},
			level:   slog.LevelDebug,
			want:    "[DEBUG]",
			wantErr: false,
		},
		{
			name:    "INFO",
			buf:     []byte{},
			level:   slog.LevelInfo,
			want:    "[INFO ]",
			wantErr: false,
		},
		{
			name:    "WARN",
			buf:     []byte{},
			level:   slog.LevelWarn,
			want:    "[WARN ]",
			wantErr: false,
		},
		{
			name:    "ERROR",
			buf:     []byte{},
			level:   slog.LevelError,
			want:    "[ERROR]",
			wantErr: false,
		},
		{
			name:    "DEBUG-1",
			buf:     []byte{},
			level:   slog.LevelDebug - 1,
			want:    "[DEBUG-1]",
			wantErr: false,
		},
		{
			name:    "INFO-1",
			buf:     []byte{},
			level:   slog.LevelInfo - 1,
			want:    "[DEBUG+3]",
			wantErr: false,
		},
		{
			name:    "INFO+1",
			buf:     []byte{},
			level:   slog.LevelInfo + 1,
			want:    "[INFO+1]",
			wantErr: false,
		},
		{
			name:    "ERROR+100",
			buf:     []byte{},
			level:   slog.LevelError + 100,
			want:    "[ERROR+100]",
			wantErr: false,
		},
		{
			name:    "With pre-filled buffer",
			buf:     []byte("..."),
			level:   slog.LevelInfo,
			want:    "[INFO ]",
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

func Test_writeKeyOnly(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		key        string
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "Depth 1",
			key:        "k",
			indentUnit: "  ",
			depth:      1,
			want:       "  k:\n",
			wantErr:    false,
		},
		{
			name:       "Depth 2",
			key:        "k2",
			indentUnit: "  ",
			depth:      2,
			want:       "    k2:\n",
			wantErr:    false,
		},
		{
			name:       "Depth 10",
			key:        "k",
			indentUnit: " ",
			depth:      10,
			want:       "          k:\n",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeKeyOnly(&buf, tt.key, tt.indentUnit, tt.depth)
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
		key        string
		value      []byte
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "Depth 1",
			key:        "k",
			value:      []byte("v"),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: v\n",
			wantErr:    false,
		},
		{
			name:       "Depth 2",
			key:        "k2",
			value:      []byte("v2"),
			indentUnit: "  ",
			depth:      2,
			want:       "    k2: v2\n",
			wantErr:    false,
		},
		{
			name:       "Depth 10",
			key:        "k",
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
		key        string
		value      []byte
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "Depth 1",
			key:        "k",
			value:      []byte("line1\nline2"),
			indentUnit: "  ",
			depth:      1,
			want:       "  k:\n    | line1\n    | line2\n",
			wantErr:    false,
		},
		{
			name:       "Depth 2",
			key:        "k2",
			value:      []byte("line1\nline2"),
			indentUnit: "  ",
			depth:      2,
			want:       "    k2:\n      | line1\n      | line2\n",
			wantErr:    false,
		},
		{
			name:       "Trailing newline",
			key:        "k",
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

func Test_writeKeyAndAnyValue(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		buf        []byte
		key        string
		value      any
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "TextAppender",
			buf:        []byte{},
			key:        "k",
			value:      &testutils.TextAppender{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: text\n",
			wantErr:    false,
		},
		{
			name:       "TextMarshaler",
			buf:        []byte{},
			key:        "k",
			value:      &testutils.TextMarshaler{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: text\n",
			wantErr:    false,
		},
		{
			name:       "byte slice",
			buf:        []byte{},
			key:        "k",
			value:      []byte{0, 1, 2},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: \"\\x00\\x01\\x02\"\n",
			wantErr:    false,
		},
		{
			name:       "Nil TextAppender",
			buf:        []byte{},
			key:        "k",
			value:      (*testutils.TextAppender)(nil),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: <nil>\n",
			wantErr:    false,
		},
		{
			name:       "Nil TextMarshaler",
			buf:        []byte{},
			key:        "k",
			value:      (*testutils.TextMarshaler)(nil),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: <nil>\n",
			wantErr:    false,
		},
		{
			name:       "TextAppenderE",
			buf:        []byte{},
			key:        "k",
			value:      &testutils.TextAppenderE{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: !ERROR: boom\n",
			wantErr:    false,
		},
		{
			name:       "TextMarshalerE",
			buf:        []byte{},
			key:        "k",
			value:      &testutils.TextMarshalerE{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: !ERROR: boom\n",
			wantErr:    false,
		},
		{
			name:       "TextAppenderP",
			buf:        []byte{},
			key:        "k",
			value:      &testutils.TextAppenderP{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: !PANIC: boom\n",
			wantErr:    false,
		},
		{
			name:       "TextMarshalerP",
			buf:        []byte{},
			key:        "k",
			value:      &testutils.TextMarshalerP{},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: !PANIC: boom\n",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeKeyAndAnyValue(&buf, tt.buf, tt.key, tt.value, tt.indentUnit, tt.depth)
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

func Test_writeAttr(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		buf        []byte
		attr       slog.Attr
		indentUnit string
		depth      int
		preWrite   func(w io.Writer) error
		want       string
		wantErr    bool
	}{
		{
			name: "Any attribute",
			buf:  []byte{},
			attr: slog.Any("k", struct {
				A string
				B int
			}{"a", 1}),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(w io.Writer) error { return nil },
			want:       "  k: {A:a B:1}\n",
			wantErr:    false,
		},
		{
			name:       "Bool attribute",
			buf:        []byte{},
			attr:       slog.Bool("k", true),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(w io.Writer) error { return nil },
			want:       "  k: true\n",
			wantErr:    false,
		},
		{
			name:       "Duration attribute",
			buf:        []byte{},
			attr:       slog.Duration("k", 1500*time.Millisecond),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(w io.Writer) error { return nil },
			want:       "  k: 1.5s\n",
			wantErr:    false,
		},
		{
			name:       "Float64 attribute",
			buf:        []byte{},
			attr:       slog.Float64("k", 1.5),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(w io.Writer) error { return nil },
			want:       "  k: 1.5\n",
			wantErr:    false,
		},
		{
			name:       "Int64 attribute",
			buf:        []byte{},
			attr:       slog.Int64("k", -1),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(w io.Writer) error { return nil },
			want:       "  k: -1\n",
			wantErr:    false,
		},
		{
			name:       "String attribute",
			buf:        []byte{},
			attr:       slog.String("k", "string"),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(w io.Writer) error { return nil },
			want:       "  k: string\n",
			wantErr:    false,
		},
		{
			name:       "Time attribute",
			buf:        []byte{},
			attr:       slog.Time("k", time.Date(2001, 2, 3, 4, 5, 6, 7e6, time.UTC)),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(w io.Writer) error { return nil },
			want:       "  k: 2001-02-03T04:05:06.007Z\n",
			wantErr:    false,
		},
		{
			name:       "Uint64 attribute",
			buf:        []byte{},
			attr:       slog.Uint64("k", math.MaxUint64),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(w io.Writer) error { return nil },
			want:       "  k: 18446744073709551615\n",
			wantErr:    false,
		},
		{
			name:       "Group attribute",
			buf:        []byte{},
			attr:       slog.Group("k", slog.String("A", "a"), slog.Int("B", 1)),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(w io.Writer) error { return nil },
			want:       "  k:\n    A: a\n    B: 1\n",
			wantErr:    false,
		},
		{
			name:       "Write by preWrite",
			buf:        []byte{},
			attr:       slog.String("k", "v"),
			indentUnit: "  ",
			depth:      1,
			preWrite: func(w io.Writer) error {
				_, err := io.WriteString(w, "pre-written\n")
				return err
			},
			want:    "pre-written\n  k: v\n",
			wantErr: false,
		},
		{
			name: "Multiline struct value",
			buf:  []byte{},
			attr: slog.Any("k", struct {
				A string
				B int
			}{"line1\nline2", 1}),
			indentUnit: "  ",
			depth:      1,
			preWrite:   func(w io.Writer) error { return nil },
			want:       "  k:\n    | {A:line1\n    | line2 B:1}\n",
			wantErr:    false,
		},
		{
			// NOTE: Empty attributes should be ignored.
			name:       "Empty attribute",
			buf:        []byte{},
			attr:       slog.Attr{},
			indentUnit: "  ",
			depth:      1,
			preWrite: func(w io.Writer) error {
				_, err := io.WriteString(w, "pre-written:\n")
				return err
			},
			want:    "",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeAttr(&buf, tt.buf, tt.attr, tt.indentUnit, tt.depth, tt.preWrite)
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
