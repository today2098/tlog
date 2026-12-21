package tlog

import (
	"bytes"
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
	return io.WriteString(w, strings.Repeat(unit, depth))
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

	m, err = io.WriteString(w, ":\n")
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

	if m, err = io.WriteString(w, ": "); err != nil {
		return 0, err
	}
	n += m

	if m, err = io.WriteString(w, value); err != nil {
		return 0, err
	}
	n += m

	m, err = io.WriteString(w, "\n")
	return n + m, err
}

func writeToMultiLine(w io.Writer, key, value, indent string, depth int) (int, error) {
	n, err := writeKeyOnly(w, key, indent, depth)
	if err != nil {
		return 0, err
	}

	var b bytes.Buffer
	if _, err := writeIndent(&b, indent, depth+1); err != nil {
		return 0, err
	}

	if _, err = colorVerticalBar.Fprint(&b, "|"); err != nil {
		return 0, err
	}

	if _, err = b.WriteRune(' '); err != nil {
		return 0, err
	}

	for line := range strings.SplitAfterSeq(value, "\n") {
		m, err := w.Write(b.Bytes())
		if err != nil {
			return 0, err
		}
		n += m

		if m, err = io.WriteString(w, line); err != nil {
			return 0, err
		}
		n += m

		if strings.HasSuffix(line, "\n") {
			continue
		}

		if m, err = io.WriteString(w, "\n"); err != nil {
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

func writeAttr(w io.Writer, attr slog.Attr, indent string, depth int, preWrite func(w io.Writer) (int, error)) (int, error) {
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

		offset := 0
		if attr.Key != "" {
			seen := false
			parent := preWrite
			preWrite = func(w io.Writer) (int, error) {
				if seen {
					return 0, nil
				}
				seen = true

				n, err := parent(w)
				if err != nil {
					return 0, err
				}

				m, err := writeKeyOnly(w, attr.Key, indent, depth)
				return n + m, err
			}

			offset = 1
		}

		n := 0
		for _, a := range attrs {
			m, err := writeAttr(w, a, indent, depth+offset, preWrite)
			if err != nil {
				return 0, err
			}
			n += m
		}

		return n, nil
	case slog.KindString:
		n, err := preWrite(w)
		if err != nil {
			return 0, err
		}

		m, err := writeKeyAndStringValue(w, attr.Key, attr.Value.String(), indent, depth)
		return n + m, err
	default:
		n, err := preWrite(w)
		if err != nil {
			return 0, err
		}

		m, err := writeKeyAndAnyValue(w, attr.Key, attr.Value.Any(), indent, depth)
		return n + m, err
	}
}

const keyError = "!ERROR"

func writeError(w io.Writer, e error, indent string, depth int) (int, error) {
	if e == nil {
		return 0, nil
	}
	return writeKeyAndAnyValue(w, keyError, e, indent, depth)
}
