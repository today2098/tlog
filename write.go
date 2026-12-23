package tlog

import (
	"bytes"
	"encoding"
	"fmt"
	"io"
	"log/slog"
	"reflect"
	"strconv"

	"github.com/fatih/color"
)

func writeLevel(w io.Writer, buf []byte, level slog.Level) error {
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

	buf = fmt.Appendf(buf[:0], "[%-5s]", level)
	_, err := w.Write(buf)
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

	colorKey.SetWriter(w)

	if _, err := io.WriteString(w, key); err != nil {
		colorKey.UnsetWriter(w)
		return err
	}

	colorKey.UnsetWriter(w)

	_, err := io.WriteString(w, ":\n")
	return err
}

func writeToLine(w io.Writer, key string, value []byte, indent string, depth int) error {
	if err := writeIndent(w, indent, depth); err != nil {
		return err
	}

	colorKey.SetWriter(w)

	if _, err := io.WriteString(w, key); err != nil {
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

func writeToMultiLine(w io.Writer, key string, value []byte, indent string, depth int) error {
	if err := writeKeyOnly(w, key, indent, depth); err != nil {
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

func writeKeyAndStringValue(w io.Writer, key string, value []byte, indent string, depth int) error {
	if bytes.ContainsRune(value, '\n') {
		return writeToMultiLine(w, key, value, indent, depth)
	}
	return writeToLine(w, key, value, indent, depth)
}

func appendAnyValue(buf []byte, value any) (rb []byte) {
	defer func() {
		if r := recover(); r != nil {
			if rv := reflect.ValueOf(value); rv.Kind() == reflect.Pointer && rv.IsNil() {
				rb = append(buf[:0], "<nil>"...)
				return
			}

			rb = fmt.Appendf(buf[:0], "!PANIC: %+v", r)
			return
		}
	}()

	switch v := value.(type) {
	case encoding.TextAppender:
		var err error
		if buf, err = v.AppendText(buf[:0]); err != nil {
			buf = fmt.Appendf(buf[:0], "!ERROR: %+v", err)
			return buf
		}
		return buf
	case encoding.TextMarshaler:
		b, err := v.MarshalText()
		if err != nil {
			buf = fmt.Appendf(buf[:0], "!ERROR: %+v", err)
			return buf
		}
		return b
	case []byte:
		buf = strconv.AppendQuote(buf[:0], string(v))
		return buf
	default:
		buf = fmt.Appendf(buf[:0], "%+v", value)
		return buf
	}
}

func writeKeyAndAnyValue(w io.Writer, buf []byte, key string, value any, indent string, depth int) error {
	buf = appendAnyValue(buf[:0], value)
	return writeKeyAndStringValue(w, key, buf, indent, depth)
}

func writeAttr(w io.Writer, buf []byte, attr slog.Attr, indent string, depth int, preWrite func(w io.Writer) error) error {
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
			if err := writeAttr(w, buf, a, indent, depth+offset, preWrite); err != nil {
				return err
			}
		}

		return nil
	case slog.KindBool:
		if err := preWrite(w); err != nil {
			return err
		}

		buf = strconv.AppendBool(buf[:0], attr.Value.Bool())
		return writeKeyAndStringValue(w, attr.Key, buf, indent, depth)
	case slog.KindDuration:
		if err := preWrite(w); err != nil {
			return err
		}

		buf = append(buf[:0], attr.Value.Duration().String()...)
		return writeKeyAndStringValue(w, attr.Key, buf, indent, depth)
	case slog.KindFloat64:
		if err := preWrite(w); err != nil {
			return err
		}

		buf = strconv.AppendFloat(buf[:0], attr.Value.Float64(), 'g', -1, 64)
		return writeKeyAndStringValue(w, attr.Key, buf, indent, depth)
	case slog.KindInt64:
		if err := preWrite(w); err != nil {
			return err
		}

		buf = strconv.AppendInt(buf[:0], attr.Value.Int64(), 10)
		return writeKeyAndStringValue(w, attr.Key, buf, indent, depth)
	case slog.KindString:
		if err := preWrite(w); err != nil {
			return err
		}

		buf = append(buf[:0], attr.Value.String()...)
		return writeKeyAndStringValue(w, attr.Key, buf, indent, depth)
	case slog.KindTime:
		if err := preWrite(w); err != nil {
			return err
		}

		buf = attr.Value.Time().AppendFormat(buf[:0], defaultTimeLayout)
		return writeKeyAndStringValue(w, attr.Key, buf, indent, depth)
	case slog.KindUint64:
		if err := preWrite(w); err != nil {
			return err
		}

		buf = strconv.AppendUint(buf[:0], attr.Value.Uint64(), 10)
		return writeKeyAndStringValue(w, attr.Key, buf, indent, depth)
	default:
		if err := preWrite(w); err != nil {
			return err
		}

		return writeKeyAndAnyValue(w, buf, attr.Key, attr.Value.Any(), indent, depth)
	}
}
