package tlog

import (
	"bytes"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_writeLevel(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		l       slog.Level
		want    string
		wantErr bool
	}{
		{
			name:    "DEBUG",
			l:       slog.LevelDebug,
			want:    "[DEBUG]",
			wantErr: false,
		},
		{
			name:    "INFO",
			l:       slog.LevelInfo,
			want:    "[INFO ]",
			wantErr: false,
		},
		{
			name:    "WARN",
			l:       slog.LevelWarn,
			want:    "[WARN ]",
			wantErr: false,
		},
		{
			name:    "ERROR",
			l:       slog.LevelError,
			want:    "[ERROR]",
			wantErr: false,
		},
		{
			name:    "DEBUG-1",
			l:       slog.LevelDebug - 1,
			want:    "[DEBUG-1]",
			wantErr: false,
		},
		{
			name:    "INFO-1",
			l:       slog.LevelInfo - 1,
			want:    "[DEBUG+3]",
			wantErr: false,
		},
		{
			name:    "INFO+1",
			l:       slog.LevelInfo + 1,
			want:    "[INFO+1]",
			wantErr: false,
		},
		{
			name:    "ERROR+100",
			l:       slog.LevelError + 100,
			want:    "[ERROR+100]",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			got, gotErr := writeLevel(&buf, tt.l)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written: %q\n", buf.String())
			t.Logf("Actual bytes: %d\n", got)

			assert.Equal(t, tt.want, buf.String())
			assert.Equal(t, len(tt.want), got)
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

			got, gotErr := writeIndent(&buf, tt.unit, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written: %q\n", buf.String())
			t.Logf("Actual bytes: %d\n", got)

			assert.Equal(t, tt.want, buf.String())
			assert.Equal(t, len(tt.want), got)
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

			got, gotErr := writeKeyOnly(&buf, tt.key, tt.indentUnit, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written: %q\n", buf.String())
			t.Logf("Actual bytes: %d\n", got)

			assert.Equal(t, tt.want, buf.String())
			assert.Equal(t, len(tt.want), got)
		})
	}
}

func Test_writeToLine(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		key        string
		value      any
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "String value with depth 1",
			key:        "k",
			value:      "v",
			indentUnit: "  ",
			depth:      1,
			want:       "  k: v\n",
			wantErr:    false,
		},
		{
			name:       "String value with depth 2",
			key:        "k2",
			value:      "v2",
			indentUnit: "  ",
			depth:      2,
			want:       "    k2: v2\n",
			wantErr:    false,
		},
		{
			name:       "String value with depth 10",
			key:        "k",
			value:      "v",
			indentUnit: " ",
			depth:      10,
			want:       "          k: v\n",
			wantErr:    false,
		},
		{
			name:       "Nil value",
			key:        "k",
			value:      nil,
			indentUnit: "  ",
			depth:      1,
			want:       "  k: <nil>\n",
			wantErr:    false,
		},
		{
			name:       "Bool value",
			key:        "k",
			value:      true,
			indentUnit: "  ",
			depth:      1,
			want:       "  k: true\n",
			wantErr:    false,
		},
		{
			name:       "Int value",
			key:        "k",
			value:      int(3),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: 3\n",
			wantErr:    false,
		},
		{
			name:       "Float64 value",
			key:        "k",
			value:      float64(3.14),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: 3.14\n",
			wantErr:    false,
		},
		{
			name: "Struct value",
			key:  "k",
			value: struct {
				A string
				B int
				C time.Time
				D []any
			}{
				A: "Time is money.",
				B: 0,
				C: time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC),
				D: []any{"abc", 3, 3.14},
			},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: {A:Time is money. B:0 C:2006-01-02 15:04:05 +0000 UTC D:[abc 3 3.14]}\n",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			got, gotErr := writeToLine(&buf, tt.key, tt.value, tt.indentUnit, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written: %q\n", buf.String())
			t.Logf("Actual bytes: %d\n", got)

			assert.Equal(t, tt.want, buf.String())
			assert.Equal(t, len(tt.want), got)
		})
	}
}

