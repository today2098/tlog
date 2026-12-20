package tlog

import (
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/fatih/color"
)

func writeLevel(w io.Writer, l slog.Level) (int, error) {
	var c *color.Color

	switch {
	case l < slog.LevelInfo:
		c = colorDebug
	case l < slog.LevelWarn:
		c = colorInfo
	case l < slog.LevelError:
		c = colorWarn
	default:
		c = colorError
	}

	return c.Fprintf(w, "[%-5s]", l)
}

func writeIndent(w io.Writer, unit string, depth int) (int, error) {
	return w.Write([]byte(strings.Repeat(unit, depth)))
}

func writeKeyOnly(w io.Writer, key, indent string, depth int) (int, error) {
	n, err := writeIndent(w, indent, depth)
	if err != nil {
		return 0, err
	}

	m, err := colorKey.Fprint(w, key)
	if err != nil {
		return 0, err
	}
	n += m

	m, err = w.Write([]byte(":\n"))
	return n + m, err
}

func writeToLine(w io.Writer, key, value, indent string, depth int) (int, error) {
	n, err := writeIndent(w, indent, depth)
	if err != nil {
		return 0, err
	}

	m, err := colorKey.Fprint(w, key)
	if err != nil {
		return 0, err
	}
	n += m

	if m, err = w.Write([]byte(": ")); err != nil {
		return 0, err
	}
	n += m

	if m, err = w.Write([]byte(value)); err != nil {
		return 0, err
	}
	n += m

	m, err = w.Write([]byte("\n"))
	return n + m, err
}

func writeToMultiLine(w io.Writer, key, value, indent string, depth int) (int, error) {
	n, err := writeKeyOnly(w, key, indent, depth)
	if err != nil {
		return 0, err
	}

	var b strings.Builder
	if _, err := writeIndent(&b, indent, depth+1); err != nil {
		return 0, err
	}

	if _, err = colorVerticalBar.Fprint(&b, "|"); err != nil {
		return 0, err
	}

	if _, err = b.WriteRune(' '); err != nil {
		return 0, err
	}

	prefix := []byte(b.String())
	for line := range strings.SplitAfterSeq(value, "\n") {
		m, err := w.Write(prefix)
		if err != nil {
			return 0, err
		}
		n += m

		if m, err = w.Write([]byte(line)); err != nil {
			return 0, err
		}
		n += m

		if strings.HasSuffix(line, "\n") {
			continue
		}

		if m, err = w.Write([]byte("\n")); err != nil {
			return 0, err
		}
		n += m
	}

	return n, nil
}

func writeKeyAndStringValue(w io.Writer, key, value, indent string, depth int) (int, error) {
	if strings.Contains(value, "\n") {
		return writeToMultiLine(w, key, value, indent, depth)
	}
	return writeToLine(w, key, value, indent, depth)
}

func writeKeyAndAnyValue(w io.Writer, key string, value any, indent string, depth int) (int, error) {
	switch v := value.(type) {
	case string:
		return writeKeyAndStringValue(w, key, v, indent, depth)
	case fmt.Stringer:
		return writeKeyAndStringValue(w, key, v.String(), indent, depth)
	case error:
		return writeKeyAndStringValue(w, key, v.Error(), indent, depth)
	default:
		return writeKeyAndStringValue(w, key, fmt.Sprintf("%+v", v), indent, depth)
	}
}

func writeAttr(w io.Writer, attr slog.Attr, indent string, depth int) (int, error) {
	attr.Value = attr.Value.Resolve()

	if attr.Equal(slog.Attr{}) {
		return 0, nil
	}

	switch attr.Value.Kind() {
	case slog.KindGroup:
		attrs := attr.Value.Group()
		if len(attrs) == 0 {
			return 0, nil
		}

		n := 0
		offset := 0
		if attr.Key != "" {
			m, err := writeKeyOnly(w, attr.Key, indent, depth)
			if err != nil {
				return 0, err
			}
			n += m
			offset++
		}

		for _, a := range attrs {
			m, err := writeAttr(w, a, indent, depth+offset)
			if err != nil {
				return 0, err
			}
			n += m
		}

		return n, nil
	case slog.KindString:
		return writeKeyAndStringValue(w, attr.Key, attr.Value.String(), indent, depth)
	default:
		return writeKeyAndAnyValue(w, attr.Key, attr.Value.Any(), indent, depth)
	}
}

const keyError = "!ERROR"

func writeError(w io.Writer, e error, indent string, depth int) (int, error) {
	if e == nil {
		return 0, nil
	}
	return writeKeyAndAnyValue(w, keyError, e, indent, depth)
}
