package tlog

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/today2098/tlog/internal/testutils"
)

func Test_appendKey(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b    []byte
		s    string
		want []byte
	}{
		{
			name: "Plain string is written as is",
			b:    []byte("..."),
			s:    "abcde",
			want: []byte(`abcde`),
		},
		{
			name: "Printable non-ASCII key is written as is",
			b:    []byte("..."),
			s:    "あいうえお",
			want: []byte(`あいうえお`),
		},
		{
			name: "Empty string is quoted",
			b:    []byte("..."),
			s:    "",
			want: []byte(`""`),
		},
		{
			name: "Leading double quote is quoted and escaped",
			b:    []byte("..."),
			s:    `"abcde`,
			want: []byte(`"\"abcde"`),
		},
		{
			name: "Leading vertical bar is quoted",
			b:    []byte("..."),
			s:    "|abcde",
			want: []byte(`"|abcde"`),
		},
		{
			name: "Invalid UTF-8 is quoted and escaped",
			b:    []byte("..."),
			s:    "a\xffb",
			want: []byte(`"a\xffb"`),
		},
		{
			name: "Space is quoted",
			b:    []byte("..."),
			s:    "a b",
			want: []byte(`"a b"`),
		},
		{
			name: "Newline is quoted and escaped",
			b:    []byte("..."),
			s:    "a\nb",
			want: []byte(`"a\nb"`),
		},
		{
			name: "Control character is quoted and escaped",
			b:    []byte("..."),
			s:    "a\x00b",
			want: []byte(`"a\x00b"`),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := appendKey(tt.b, tt.s)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_appendAnyValue(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b    []byte
		a    any
		want []byte
	}{
		{
			name: "encoding.TextAppender uses AppendText",
			b:    []byte("..."),
			a:    testutils.TextAppender{},
			want: []byte(`text`),
		},
		{
			name: "encoding.TextAppender error is prefixed with !ERROR",
			b:    []byte("..."),
			a:    testutils.ErrorTextAppender{},
			want: []byte(`!ERROR: boom`),
		},
		{
			name: "encoding.TextAppender panic is prefixed with !PANIC",
			b:    []byte("..."),
			a:    testutils.PanicTextAppender{},
			want: []byte(`!PANIC: boom`),
		},
		{
			name: "encoding.TextMarshaler uses MarshalText",
			b:    []byte("..."),
			a:    testutils.TextMarshaler{},
			want: []byte(`text`),
		},
		{
			name: "encoding.TextMarshaler error is prefixed with !ERROR",
			b:    []byte("..."),
			a:    testutils.ErrorTextMarshaler{},
			want: []byte(`!ERROR: boom`),
		},
		{
			name: "encoding.TextMarshaler panic is prefixed with !PANIC",
			b:    []byte("..."),
			a:    testutils.PanicTextMarshaler{},
			want: []byte(`!PANIC: boom`),
		},
		{
			name: "[]byte is quoted",
			b:    []byte("..."),
			a:    []byte{'b', 'y', 't', 'e', 's'},
			want: []byte(`"bytes"`),
		},
		{
			name: "Control character in []byte is escaped",
			b:    []byte("..."),
			a:    []byte{'a', 'b', 'c', '\x00', 'd'},
			want: []byte(`"abc\x00d"`),
		},
		{
			name: "fmt.Stringer uses String",
			b:    []byte("..."),
			a:    &testutils.PtrStringer{S: "stringer"},
			want: []byte(`stringer`),
		},
		{
			name: "fmt.Stringer panic is reported by fmt",
			b:    []byte("..."),
			a:    testutils.PanicStringer{},
			want: []byte(`%!v(PANIC=String method: boom)`),
		},
		{
			name: "error uses Error",
			b:    []byte("..."),
			a:    errors.New("some error"),
			want: []byte(`some error`),
		},
		{
			name: "nil is written as <nil>",
			b:    []byte("..."),
			a:    nil,
			want: []byte(`<nil>`),
		},
		{
			name: "nil pointer is written as <nil>",
			b:    []byte("..."),
			a:    (*testutils.TextAppender)(nil),
			want: []byte(`<nil>`),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := appendAnyValue(tt.b, tt.a)
			assert.Equal(t, tt.want, got)
		})
	}
}
