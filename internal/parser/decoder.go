package parser

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strconv"
)

type decoderError struct {
	err  error
	msg  string
	line int
	data []byte
}

var _ error = (*decoderError)(nil)

func newDecoderError(err error, msg string, line int, data []byte) *decoderError {
	return &decoderError{
		err:  err,
		msg:  msg,
		line: line,
		data: data,
	}
}

func (e *decoderError) Error() string {
	return fmt.Sprintf("%v: %s: line %d: %q", e.err, e.msg, e.line, e.data)
}

func (e *decoderError) Unwrap() error {
	return e.err
}

var (
	reHeader      = regexp.MustCompile(`^(?:(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}(?:Z|[+-]\d{2}:\d{2})) )?(?:(\S.*?:\d+) )??\[((?:DEBUG|INFO|WARN|ERROR)(?:[+-]\d+)?) *\] (.*)$`)
	reText        = regexp.MustCompile(`^(?: +)\| (.*)$`)
	reKeyOnly     = regexp.MustCompile(`^(?: +)("(?:[^"\\]|\\.)*"|[^\s"|]\S*?):$`)
	reKeyAndValue = regexp.MustCompile(`^(?: +)("(?:[^"\\]|\\.)*"|[^\s"|]\S*?): (.*?)$`)
)

// decoder decodes the text of a single record. Create a new decoder
// for each record.
type decoder struct {
	current []byte
	line    int
	rest    []byte
}

func newDecoder(b []byte) *decoder {
	return &decoder{
		current: nil,
		line:    0,
		rest:    b,
	}
}

func (d *decoder) decode() (*record, error) {
	if ok := d.advance(); !ok {
		return nil, fmt.Errorf("%w: empty input", ErrInvalidFormat)
	}

	time, source, level, msg, err := d.header()
	if err != nil {
		return nil, err
	}

	rec := &record{
		time:    time,
		source:  source,
		level:   level,
		message: msg,
		attrs:   nil,
	}

	if d.end() {
		return rec, nil
	}

	attrs, err := d.group(d.depth())
	if err != nil {
		return nil, err
	}
	rec.attrs = attrs

	if !d.end() {
		return nil, newDecoderError(ErrInvalidFormat, "unexpected indentation", d.line, d.current)
	}

	return rec, nil
}

func (d *decoder) header() (string, string, string, string, error) {
	time, source, level, msg, err := d.extractHeader()
	if err != nil {
		return "", "", "", "", err
	}

	buf := bytes.NewBuffer(msg)
	depth := -1
	for d.advance() && d.isText() {
		if depth == -1 {
			depth = d.depth()
		}
		if depth != d.depth() {
			return "", "", "", "", newDecoderError(ErrInvalidFormat, "unexpected indentation", d.line, d.current)
		}

		text, err := d.extractText()
		if err != nil {
			return "", "", "", "", err
		}

		if _, err := io.WriteString(buf, "\n"); err != nil {
			return "", "", "", "", err
		}

		if _, err := buf.Write(text); err != nil {
			return "", "", "", "", err
		}
	}

	return time, source, level, buf.String(), nil
}

func (d *decoder) group(depth int) ([]*attr, error) {
	var attrs []*attr

	for ok := true; ok && d.depth() == depth; {
		switch {
		case d.isKeyOnly():
			key, err := d.extractKeyOnly()
			if err != nil {
				return nil, err
			}

			if ok := d.advance(); !ok {
				return nil, newDecoderError(ErrInvalidFormat, "unexpected end after key-only line", d.line, d.current)
			}
			if d.depth() <= depth {
				return nil, newDecoderError(ErrInvalidFormat, "unexpected indentation after key-only line", d.line, d.current)
			}

			switch {
			case d.isText():
				text, err := d.text(d.depth())
				if err != nil {
					return nil, err
				}
				attrs = append(attrs, &attr{key: key, value: text})
			default:
				groupAttrs, err := d.group(d.depth())
				if err != nil {
					return nil, err
				}
				attrs = append(attrs, &attr{key: key, group: groupAttrs})
			}
		case d.isKeyAndValue():
			key, value, err := d.extractKeyAndValue()
			if err != nil {
				return nil, err
			}
			attrs = append(attrs, &attr{key: key, value: value})
			ok = d.advance()
		default:
			return nil, newDecoderError(ErrInvalidFormat, "unexpected attribute format", d.line, d.current)
		}
	}

	return attrs, nil
}

func (d *decoder) text(depth int) (string, error) {
	var buf bytes.Buffer

	first := true
	for ok := true; ok && d.depth() == depth && d.isText(); ok = d.advance() {
		if !first {
			if _, err := io.WriteString(&buf, "\n"); err != nil {
				return "", err
			}
		}
		first = false

		text, err := d.extractText()
		if err != nil {
			return "", err
		}

		if _, err := buf.Write(text); err != nil {
			return "", err
		}
	}

	return buf.String(), nil
}

func (d *decoder) advance() bool {
	if len(d.rest) == 0 {
		d.current = d.current[:0]
		return false
	}
	d.current, d.rest, _ = bytes.Cut(d.rest, []byte("\n"))
	d.line++
	return true
}

func (d *decoder) end() bool {
	return len(d.rest) == 0 && len(d.current) == 0
}

func (d *decoder) isText() bool {
	return reText.Match(d.current)
}

func (d *decoder) isKeyOnly() bool {
	return reKeyOnly.Match(d.current)
}

func (d *decoder) isKeyAndValue() bool {
	return reKeyAndValue.Match(d.current)
}

func (d *decoder) depth() int {
	return len(d.current) - len(bytes.TrimLeft(d.current, " "))
}

func (d *decoder) extractHeader() (string, string, string, []byte, error) {
	m := reHeader.FindSubmatch(d.current)
	if m == nil {
		return "", "", "", nil, newDecoderError(ErrInvalidFormat, "unmatched header line", d.line, d.current)
	}
	return string(m[1]), string(m[2]), string(m[3]), m[4], nil
}

func (d *decoder) extractText() ([]byte, error) {
	m := reText.FindSubmatch(d.current)
	if m == nil {
		return nil, newDecoderError(ErrInvalidFormat, "unmatched text line", d.line, d.current)
	}
	return m[1], nil
}

func (d *decoder) extractKeyOnly() (string, error) {
	m := reKeyOnly.FindSubmatch(d.current)
	if m == nil {
		return "", newDecoderError(ErrInvalidFormat, "unmatched key-only line", d.line, d.current)
	}

	key, err := mayUnquote(string(m[1]))
	if err != nil {
		return "", newDecoderError(ErrInvalidFormat, "invalid quoted key", d.line, d.current)
	}

	return key, nil
}

func (d *decoder) extractKeyAndValue() (string, string, error) {
	m := reKeyAndValue.FindSubmatch(d.current)
	if m == nil {
		return "", "", newDecoderError(ErrInvalidFormat, "unmatched key-and-value line", d.line, d.current)
	}

	key, err := mayUnquote(string(m[1]))
	if err != nil {
		return "", "", newDecoderError(ErrInvalidFormat, "invalid quoted key", d.line, d.current)
	}

	return key, string(m[2]), nil
}

func mayUnquote(s string) (string, error) {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		unquoted, err := strconv.Unquote(s)
		if err != nil {
			return s, err
		}
		return unquoted, nil
	}
	return s, nil
}
