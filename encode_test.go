package tlog

import (
	"errors"
	"fmt"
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
			name: "Plain string",
			b:    []byte("..."),
			s:    "abcde",
			want: []byte(`abcde`),
		},
		{
			name: "Printable non-ASCII",
			b:    []byte("..."),
			s:    "あいうえお",
			want: []byte(`あいうえお`),
		},
		{
			name: "Empty string",
			b:    []byte("..."),
			s:    "",
			want: []byte(`""`),
		},
		{
			name: "Leading double quote",
			b:    []byte("..."),
			s:    `"abcde`,
			want: []byte(`"\"abcde"`),
		},
		{
			name: "Leading vertical bar",
			b:    []byte("..."),
			s:    "|abcde",
			want: []byte(`"|abcde"`),
		},
		{
			name: "Invalid UTF-8",
			b:    []byte("..."),
			s:    "a\xffb",
			want: []byte(`"a\xffb"`),
		},
		{
			name: "Space",
			b:    []byte("..."),
			s:    "a b",
			want: []byte(`"a b"`),
		},
		{
			name: "Newline",
			b:    []byte("..."),
			s:    "a\nb",
			want: []byte(`"a\nb"`),
		},
		{
			name: "Control character",
			b:    []byte("..."),
			s:    "a\x00b",
			want: []byte(`"a\x00b"`),
		},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("%02d. %s", i+1, tt.name), func(t *testing.T) {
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
			name: "encoding.TextAppender",
			b:    []byte("..."),
			a:    testutils.TextAppender{},
			want: []byte(`text`),
		},
		{
			name: "encoding.TextAppender error",
			b:    []byte("..."),
			a:    testutils.ErrorTextAppender{},
			want: []byte(`!ERROR: boom`),
		},
		{
			name: "encoding.TextAppender panic",
			b:    []byte("..."),
			a:    testutils.PanicTextAppender{},
			want: []byte(`!PANIC: boom`),
		},
		{
			name: "encoding.TextMarshaler",
			b:    []byte("..."),
			a:    testutils.TextMarshaler{},
			want: []byte(`text`),
		},
		{
			name: "encoding.TextMarshaler error",
			b:    []byte("..."),
			a:    testutils.ErrorTextMarshaler{},
			want: []byte(`!ERROR: boom`),
		},
		{
			name: "encoding.TextMarshaler panic",
			b:    []byte("..."),
			a:    testutils.PanicTextMarshaler{},
			want: []byte(`!PANIC: boom`),
		},
		{
			name: "[]byte",
			b:    []byte("..."),
			a:    []byte{'b', 'y', 't', 'e', 's'},
			want: []byte(`"bytes"`),
		},
		{
			name: "[]byte with control character",
			b:    []byte("..."),
			a:    []byte{'a', 'b', 'c', '\x00', 'd'},
			want: []byte(`"abc\x00d"`),
		},
		{
			name: "fmt.Stringer",
			b:    []byte("..."),
			a:    &testutils.PtrStringer{S: "stringer"},
			want: []byte(`stringer`),
		},
		{
			name: "fmt.Stringer panic",
			b:    []byte("..."),
			a:    testutils.PanicStringer{},
			want: []byte(`%!v(PANIC=String method: boom)`),
		},
		{
			name: "error",
			b:    []byte("..."),
			a:    errors.New("some error"),
			want: []byte(`some error`),
		},
		{
			name: "nil value",
			b:    []byte("..."),
			a:    nil,
			want: []byte(`<nil>`),
		},
		{
			name: "nil pointer",
			b:    []byte("..."),
			a:    (*testutils.TextAppender)(nil),
			want: []byte(`<nil>`),
		},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("%02d. %s", i+1, tt.name), func(t *testing.T) {
			got := appendAnyValue(tt.b, tt.a)
			assert.Equal(t, tt.want, got)
		})
	}
}
