package parser

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

func Test_extractHeader(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		line    string
		want    map[string]any
		wantMsg string
		wantErr bool
	}{
		{
			name: "Standard header",
			line: "2006-01-02T15:04:05.000Z [INFO ] message",
			want: map[string]any{
				KeyTime:    "2006-01-02T15:04:05.000Z",
				KeyLevel:   "INFO",
				KeyMessage: nil,
			},
			wantMsg: "message",
			wantErr: false,
		},
		{
			name: "JST",
			line: "2006-01-02T15:04:05.000+09:00 [INFO ] message",
			want: map[string]any{
				KeyTime:    "2006-01-02T15:04:05.000+09:00",
				KeyLevel:   "INFO",
				KeyMessage: nil,
			},
			wantMsg: "message",
			wantErr: false,
		},
		{
			name: "Source",
			line: `2006-01-02T15:04:05.000Z /tmp/main.go:3 [INFO ] He said "Time is money".`,
			want: map[string]any{
				KeyTime:    "2006-01-02T15:04:05.000Z",
				KeySource:  "/tmp/main.go:3",
				KeyLevel:   "INFO",
				KeyMessage: nil,
			},
			wantMsg: `He said "Time is money".`,
			wantErr: false,
		},
		{
			name: "Custom level",
			line: "2006-01-02T15:04:05.000Z [INFO+1] message",
			want: map[string]any{
				KeyTime:    "2006-01-02T15:04:05.000Z",
				KeyLevel:   "INFO+1",
				KeyMessage: nil,
			},
			wantMsg: "message",
			wantErr: false,
		},
		{
			name: "No timestamp",
			line: "[INFO ] message",
			want: map[string]any{
				KeyLevel:   "INFO",
				KeyMessage: nil,
			},
			wantMsg: "message",
			wantErr: false,
		},
		{
			name: "No timestamp, with source",
			line: "/tmp/main.go:3 [INFO ] message",
			want: map[string]any{
				KeySource:  "/tmp/main.go:3",
				KeyLevel:   "INFO",
				KeyMessage: nil,
			},
			wantMsg: "message",
			wantErr: false,
		},
		{
			name: "Blank message",
			line: "2006-01-02T15:04:05.000Z [WARN+1] ",
			want: map[string]any{
				KeyTime:    "2006-01-02T15:04:05.000Z",
				KeyLevel:   "WARN+1",
				KeyMessage: nil,
			},
			wantMsg: "",
			wantErr: false,
		},
		{
			name: "Duplicate level",
			line: "2006-01-02T15:04:05.000Z [INFO ] [WARN ] message",
			want: map[string]any{
				KeyTime:    "2006-01-02T15:04:05.000Z",
				KeyLevel:   "INFO",
				KeyMessage: nil,
			},
			wantMsg: "[WARN ] message",
			wantErr: false,
		},
		{
			name: "No prefix, duplicate level",
			line: "[INFO ] [WARN ] message",
			want: map[string]any{
				KeyLevel:   "INFO",
				KeyMessage: nil,
			},
			wantMsg: "[WARN ] message",
			wantErr: false,
		},
		{
			name: "No prefix, blank message",
			line: "[INFO ] ",
			want: map[string]any{
				KeyLevel:   "INFO",
				KeyMessage: nil,
			},
			wantMsg: "",
			wantErr: false,
		},
		{
			name:    "Invalid header",
			line:    "invalid header",
			wantErr: true,
		},
		{
			name:    "Invalid level format",
			line:    "2006-01-02T15:04:05Z07:00 [ INFO] message",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2, gotErr := extractHeader(tt.line)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantMsg, got2)
		})
	}
}

func Test_extractHeader_PropertyBased(t *testing.T) {
	const n = 100000

	genTime := rapid.StringMatching(`((\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3})(Z|[+-][01][0-9]:00) )?`)
	genSource := rapid.StringMatching(`(\S+:\d+ )?`)
	genLevel := rapid.StringMatching(`(DEBUG|INFO|WARN|ERROR)([+-][1-9]\d*)?`)
	genMsg := rapid.StringMatching(`[^\n]*`)
	generate := func(time, src, level, msg string) string {
		return fmt.Sprintf("%s%s[%-5s] %s", time, src, level, msg)
	}
	t.Logf("sample: %s\n", generate(genTime.Example(), genSource.Example(), genLevel.Example(), genMsg.Example()))

	for range n {
		time, src, level, msg := genTime.Example(), genSource.Example(), genLevel.Example(), genMsg.Example()
		header := generate(time, src, level, msg)

		got, got2, gotErr := extractHeader(header)
		require.NoError(t, gotErr, "header: %v", header)
		require.NotNil(t, got, "header: %v", header)

		if time == "" {
			_, exists := got[KeyTime]
			assert.False(t, exists, "header: %v", header)
		}

		if src == "" {
			_, exists := got[KeySource]
			assert.False(t, exists, "header: %v", header)
		}

		assert.Equal(t, level, got[KeyLevel], "header: %v", header)
		assert.Equal(t, msg, got2, "header: %v", header)
	}
}

