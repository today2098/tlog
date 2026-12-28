package tlog

import (
	"encoding"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func appendKey(b []byte, s string) []byte {
	if needsQuoting(s) {
		return strconv.AppendQuote(b[:0], s)
	}
	return append(b[:0], s...)
}

func appendAnyValue(b []byte, a any) (rb []byte) {
	defer func() {
		if r := recover(); r != nil {
			if rv := reflect.ValueOf(a); rv.Kind() == reflect.Pointer && rv.IsNil() {
				rb = append(b[:0], "<nil>"...)
				return
			}

			rb = fmt.Appendf(b[:0], "!PANIC: %+v", r)
			return
		}
	}()

	switch v := a.(type) {
	case encoding.TextAppender:
		var err error
		if b, err = v.AppendText(b[:0]); err != nil {
			return fmt.Appendf(b[:0], "!ERROR: %+v", err)
		}
		return b
	case encoding.TextMarshaler:
		bb, err := v.MarshalText()
		if err != nil {
			return fmt.Appendf(b[:0], "!ERROR: %+v", err)
		}
		return bb
	case []byte:
		return strconv.AppendQuote(b[:0], string(v))
	default:
		return fmt.Appendf(b[:0], "%+v", a)
	}
}

func needsQuoting(s string) bool {
	if len(s) == 0 {
		return true
	}

	if strings.HasPrefix(s, `"`) || strings.HasPrefix(s, `| `) {
		return true
	}

	for _, r := range s {
		if r == utf8.RuneError || unicode.IsSpace(r) || !unicode.IsPrint(r) {
			return true
		}
	}

	return false
}
