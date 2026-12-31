package parser

import (
	"bytes"
	"io"
	"regexp"
	"strconv"
)

var (
	reHeader      = regexp.MustCompile(`^(?:(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}(?:Z|[+-]\d{2}:\d{2})) )?(?:(\S.*?:\d+) )??\[((?:DEBUG|INFO|WARN|ERROR)(?:[+-]\d+)?) *\] (.*)$`)
	reText        = regexp.MustCompile(`^(?: +)\| (.*)$`)
	reKeyOnly     = regexp.MustCompile(`^(?: +)("(?:[^"\\]|\\.)*"|[^\s"|]\S*?):$`)
	reKeyAndValue = regexp.MustCompile(`^(?: +)("(?:[^"\\]|\\.)*"|[^\s"|]\S*?): (.*?)$`)
)

// parser parses the text of a single record. Create a new parser for each record.
type parser struct {
	current []byte
	line    int
	rest    []byte
}

func newParser(raw []byte, offset int) *parser {
	return &parser{
		current: nil,
		line:    offset,
		rest:    raw,
	}
}

func (p *parser) do() (*record, error) {
	if ok := p.advance(); !ok {
		return nil, newError("empty input", nil, p.line, p.current)
	}

	time, src, level, msg, err := p.header()
	if err != nil {
		return nil, err
	}

	rec := &record{
		time:    time,
		source:  src,
		level:   level,
		message: msg,
		attrs:   nil,
	}

	if p.end() {
		return rec, nil
	}

	attrs, err := p.group(p.depth())
	if err != nil {
		return nil, err
	}
	rec.attrs = attrs

	if !p.end() {
		return nil, newError("unexpected indentation", nil, p.line, p.current)
	}

	return rec, nil
}

func (p *parser) header() (string, string, string, string, error) {
	time, source, level, msg, err := p.extractHeader()
	if err != nil {
		return "", "", "", "", err
	}

	buf := bytes.NewBuffer(msg)
	depth := -1
	for p.advance() && p.isText() {
		if depth == -1 {
			depth = p.depth()
		}
		if depth != p.depth() {
			return "", "", "", "", newError("unexpected indentation", nil, p.line, p.current)
		}

		text, err := p.extractText()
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

func (p *parser) group(depth int) ([]*attr, error) {
	var attrs []*attr

	for ok := true; ok && p.depth() == depth; {
		switch {
		case p.isKeyOnly():
			key, err := p.extractKeyOnly()
			if err != nil {
				return nil, err
			}

			if ok := p.advance(); !ok {
				return nil, newError("unexpected end after key-only line", nil, p.line, p.current)
			}
			if p.depth() <= depth {
				return nil, newError("unexpected indentation after key-only line", nil, p.line, p.current)
			}

			switch {
			case p.isText():
				text, err := p.text(p.depth())
				if err != nil {
					return nil, err
				}
				attrs = append(attrs, &attr{key: key, value: text})
			default:
				groupAttrs, err := p.group(p.depth())
				if err != nil {
					return nil, err
				}
				attrs = append(attrs, &attr{key: key, group: groupAttrs})
			}
		case p.isKeyAndValue():
			key, value, err := p.extractKeyAndValue()
			if err != nil {
				return nil, err
			}
			attrs = append(attrs, &attr{key: key, value: value})
			ok = p.advance()
		default:
			return nil, newError("unexpected attribute format", nil, p.line, p.current)
		}
	}

	return attrs, nil
}

func (p *parser) text(depth int) (string, error) {
	var buf bytes.Buffer

	first := true
	for ok := true; ok && p.depth() == depth && p.isText(); ok = p.advance() {
		if !first {
			if _, err := io.WriteString(&buf, "\n"); err != nil {
				return "", err
			}
		}
		first = false

		text, err := p.extractText()
		if err != nil {
			return "", err
		}

		if _, err := buf.Write(text); err != nil {
			return "", err
		}
	}

	return buf.String(), nil
}

func (p *parser) advance() bool {
	if len(p.rest) == 0 {
		p.current = p.current[:0]
		return false
	}
	p.current, p.rest, _ = bytes.Cut(p.rest, []byte("\n"))
	p.line++
	return true
}

func (p *parser) end() bool {
	return len(p.rest) == 0 && len(p.current) == 0
}

func (p *parser) isText() bool {
	return reText.Match(p.current)
}

func (p *parser) isKeyOnly() bool {
	return reKeyOnly.Match(p.current)
}

func (p *parser) isKeyAndValue() bool {
	return reKeyAndValue.Match(p.current)
}

func (p *parser) depth() int {
	return len(p.current) - len(bytes.TrimLeft(p.current, " "))
}

func (p *parser) extractHeader() (string, string, string, []byte, error) {
	m := reHeader.FindSubmatch(p.current)
	if m == nil {
		return "", "", "", nil, newError("unmatched header line", nil, p.line, p.current)
	}
	return string(m[1]), string(m[2]), string(m[3]), m[4], nil
}

func (p *parser) extractText() ([]byte, error) {
	m := reText.FindSubmatch(p.current)
	if m == nil {
		return nil, newError("unmatched text line", nil, p.line, p.current)
	}
	return m[1], nil
}

func (p *parser) extractKeyOnly() (string, error) {
	m := reKeyOnly.FindSubmatch(p.current)
	if m == nil {
		return "", newError("unmatched key-only line", nil, p.line, p.current)
	}

	key, err := mayUnquote(string(m[1]))
	if err != nil {
		return "", newError("try to unquote key", err, p.line, p.current)
	}

	return key, nil
}

func (p *parser) extractKeyAndValue() (string, string, error) {
	m := reKeyAndValue.FindSubmatch(p.current)
	if m == nil {
		return "", "", newError("unmatched key-and-value line", nil, p.line, p.current)
	}

	key, err := mayUnquote(string(m[1]))
	if err != nil {
		return "", "", newError("try to unquote key", err, p.line, p.current)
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
