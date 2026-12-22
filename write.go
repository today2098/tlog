package tlog

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/fatih/color"
)

func writeLevel(w io.Writer, l slog.Level) error {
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

	_, err := c.Fprintf(w, "[%-5s]", l)
	return err
}

func writeIndent(w io.Writer, unit string, depth int) error {
	for range depth {
		if _, err := io.WriteString(w, unit); err != nil {
			return err
		}
	}
	return nil
}

func writeKeyOnly(w io.Writer, key, indent string, depth int) error {
	if err := writeIndent(w, indent, depth); err != nil {
		return err
	}

	if _, err := colorKey.Fprint(w, key); err != nil {
		return err
	}

	_, err := io.WriteString(w, ":\n")
	return err
}

func writeToLine(w io.Writer, key, value, indent string, depth int) error {
	if err := writeIndent(w, indent, depth); err != nil {
		return err
	}

	if _, err := colorKey.Fprint(w, key); err != nil {
		return err
	}

	if _, err := io.WriteString(w, ": "); err != nil {
		return err
	}

	if _, err := io.WriteString(w, value); err != nil {
		return err
	}

	_, err := io.WriteString(w, "\n")
	return err
}

func writeToMultiLine(w io.Writer, key, value, indent string, depth int) error {
	if err := writeKeyOnly(w, key, indent, depth); err != nil {
		return err
	}

	var b bytes.Buffer
	if err := writeIndent(&b, indent, depth+1); err != nil {
		return err
	}

	if _, err := colorVerticalBar.Fprint(&b, "|"); err != nil {
		return err
	}

	if _, err := b.WriteRune(' '); err != nil {
		return err
	}

	for line := range strings.SplitSeq(value, "\n") {
		if _, err := w.Write(b.Bytes()); err != nil {
			return err
		}

		if _, err := io.WriteString(w, line); err != nil {
			return err
		}

		if _, err := io.WriteString(w, "\n"); err != nil {
			return err
		}
	}

	return nil
}

func writeKeyAndStringValue(w io.Writer, key, value, indent string, depth int) error {
	if strings.Contains(value, "\n") {
		return writeToMultiLine(w, key, value, indent, depth)
	}
	return writeToLine(w, key, value, indent, depth)
}

func writeKeyAndAnyValue(w io.Writer, key string, value any, indent string, depth int) error {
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

func writeAttr(w io.Writer, attr slog.Attr, indent string, depth int, preWrite func(w io.Writer) error) error {
	attr.Value = attr.Value.Resolve()

	if attr.Equal(slog.Attr{}) {
		return nil
	}

	switch attr.Value.Kind() {
	case slog.KindGroup:
		offset := 0
		if attr.Key != "" {
			seen := false
			parent := preWrite
			preWrite = func(w io.Writer) error {
				if seen {
					return nil
				}
				seen = true

				if err := parent(w); err != nil {
					return err
				}

				return writeKeyOnly(w, attr.Key, indent, depth)
			}

			offset = 1
		}

		for _, a := range attr.Value.Group() {
			if err := writeAttr(w, a, indent, depth+offset, preWrite); err != nil {
				return err
			}
		}

		return nil
	case slog.KindString:
		if err := preWrite(w); err != nil {
			return err
		}

		return writeKeyAndStringValue(w, attr.Key, attr.Value.String(), indent, depth)
	default:
		if err := preWrite(w); err != nil {
			return err
		}

		return writeKeyAndAnyValue(w, attr.Key, attr.Value.Any(), indent, depth)
	}
}

const keyError = "!ERROR"

func writeError(w io.Writer, e error, indent string, depth int) error {
	if e == nil {
		return nil
	}
	return writeKeyAndAnyValue(w, keyError, e, indent, depth)
}
