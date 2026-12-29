package tlog

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_writeTimestamp(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b       []byte
		ts      time.Time
		want    string
		wantErr bool
	}{
		{
			name:    "Zero time is omitted",
			b:       []byte("..."),
			ts:      time.Time{},
			want:    "",
			wantErr: false,
		},
		{
			name:    "UTC",
			b:       []byte("..."),
			ts:      time.Date(2026, 12, 31, 15, 0, 0, -1e6, time.UTC),
			want:    "2026-12-31T14:59:59.999Z ",
			wantErr: false,
		},
		{
			name:    "JST",
			b:       []byte("..."),
			ts:      time.Date(2027, 1, 1, 0, 0, 0, 1e6, time.FixedZone("Asia/Tokyo", 9*60*60)),
			want:    "2027-01-01T00:00:00.001+09:00 ",
			wantErr: false,
		},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("%02d. %s", i, tt.name), func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeTimestamp(&buf, tt.b, tt.ts)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)

			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func Test_writeSource(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b       []byte
		src     *slog.Source
		want    string
		wantErr bool
	}{
		{
			name:    "nil source is omitted",
			b:       []byte("..."),
			src:     nil,
			want:    "",
			wantErr: false,
		},
		{
			name:    "Non-nil source is written as file:line",
			b:       []byte("..."),
			src:     &slog.Source{File: "/tmp/main.go", Line: 10},
			want:    "/tmp/main.go:10 ",
			wantErr: false,
		},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("%02d. %s", i, tt.name), func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeSource(&buf, tt.b, tt.src)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)

			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func Test_writeLevel(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b       []byte
		level   slog.Level
		want    string
		wantErr bool
	}{
		{
			name:    "DEBUG",
			b:       []byte("..."),
			level:   slog.LevelDebug,
			want:    "[DEBUG]",
			wantErr: false,
		},
		{
			name:    "INFO",
			b:       []byte("..."),
			level:   slog.LevelInfo,
			want:    "[INFO ]",
			wantErr: false,
		},
		{
			name:    "WARN",
			b:       []byte("..."),
			level:   slog.LevelWarn,
			want:    "[WARN ]",
			wantErr: false,
		},
		{
			name:    "ERROR",
			b:       []byte("..."),
			level:   slog.LevelError,
			want:    "[ERROR]",
			wantErr: false,
		},
		{
			name:    "DEBUG-1",
			b:       []byte("..."),
			level:   slog.LevelDebug - 1,
			want:    "[DEBUG-1]",
			wantErr: false,
		},
		{
			name:    "INFO-1 is written as DEBUG+3",
			b:       []byte("..."),
			level:   slog.LevelInfo - 1,
			want:    "[DEBUG+3]",
			wantErr: false,
		},
		{
			name:    "INFO+1",
			b:       []byte("..."),
			level:   slog.LevelInfo + 1,
			want:    "[INFO+1]",
			wantErr: false,
		},
		{
			name:    "ERROR+100",
			b:       []byte("..."),
			level:   slog.LevelError + 100,
			want:    "[ERROR+100]",
			wantErr: false,
		},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("%02d. %s", i, tt.name), func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeLevel(&buf, tt.b, tt.level)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)

			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func Test_writeMessage(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b       []byte
		msg     string
		indent  string
		want    string
		wantErr bool
	}{
		{
			name:    "Single-line message is written on one line",
			b:       []byte("..."),
			msg:     "message",
			indent:  "  ",
			want:    " message\n",
			wantErr: false,
		},
		{
			name:    "Continuation line is indented by 2 spaces and marked with |",
			b:       []byte("..."),
			msg:     "line1\nline2",
			indent:  "  ",
			want:    " line1\n  | line2\n",
			wantErr: false,
		},
		{
			name:    "Continuation line is indented by 4 spaces and marked with |",
			b:       []byte("..."),
			msg:     "line1\nline2",
			indent:  "    ",
			want:    " line1\n    | line2\n",
			wantErr: false,
		},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("%02d. %s", i, tt.name), func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeMessage(&buf, tt.b, tt.msg, tt.indent)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)

			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func Test_writeAttr(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b        []byte
		attr     slog.Attr
		indent   string
		depth    int
		preWrite func(io.Writer, []byte) error
		want     string
		wantErr  bool
	}{
		{
			name: "Any attribute without newline is written on one line",
			b:    []byte("..."),
			attr: slog.Any("k", struct {
				A string
				B int
			}{"a", 1}),
			indent:   "  ",
			depth:    1,
			preWrite: func(_ io.Writer, _ []byte) error { return nil },
			want:     "  k: {A:a B:1}\n",
			wantErr:  false,
		},
		{
			name: "Any attribute with newline is written on multiple lines",
			b:    []byte("..."),
			attr: slog.Any("k", struct {
				A string
				B int
			}{"line1\nline2", 1}),
			indent:   "  ",
			depth:    1,
			preWrite: func(_ io.Writer, _ []byte) error { return nil },
			want:     "  k:\n    | {A:line1\n    | line2 B:1}\n",
			wantErr:  false,
		},
		{
			name:     "Bool attribute is written as true or false",
			b:        []byte("..."),
			attr:     slog.Bool("k", true),
			indent:   "  ",
			depth:    1,
			preWrite: func(_ io.Writer, _ []byte) error { return nil },
			want:     "  k: true\n",
			wantErr:  false,
		},
		{
			name:     "Duration attribute is written with units",
			b:        []byte("..."),
			attr:     slog.Duration("k", 1500*time.Millisecond),
			indent:   "  ",
			depth:    1,
			preWrite: func(_ io.Writer, _ []byte) error { return nil },
			want:     "  k: 1.5s\n",
			wantErr:  false,
		},
		{
			name:     "Float64 attribute is written in decimal",
			b:        []byte("..."),
			attr:     slog.Float64("k", 1.5),
			indent:   "  ",
			depth:    1,
			preWrite: func(_ io.Writer, _ []byte) error { return nil },
			want:     "  k: 1.5\n",
			wantErr:  false,
		},
		{
			name:     "Negative Int64 attribute is written with a sign",
			b:        []byte("..."),
			attr:     slog.Int64("k", -1),
			indent:   "  ",
			depth:    1,
			preWrite: func(_ io.Writer, _ []byte) error { return nil },
			want:     "  k: -1\n",
			wantErr:  false,
		},
		{
			name:     "String attribute is written without quotes",
			b:        []byte("..."),
			attr:     slog.String("k", "string"),
			indent:   "  ",
			depth:    1,
			preWrite: func(_ io.Writer, _ []byte) error { return nil },
			want:     "  k: string\n",
			wantErr:  false,
		},
		{
			name:     "String attribute with newline is written on multiple lines",
			b:        []byte("..."),
			attr:     slog.String("k", "line1\nline2"),
			indent:   "  ",
			depth:    1,
			preWrite: func(_ io.Writer, _ []byte) error { return nil },
			want:     "  k:\n    | line1\n    | line2\n",
			wantErr:  false,
		},
		{
			name:     "Time attribute is written in RFC 3339 with milliseconds",
			b:        []byte("..."),
			attr:     slog.Time("k", time.Date(2026, 12, 31, 15, 0, 0, 1e6, time.UTC)),
			indent:   "  ",
			depth:    1,
			preWrite: func(_ io.Writer, _ []byte) error { return nil },
			want:     "  k: 2026-12-31T15:00:00.001Z\n",
			wantErr:  false,
		},
		{
			name:     "Maximum Uint64 attribute is written in full",
			b:        []byte("..."),
			attr:     slog.Uint64("k", math.MaxUint64),
			indent:   "  ",
			depth:    1,
			preWrite: func(_ io.Writer, _ []byte) error { return nil },
			want:     "  k: 18446744073709551615\n",
			wantErr:  false,
		},
		{
			name:     "Group attribute is written with nested members",
			b:        []byte("..."),
			attr:     slog.Group("g", slog.String("a", "x"), slog.Int("b", 1)),
			indent:   "  ",
			depth:    1,
			preWrite: func(_ io.Writer, _ []byte) error { return nil },
			want:     "  g:\n    a: x\n    b: 1\n",
			wantErr:  false,
		},
		{
			name:   "preWrite output precedes the attribute",
			b:      []byte("..."),
			attr:   slog.String("a", "x"),
			indent: "  ",
			depth:  1,
			preWrite: func(w io.Writer, b []byte) error {
				_, err := io.WriteString(w, "pre-written\n")
				return err
			},
			want:    "pre-written\n  a: x\n",
			wantErr: false,
		},
		{
			name:   "Empty attribute is ignored without calling preWrite",
			b:      []byte("..."),
			attr:   slog.Attr{},
			indent: "  ",
			depth:  1,
			preWrite: func(w io.Writer, _ []byte) error {
				_, err := io.WriteString(w, "pre-written:\n")
				return err
			},
			want:    "",
			wantErr: false,
		},
		{
			name:   "Empty group attribute is ignored without calling preWrite",
			b:      []byte("..."),
			attr:   slog.Group("g"),
			indent: "  ",
			depth:  1,
			preWrite: func(w io.Writer, _ []byte) error {
				_, err := io.WriteString(w, "pre-written:\n")
				return err
			},
			want:    "",
			wantErr: false,
		},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("%02d. %s", i, tt.name), func(t *testing.T) {
			var buf bytes.Buffer

			gotErr := writeAttr(&buf, tt.b, tt.attr, tt.indent, tt.depth, tt.preWrite)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)

			assert.Equal(t, tt.want, buf.String())
		})
	}
}