func Test_extractKeyOnly(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		line      string
		wantDepth int
		wantKey   string
		wantErr   bool
	}{
		{
			name:      "Depth 2",
			line:      "  key:",
			wantDepth: 2,
			wantKey:   "key",
			wantErr:   false,
		},
		{
			name:      "Depth 4",
			line:      "    key2:",
			wantDepth: 4,
			wantKey:   "key2",
			wantErr:   false,
		},
		{
			name:      "Key has trailing space",
			line:      "  key :",
			wantDepth: 2,
			wantKey:   "key ",
			wantErr:   false,
		},
		{
			name:      "Key has trailing colon",
			line:      "  key::",
			wantDepth: 2,
			wantKey:   "key:",
			wantErr:   false,
		},
		{
			name:    "Invalid line",
			line:    "invalid line",
			wantErr: true,
		},
		{
			name:    "Key-and-value line",
			line:    "  key: value",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2, gotErr := extractKeyOnly(tt.line)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)

			assert.Equal(t, tt.wantDepth, got)
			assert.Equal(t, tt.wantKey, got2)
		})
	}
}

func Test_extractKeyAndValue(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		line      string
		wantDepth int
		wantKey   string
		wantValue string
		wantErr   bool
	}{
		{
			name:      "Depth 2",
			line:      "  key: value",
			wantDepth: 2,
			wantKey:   "key",
			wantValue: "value",
			wantErr:   false,
		},
		{
			name:      "Depth 4",
			line:      "    key2: value2",
			wantDepth: 4,
			wantKey:   "key2",
			wantValue: "value2",
			wantErr:   false,
		},
		{
			name:      "Depth 2 with blank value",
			line:      "  key: ",
			wantDepth: 2,
			wantKey:   "key",
			wantValue: "",
			wantErr:   false,
		},
		{
			name:      "Key has trailing space",
			line:      "  key : value",
			wantDepth: 2,
			wantKey:   "key ",
			wantValue: "value",
			wantErr:   false,
		},
		{
			name:      "Key has trailing colon",
			line:      "  key:: value",
			wantDepth: 2,
			wantKey:   "key:",
			wantValue: "value",
			wantErr:   false,
		},
		{
			name:      "Value starts with space",
			line:      "  key:  value",
			wantDepth: 2,
			wantKey:   "key",
			wantValue: " value",
			wantErr:   false,
		},
		{
			name:      "Value starts with colon",
			line:      "  key: : value",
			wantDepth: 2,
			wantKey:   "key",
			wantValue: ": value",
			wantErr:   false,
		},
		{
			name:    "Invalid line",
			line:    "invalid line",
			wantErr: true,
		},
		{
			name:    "Key-only line",
			line:    "  key:",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2, got3, gotErr := extractKeyAndValue(tt.line)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)

			assert.Equal(t, tt.wantDepth, got)
			assert.Equal(t, tt.wantKey, got2)
			assert.Equal(t, tt.wantValue, got3)
		})
	}
}

