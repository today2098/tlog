package tlog

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"strconv"

	"github.com/fatih/color"
)

func writeLevel(w io.Writer, b []byte, level slog.Level) error {
	var c *color.Color

	switch {
	case level < slog.LevelInfo:
		c = colorDebug
	case level < slog.LevelWarn:
		c = colorInfo
	case level < slog.LevelError:
		c = colorWarn
	default:
		c = colorError
	}

	c.SetWriter(w)
	defer c.UnsetWriter(w)

	b = fmt.Appendf(b[:0], "[%-5s]", level)
	_, err := w.Write(b)
	return err
}

func writeAttr(w io.Writer, b []byte, attr slog.Attr, indent string, depth int, preWrite func(w io.Writer, b []byte) error) error {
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
			preWrite = func(w io.Writer, b []byte) error {
				if seen {
					return nil
				}
				seen = true

				if err := parent(w, b); err != nil {
					return err
				}

				return writeKeyOnly(w, b, attr.Key, indent, depth)
			}
			offset = 1
		}

		for _, a := range attr.Value.Group() {
			if err := writeAttr(w, b, a, indent, depth+offset, preWrite); err != nil {
				return err
			}
		}

		return nil
	case slog.KindBool:
		if err := preWrite(w, b); err != nil {
			return err
		}

		b = appendKey(b[:0], attr.Key)
		bb := strconv.AppendBool(b[len(b):], attr.Value.Bool())
		return writeKeyAndValueEncoded(w, b, bb, indent, depth)
	case slog.KindDuration:
		if err := preWrite(w, b); err != nil {
			return err
		}

		b = appendKey(b[:0], attr.Key)
		bb := append(b[len(b):], attr.Value.Duration().String()...)
		return writeKeyAndValueEncoded(w, b, bb, indent, depth)
	case slog.KindFloat64:
		if err := preWrite(w, b); err != nil {
			return err
		}

		b = appendKey(b[:0], attr.Key)
		bb := strconv.AppendFloat(b[len(b):], attr.Value.Float64(), 'g', -1, 64)
		return writeKeyAndValueEncoded(w, b, bb, indent, depth)
	case slog.KindInt64:
		if err := preWrite(w, b); err != nil {
			return err
		}

		b = appendKey(b[:0], attr.Key)
		bb := strconv.AppendInt(b[len(b):], attr.Value.Int64(), 10)
		return writeKeyAndValueEncoded(w, b, bb, indent, depth)
	case slog.KindString:
		if err := preWrite(w, b); err != nil {
			return err
		}

		b = appendKey(b[:0], attr.Key)
		bb := append(b[len(b):], attr.Value.String()...)
		return writeKeyAndValueEncoded(w, b, bb, indent, depth)
	case slog.KindTime:
		if err := preWrite(w, b); err != nil {
			return err
		}

		b = appendKey(b[:0], attr.Key)
		bb := attr.Value.Time().AppendFormat(b[len(b):], rfc3339Milli)
		return writeKeyAndValueEncoded(w, b, bb, indent, depth)
	case slog.KindUint64:
		if err := preWrite(w, b); err != nil {
			return err
		}

		b = appendKey(b[:0], attr.Key)
		bb := strconv.AppendUint(b[len(b):], attr.Value.Uint64(), 10)
		return writeKeyAndValueEncoded(w, b, bb, indent, depth)
	default:
		if err := preWrite(w, b); err != nil {
			return err
		}

		return writeKeyAndValue(w, b, attr.Key, attr.Value.Any(), indent, depth)
	}
}

func writeKeyOnly(w io.Writer, b []byte, key, indent string, depth int) error {
	b = appendKey(b[:0], key)
	return writeKeyOnlyToLine(w, b, indent, depth)
}

func writeKeyAndValue(w io.Writer, b []byte, key string, value any, indent string, depth int) error {
	b = appendKey(b[:0], key)
	bb := appendAnyValue(b[len(b):], value)
	return writeKeyAndValueEncoded(w, b, bb, indent, depth)
}

func writeKeyAndValueEncoded(w io.Writer, key, value []byte, indent string, depth int) error {
	if bytes.ContainsRune(value, '\n') {
		return writeToMultiLine(w, key, value, indent, depth)
	}
	return writeToLine(w, key, value, indent, depth)
}

func writeKeyOnlyToLine(w io.Writer, key []byte, indent string, depth int) error {
	if err := writeIndent(w, indent, depth); err != nil {
		return err
	}

	colorKey.SetWriter(w)

	if _, err := w.Write(key); err != nil {
		colorKey.UnsetWriter(w)
		return err
	}

	colorKey.UnsetWriter(w)

	_, err := io.WriteString(w, ":\n")
	return err
}

func writeToLine(w io.Writer, key, value []byte, indent string, depth int) error {
	if err := writeIndent(w, indent, depth); err != nil {
		return err
	}

	colorKey.SetWriter(w)

	if _, err := w.Write(key); err != nil {
		colorKey.UnsetWriter(w)
		return err
	}

	colorKey.UnsetWriter(w)

	if _, err := io.WriteString(w, ": "); err != nil {
		return err
	}

	if _, err := w.Write(value); err != nil {
		return err
	}

	_, err := io.WriteString(w, "\n")
	return err
}

func writeToMultiLine(w io.Writer, key, value []byte, indent string, depth int) error {
	if err := writeKeyOnlyToLine(w, key, indent, depth); err != nil {
		return err
	}

	for line := range bytes.SplitSeq(value, []byte{'\n'}) {
		if err := writeIndent(w, indent, depth+1); err != nil {
			return err
		}

		colorVerticalBar.SetWriter(w)

		if _, err := io.WriteString(w, "|"); err != nil {
			colorVerticalBar.UnsetWriter(w)
			return err
		}

		colorVerticalBar.UnsetWriter(w)

		if _, err := io.WriteString(w, " "); err != nil {
			return err
		}

		if _, err := w.Write(line); err != nil {
			return err
		}

		if _, err := io.WriteString(w, "\n"); err != nil {
			return err
		}
	}

	return nil
}

func writeIndent(w io.Writer, unit string, depth int) error {
	for range depth {
		if _, err := io.WriteString(w, unit); err != nil {
			return err
		}
	}
	return nil
}
