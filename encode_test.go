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
			name: "Empty",
			b:    []byte("..."),
			s:    ``,
			want: []byte(`""`),
		},
		{
			name: "Starts with double quote",
			b:    []byte("..."),
			s:    `"key`,
			want: []byte(`"\"key"`),
		},
		{
			name: "Has '|' prefix followed by space",
			b:    []byte("..."),
			s:    `| key`,
			want: []byte(`"| key"`),
		},
		{
			name: "Has '|' prefix followed by non-space character",
			b:    []byte("..."),
			s:    `|key`,
			want: []byte(`|key`),
		},
		{
			name: "Has invalid UTF-8",
			b:    []byte("..."),
			s:    "a\xffb",
			want: []byte(`"a\xffb"`),
		},
		{
			name: "Has space",
			b:    []byte("..."),
			s:    `a b`,
			want: []byte(`"a b"`),
		},
		{
			name: "Has newline",
			b:    []byte("..."),
			s:    "a\nb",
			want: []byte(`"a\nb"`),
		},
		{
			name: "Has control character",
			b:    []byte("..."),
			s:    "a\x00b",
			want: []byte(`"a\x00b"`),
		},
		{
			name: "Has no special characters",
			b:    []byte("..."),
			s:    "key",
			want: []byte(`key`),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := appendKey(tt.b, tt.s)
			t.Logf("Actual: %s", got)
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
			name: "encoding.TextAppender with error",
			b:    []byte("..."),
			a:    testutils.TextAppenderE{},
			want: []byte(`!ERROR: boom`),
		},
		{
			name: "encoding.TextAppender with panic",
			b:    []byte("..."),
			a:    testutils.TextAppenderP{},
			want: []byte(`!PANIC: boom`),
		},
		{
			name: "encoding.TextMarshaler",
			b:    []byte("..."),
			a:    testutils.TextMarshaler{},
			want: []byte(`text`),
		},
		{
			name: "encoding.TextMarshaler with error",
			b:    []byte("..."),
			a:    testutils.TextMarshalerE{},
			want: []byte(`!ERROR: boom`),
		},
		{
			name: "encoding.TextMarshaler with panic",
			b:    []byte("..."),
			a:    testutils.TextMarshalerP{},
			want: []byte(`!PANIC: boom`),
		},
		{
			name: "[]byte is quoted",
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
			a:    &testutils.StringerPtr{S: "stringer"},
			want: []byte(`stringer`),
		},
		{
			name: "fmt.Stringer with panic",
			b:    []byte("..."),
			a:    testutils.StringerP{},
			want: []byte(`%!v(PANIC=String method: boom)`),
		},
		{
			name: "error",
			b:    []byte("..."),
			a:    errors.New("some error"),
			want: []byte(`some error`),
		},
		{
			name: "nil",
			b:    []byte("..."),
			a:    nil,
			want: []byte(`<nil>`),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := appendAnyValue(tt.b, tt.a)
			t.Logf("Actual: %s", got)
			assert.Equal(t, tt.want, got)
		})
	}
}