func Test_extractTextValue(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		line      string
		wantDepth int
		wantValue string
		wantErr   bool
	}{
		{
			name:      "Depth 2",
			line:      "  | Hello, world!",
			wantDepth: 2,
			wantValue: "Hello, world!",
			wantErr:   false,
		},
		{
			name:      "Depth 4",
			line:      "    | This is a test.",
			wantDepth: 4,
			wantValue: "This is a test.",
			wantErr:   false,
		},
		{
			name:    "No vertical bar",
			line:    "  Hello, world!",
			wantErr: true,
		},
		{
			name:    "Vertical bar at wrong position",
			line:    "Hello | world!",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2, gotErr := extractTextValue(tt.line)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				return
			}
			require.NoError(t, gotErr)

			assert.Equal(t, tt.wantDepth, got)
			assert.Equal(t, tt.wantValue, got2)
		})
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		r         io.Reader
		want      []map[string]any
		wantErr   bool
		assertErr assert.ErrorAssertionFunc
	}{
		{
			name: "Header only",
			r:    strings.NewReader("2006-01-02T15:04:05.000Z [INFO ] message"),
			want: []map[string]any{
				{
					KeyTime:    "2006-01-02T15:04:05.000Z",
					KeyLevel:   "INFO",
					KeyMessage: "message",
				},
			},
			wantErr: false,
		},
		{
			name: "Source",
			r:    strings.NewReader("2006-01-02T15:04:05.000Z /tmp/main.go:3 [INFO ] message"),
			want: []map[string]any{
				{
					KeyTime:    "2006-01-02T15:04:05.000Z",
					KeySource:  "/tmp/main.go:3",
					KeyLevel:   "INFO",
					KeyMessage: "message",
				},
			},
			wantErr: false,
		},
		{
			name: "One line",
			r: strings.NewReader(`2006-01-02T15:04:05.000Z [DEBUG] message
  a: x
  b: y
`),
			want: []map[string]any{
				{
					KeyTime:    "2006-01-02T15:04:05.000Z",
					KeyLevel:   "DEBUG",
					KeyMessage: "message",
					KeyAttrs: map[string]any{
						"a": "x",
						"b": "y",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "Multiline",
			r: strings.NewReader(`2006-01-02T15:04:05.000Z [WARN+1] message
  a:
    | line1
    | line2
	| 
`),
			want: []map[string]any{
				{
					KeyTime:    "2006-01-02T15:04:05.000Z",
					KeyLevel:   "WARN+1",
					KeyMessage: "message",
					KeyAttrs: map[string]any{
						"a": "line1\nline2\n",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "Group",
			r: strings.NewReader(`2006-01-02T15:04:05.000Z [INFO ] message
  g:
    a: x
    h:
      b: y
  c: z
`),
			want: []map[string]any{
				{
					KeyTime:    "2006-01-02T15:04:05.000Z",
					KeyLevel:   "INFO",
					KeyMessage: "message",
					KeyAttrs: map[string]any{
						"g": map[string]any{
							"a": "x",
							"h": map[string]any{
								"b": "y",
							},
						},
						"c": "z",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "Multiple headers",
			r: strings.NewReader(`2006-01-02T15:04:05.000Z [INFO ] Info message
2006-01-02T15:04:06.000Z [WARN ] Warning message
  a: x
  b:
    | line1
    | line2
2006-01-02T15:04:07.000Z [ERROR] Error message
  a: x
  g:
    aa: xx
    bb: yy
`),
			want: []map[string]any{
				{
					KeyTime:    "2006-01-02T15:04:05.000Z",
					KeyLevel:   "INFO",
					KeyMessage: "Info message",
				},
				{
					KeyTime:    "2006-01-02T15:04:06.000Z",
					KeyLevel:   "WARN",
					KeyMessage: "Warning message",
					KeyAttrs: map[string]any{
						"a": "x",
						"b": "line1\nline2",
					},
				},
				{
					KeyTime:    "2006-01-02T15:04:07.000Z",
					KeyLevel:   "ERROR",
					KeyMessage: "Error message",
					KeyAttrs: map[string]any{
						"a": "x",
						"g": map[string]any{
							"aa": "xx",
							"bb": "yy",
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "Multiline message",
			r: strings.NewReader(`2006-01-02T15:04:05.000Z [INFO ] This is
a multiline message`),
			want: []map[string]any{
				{
					KeyTime:    "2006-01-02T15:04:05.000Z",
					KeyLevel:   "INFO",
					KeyMessage: "This is\na multiline message",
				},
			},
			wantErr: false,
		},
		{
			name:    "Empty input",
			r:       strings.NewReader(""),
			want:    []map[string]any{},
			wantErr: false,
		},
		{
			name:    "Invalid input",
			r:       strings.NewReader("invalid input"),
			wantErr: true,
			assertErr: func(t assert.TestingT, err error, args ...any) bool {
				return assert.ErrorIs(t, err, ErrInvalidFormat)
			},
		},
		{
			name: "Empty group",
			r: strings.NewReader(`2006-01-02T15:04:05.000Z [INFO ] message
  g:
    a: x
    h:
  b: y
`),
			wantErr: true,
			assertErr: func(t assert.TestingT, err error, args ...any) bool {
				return assert.ErrorIs(t, err, ErrInvalidFormat)
			},
		},
		{
			name: "Unexpected line",
			r: strings.NewReader(`2006-01-02T15:04:05.000Z [DEBUG] message
  a: x
  b: y
  unexpected line
`),
			wantErr: true,
			assertErr: func(t assert.TestingT, err error, args ...any) bool {
				return assert.ErrorIs(t, err, ErrInvalidFormat)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := Parse(tt.r)
			if tt.wantErr {
				require.Error(t, gotErr)
				t.Logf("Actual error: %v\n", gotErr)
				tt.assertErr(t, gotErr)
				return
			}
			require.NoError(t, gotErr)

			assert.Equal(t, tt.want, got)
		})
	}
}
