package parser_test

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/today2098/tlog/internal/parser"
)

func TestParse(t *testing.T) {
	long := strings.Repeat("x", 10000) // longer than the default bufio.Reader buffer

	t.Run("Valid format", func(t *testing.T) {
		tests := []struct {
			name string // description of this test case
			// Named input parameters for target function.
			r    io.Reader
			want []map[string]any
		}{
			// Header
			{
				name: "No attributes",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
					},
				},
			},
			{
				name: "Time with offset",
				r: strings.NewReader(`2027-01-01T00:00:00.000+09:00 [INFO ] message
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2027-01-01T00:00:00.000+09:00",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
					},
				},
			},
			{
				name: "No time",
				r: strings.NewReader(`[INFO ] message
`),
				want: []map[string]any{
					{
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
					},
				},
			},
			{
				name: "Source",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z /tmp/main.go:3 [INFO ] message
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeySource:  "/tmp/main.go:3",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
					},
				},
			},
			{
				name: "Source without time",
				r: strings.NewReader(`/tmp/main.go:3 [INFO ] message
`),
				want: []map[string]any{
					{
						parser.KeySource:  "/tmp/main.go:3",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
					},
				},
			},
			{
				name: "Source path with space",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z /tmp/my dir/main.go:3 [INFO ] message
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeySource:  "/tmp/my dir/main.go:3",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
					},
				},
			},
			{
				name: "Level with offset",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO+1] message
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO+1",
						parser.KeyMessage: "message",
					},
				},
			},

			// Message
			{
				name: "Empty message",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] 
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "",
					},
				},
			},
			{
				name: "Message looks like header",
				r: strings.NewReader(`[INFO ] a.go:1 [WARN ] message
`),
				want: []map[string]any{
					{
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "a.go:1 [WARN ] message",
					},
				},
			},
			{
				name: "Multiline message",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] line1
  | line2
  | line3
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "line1\nline2\nline3",
					},
				},
			},
			{
				name: "Multiline message with blank lines",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] 
  | 
  | line3
  | 
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "\n\nline3\n",
					},
				},
			},

			// Attributes
			{
				name: "Attributes",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  a: x
  b: y
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"a": "x",
							"b": "y",
						},
					},
				},
			},
			{
				name: "Multiline message and attributes",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] line1
  | line2
  a: x
  b: y
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "line1\nline2",
						parser.KeyAttrs: map[string]any{
							"a": "x",
							"b": "y",
						},
					},
				},
			},
			{
				name: "Duplicate keys",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  a: x
  a: y
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"a": "y",
						},
					},
				},
			},
			{
				name: "Quoted keys",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  "my key": x
  "my group":
    "a\nb": y
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"my key": "x",
							"my group": map[string]any{
								"a\nb": "y",
							},
						},
					},
				},
			},
			{
				name: "Key with colon",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  a:b:: x
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"a:b:": "x",
						},
					},
				},
			},
			{
				name: "Empty value",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  a: 
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"a": "",
						},
					},
				},
			},
			{
				name: "Value with colon, bar and spaces",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  a:  x: | y 
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"a": " x: | y ",
						},
					},
				},
			},
			{
				name: "Multiline value",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  a:
    | line1
    | long line2
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"a": "line1\nlong line2",
						},
					},
				},
			},
			{
				name: "Multiline value ending with newline",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  a:
    | 
    | line2
    | 
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"a": "\nline2\n",
						},
					},
				},
			},
			{
				name: "Attribute after multiline value",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  a:
    | line1
    | line2
  b: y
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"a": "line1\nline2",
							"b": "y",
						},
					},
				},
			},

			// Groups
			{
				name: "Group",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  g:
    a: x
    b: y
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"g": map[string]any{
								"a": "x",
								"b": "y",
							},
						},
					},
				},
			},
			{
				name: "Attribute after group",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  g:
    a: x
  b: y
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"g": map[string]any{
								"a": "x",
							},
							"b": "y",
						},
					},
				},
			},
			{
				name: "Leaving two groups at once",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  g:
    h:
      a: x
  b: y
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"g": map[string]any{
								"h": map[string]any{
									"a": "x",
								},
							},
							"b": "y",
						},
					},
				},
			},
			{
				name: "Same key inside and outside group",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  a: x
  g:
    a: y
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"a": "x",
							"g": map[string]any{
								"a": "y",
							},
						},
					},
				},
			},
			{
				name: "Indent of one space",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
 g:
  a: x
 b: y
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"g": map[string]any{
								"a": "x",
							},
							"b": "y",
						},
					},
				},
			},

			// Records and input
			{
				name: "Empty input",
				r:    strings.NewReader(""),
				want: []map[string]any{},
			},
			{
				name: "Multiple records",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] info
2027-01-01T00:00:01.000Z [ERROR] error
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "info",
					},
					{
						parser.KeyTime:    "2027-01-01T00:00:01.000Z",
						parser.KeyLevel:   "ERROR",
						parser.KeyMessage: "error",
					},
				},
			},
			{
				name: "Attributes do not leak between records",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] first
  a: x
2026-12-31T15:00:00.000Z [INFO ] second
  b: y
`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "first",
						parser.KeyAttrs: map[string]any{
							"a": "x",
						},
					},
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "second",
						parser.KeyAttrs: map[string]any{
							"b": "y",
						},
					},
				},
			},
			{
				name: "Message without newline at end",
				r:    strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
					},
				},
			},
			{
				name: "Attribute without newline at end",
				r: strings.NewReader(`2026-12-31T15:00:00.000Z [INFO ] message
  a: x`),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: "message",
						parser.KeyAttrs: map[string]any{
							"a": "x",
						},
					},
				},
			},
			{
				name: "Lines longer than buffer",
				r:    strings.NewReader("2026-12-31T15:00:00.000Z [INFO ] " + long + "\n  a: " + long + "\n"),
				want: []map[string]any{
					{
						parser.KeyTime:    "2026-12-31T15:00:00.000Z",
						parser.KeyLevel:   "INFO",
						parser.KeyMessage: long,
						parser.KeyAttrs: map[string]any{
							"a": long,
						},
					},
				},
			},
		}
		for i, tt := range tests {
			t.Run(fmt.Sprintf("%02d. %s", i+1, tt.name), func(t *testing.T) {
				got, gotErr := parser.Parse(tt.r)

				require.NoError(t, gotErr)
				require.Equal(t, tt.want, got)
			})
		}
	})

	t.Run("Invalid format", func(t *testing.T) {
		tests := []struct {
			name string // description of this test case
			// Named input parameters for target function.
			r         io.Reader
			assertErr func(t *testing.T, err error)
		}{
			// Header
			{
				name: "Invalid header",
				r: strings.NewReader(`invalid
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 1, pe.Line)
				},
			},
			{
				name: "Unknown level",
				r: strings.NewReader(`[TRACE] message
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 1, pe.Line)
				},
			},
			{
				name: "Starts with attribute",
				r: strings.NewReader(`  a: x
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 1, pe.Line)
				},
			},

			// Message
			{
				name: "Uneven message indentation",
				r: strings.NewReader(`[INFO ] line1
  | line2
    | line3
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 3, pe.Line)
				},
			},

			// Attributes
			{
				name: "Unexpected attribute line",
				r: strings.NewReader(`[INFO ] message
  a: x
  invalid
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 3, pe.Line)
				},
			},
			{
				name: "Text without key",
				r: strings.NewReader(`[INFO ] message
  a: x
  | text
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 3, pe.Line)
				},
			},
			{
				name: "Invalid escape in attribute key",
				r: strings.NewReader(`[INFO ] message
  a: x
  "b\q": y
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 3, pe.Line)

					cause := errors.Unwrap(err)
					require.Error(t, cause)
					assert.ErrorIs(t, cause, strconv.ErrSyntax)
				},
			},
			{
				name: "Too deep after attribute",
				r: strings.NewReader(`[INFO ] message
  a: x
    b: y
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 3, pe.Line)
				},
			},

			// Groups
			{
				name: "Key only at end",
				r: strings.NewReader(`[INFO ] message
  g:
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 2, pe.Line)
				},
			},
			{
				name: "Empty group",
				r: strings.NewReader(`[INFO ] message
  g:
  a: x
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 3, pe.Line)
				},
			},
			{
				name: "Invalid escape in group key",
				r: strings.NewReader(`[INFO ] message
  "g\q":
    a: x
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 2, pe.Line)

					cause := errors.Unwrap(err)
					require.Error(t, cause)
					assert.ErrorIs(t, cause, strconv.ErrSyntax)
				},
			},
			{
				name: "Dedent to unknown depth",
				r: strings.NewReader(`[INFO ] message
  g:
      a: x
    b: y
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 4, pe.Line)
				},
			},

			// Records and input
			{
				name: "Blank line between records",
				r: strings.NewReader(`[INFO ] first

[INFO ] second
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 2, pe.Line)
				},
			},
			{
				name: "Error in later record",
				r: strings.NewReader(`[INFO ] first
  a: x
  b: y
[INFO ] second
invalid
`),
				assertErr: func(t *testing.T, err error) {
					var pe *parser.Error
					require.ErrorAs(t, err, &pe)
					assert.Equal(t, 5, pe.Line)
				},
			},
		}
		for i, tt := range tests {
			t.Run(fmt.Sprintf("%02d. %s", i+1, tt.name), func(t *testing.T) {
				_, gotErr := parser.Parse(tt.r)

				require.Error(t, gotErr)
				t.Logf("Actual error: %v", gotErr)
				tt.assertErr(t, gotErr)
			})
		}
	})

	t.Run("Read error", func(t *testing.T) {
		errRead := errors.New("read error")
		r := io.MultiReader(strings.NewReader("[INFO ] message\n"), iotest.ErrReader(errRead))

		_, gotErr := parser.Parse(r)

		t.Logf("Actual error: %v", gotErr)
		assert.ErrorIs(t, gotErr, errRead)
	})
}
