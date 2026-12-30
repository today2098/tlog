package tlog

import (
	"bytes"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
)

const rfc3339Milli = "2006-01-02T15:04:05.000Z07:00"

func writeTimestamp(w io.Writer, b []byte, ts time.Time) error {
	if ts.IsZero() {
		return nil
	}

	colorTimestamp.SetWriter(w)
	defer colorTimestamp.UnsetWriter(w)

	b = ts.AppendFormat(b[:0], rfc3339Milli)
	if _, err := w.Write(b); err != nil {
		return err
	}

	_, err := io.WriteString(w, " ")
	return err
}

func writeSource(w io.Writer, b []byte, src *slog.Source) error {
	if src == nil {
		return nil
	}

	colorSource.SetWriter(w)
	defer colorSource.UnsetWriter(w)

	if _, err := io.WriteString(w, src.File); err != nil {
		return err
	}

	if _, err := io.WriteString(w, ":"); err != nil {
		return err
	}

	b = strconv.AppendInt(b[:0], int64(src.Line), 10)
	if _, err := w.Write(b); err != nil {
		return err
	}

	_, err := io.WriteString(w, " ")
	return err
}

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

	b = append(b[:0], '[')

	var err error
	if b, err = level.AppendText(b); err != nil {
		return err
	}

	for len(b) < 6 {
		b = append(b, ' ')
	}

	b = append(b, ']')

	_, err = w.Write(b)
	return err
}

func writeMessage(w io.Writer, b []byte, msg string, indent string) error {
	if _, err := io.WriteString(w, " "); err != nil {
		return err
	}

	first, rest, multiline := strings.Cut(msg, "\n")

	if _, err := io.WriteString(w, first); err != nil {
		return err
	}

	if _, err := io.WriteString(w, "\n"); err != nil {
		return err
	}

	if !multiline {
		return nil
	}

	b = append(b[:0], rest...)
	return writeValueToMultiLine(w, b, indent, 1)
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
		if err := writeKeyOnlyToLine(w, key, indent, depth); err != nil {
			return err
		}
		return writeValueToMultiLine(w, value, indent, depth+1)
	}

	return writeKeyAndValueToLine(w, key, value, indent, depth)
}

func writeKeyOnlyToLine(w io.Writer, key []byte, indent string, depth int) error {
	if err := writeIndent(w, indent, depth); err != nil {
		return err
	}

	if err := writeKey(w, key); err != nil {
		return err
	}

	_, err := io.WriteString(w, ":\n")
	return err
}

func writeKeyAndValueToLine(w io.Writer, key, value []byte, indent string, depth int) error {
	if err := writeIndent(w, indent, depth); err != nil {
		return err
	}

	if err := writeKey(w, key); err != nil {
		return err
	}

	if _, err := io.WriteString(w, ": "); err != nil {
		return err
	}

	if _, err := w.Write(value); err != nil {
		return err
	}

	_, err := io.WriteString(w, "\n")
	return err
}

func writeValueToMultiLine(w io.Writer, value []byte, indent string, depth int) error {
	for line := range bytes.SplitSeq(value, []byte{'\n'}) {
		if err := writeIndent(w, indent, depth); err != nil {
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

func writeKey(w io.Writer, key []byte) error {
	colorKey.SetWriter(w)
	defer colorKey.UnsetWriter(w)

	_, err := w.Write(key)
	return err
}