func Test_writeToMultiLine(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		key        string
		value      string
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "Depth 1",
			key:        "k",
			value:      "line1\nline2",
			indentUnit: "  ",
			depth:      1,
			want:       "  k:\n    | line1\n    | line2\n",
			wantErr:    false,
		},
		{
			name:       "Depth 2",
			key:        "k2",
			value:      "line1\nline2",
			indentUnit: "  ",
			depth:      2,
			want:       "    k2:\n      | line1\n      | line2\n",
			wantErr:    false,
		},
		{
			name:       "Trailing newline",
			key:        "k",
			value:      "line1\nline2\n",
			indentUnit: "  ",
			depth:      1,
			want:       "  k:\n    | line1\n    | line2\n    | \n",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			got, gotErr := writeToMultiLine(&buf, tt.key, tt.value, tt.indentUnit, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written: %q\n", buf.String())
			t.Logf("Actual bytes: %d\n", got)

			assert.Equal(t, tt.want, buf.String())
			assert.Equal(t, len(tt.want), got)
		})
	}
}

func Test_writeKeyAndAnyValue(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		key        string
		value      any
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "One line string value",
			key:        "k",
			value:      "v",
			indentUnit: "  ",
			depth:      1,
			want:       "  k: v\n",
			wantErr:    false,
		},
		{
			name:       "Multiline text value",
			key:        "k",
			value:      "line1\nline2",
			indentUnit: "  ",
			depth:      1,
			want:       "  k:\n    | line1\n    | line2\n",
			wantErr:    false,
		},
		{
			name:       "fmt.Stringer value",
			key:        "k",
			value:      time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC),
			indentUnit: "  ",
			depth:      2,
			want:       "    k: 2006-01-02 15:04:05 +0000 UTC\n",
			wantErr:    false,
		},
		{
			name:       "Nil value",
			key:        "k",
			value:      nil,
			indentUnit: "  ",
			depth:      1,
			want:       "  k: <nil>\n",
			wantErr:    false,
		},
		{
			name:       "Int value",
			key:        "k",
			value:      int(3),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: 3\n",
			wantErr:    false,
		},
		{
			name: "Struct value",
			key:  "k",
			value: struct {
				A string
				B int
				C time.Time
				D []any
			}{
				A: "Time is money.",
				B: 0,
				C: time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC),
				D: []any{"abc", 3, 3.14},
			},
			indentUnit: "  ",
			depth:      1,
			want:       "  k: {A:Time is money. B:0 C:2006-01-02 15:04:05 +0000 UTC D:[abc 3 3.14]}\n",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			got, gotErr := writeKeyAndAnyValue(&buf, tt.key, tt.value, tt.indentUnit, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written:\n%s\n", buf.String())
			t.Logf("Actual bytes: %d\n", got)

			assert.Equal(t, tt.want, buf.String())
			assert.Equal(t, len(tt.want), got)
		})
	}
}

func Test_writeAttr(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		attr       slog.Attr
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "String attribute",
			attr:       slog.String("k", "v"),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: v\n",
			wantErr:    false,
		},
		{
			name:       "Int attribute",
			attr:       slog.Int("k", 3),
			indentUnit: "  ",
			depth:      1,
			want:       "  k: 3\n",
			wantErr:    false,
		},
		{
			name:       "Group attribute",
			attr:       slog.Group("k", slog.String("A", "a"), slog.Int("B", 3)),
			indentUnit: "  ",
			depth:      1,
			want: `  k:
    A: a
    B: 3
`,
			wantErr: false,
		},
		{
			// NOTE: Empty attributes should be ignored.
			name:       "Empty attribute",
			attr:       slog.Attr{},
			indentUnit: "  ",
			depth:      1,
			want:       "",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			got, gotErr := writeAttr(&buf, tt.attr, tt.indentUnit, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written:\n%s\n", buf.String())
			t.Logf("Actual bytes: %d\n", got)

			assert.Equal(t, tt.want, buf.String())
			assert.Equal(t, len(tt.want), got)
		})
	}
}

func Test_writeError(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		e          error
		indentUnit string
		depth      int
		want       string
		wantErr    bool
	}{
		{
			name:       "One line error",
			e:          errors.New("error message"),
			indentUnit: "  ",
			depth:      1,
			want:       "  !ERROR: error message\n",
			wantErr:    false,
		},
		{
			name:       "Multiline error",
			e:          errors.Join(errors.New("error message"), errors.New("with multiple lines")),
			indentUnit: "  ",
			depth:      1,
			want: `  !ERROR:
    | error message
    | with multiple lines
`,
			wantErr: false,
		},
		{
			name:       "Nil error",
			e:          nil,
			indentUnit: "  ",
			depth:      1,
			want:       "",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			got, gotErr := writeError(&buf, tt.e, tt.indentUnit, tt.depth)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)
			t.Logf("Actual written:\n%s\n", buf.String())
			t.Logf("Actual bytes: %d\n", got)

			assert.Equal(t, tt.want, buf.String())
			assert.Equal(t, len(tt.want), got)
		})
	}
}
