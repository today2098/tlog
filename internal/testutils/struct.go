package testutils

import (
	"encoding"
	"errors"
	"fmt"
	"log/slog"
)

type TextAppender struct{}

var _ encoding.TextAppender = (*TextAppender)(nil)

func (TextAppender) AppendText(b []byte) ([]byte, error) {
	return append(b, "text"...), nil
}

type TextAppenderE struct{}

var _ encoding.TextAppender = (*TextAppenderE)(nil)

func (TextAppenderE) AppendText(b []byte) ([]byte, error) {
	return nil, errors.New("boom")
}

type TextAppenderP struct{}

var _ encoding.TextAppender = (*TextAppenderP)(nil)

func (TextAppenderP) AppendText(b []byte) ([]byte, error) {
	panic("boom")
}

type TextMarshaler struct{}

var _ encoding.TextMarshaler = (*TextMarshaler)(nil)

func (TextMarshaler) MarshalText() ([]byte, error) {
	return []byte("text"), nil
}

type TextMarshalerE struct{}

var _ encoding.TextMarshaler = (*TextMarshalerE)(nil)

func (TextMarshalerE) MarshalText() ([]byte, error) {
	return nil, errors.New("boom")
}

type TextMarshalerP struct{}

var _ encoding.TextMarshaler = (*TextMarshalerP)(nil)

func (TextMarshalerP) MarshalText() ([]byte, error) {
	panic("boom")
}

type StringerPtr struct {
	S string
}

var _ fmt.Stringer = (*StringerPtr)(nil)

func (p *StringerPtr) String() string {
	return p.S
}

type StringerP struct{}

var _ fmt.Stringer = (*StringerP)(nil)

func (StringerP) String() string {
	panic("boom")
}

type StringLogValuer struct{}

var _ slog.LogValuer = (*StringLogValuer)(nil)

func (StringLogValuer) LogValue() slog.Value {
	return slog.StringValue("x")
}

type GroupLogValuer struct{}

var _ slog.LogValuer = (*GroupLogValuer)(nil)

func (GroupLogValuer) LogValue() slog.Value {
	return slog.GroupValue(slog.String("a", "x"))
}

type ChainLogValuer struct{}

var _ slog.LogValuer = (*ChainLogValuer)(nil)

func (ChainLogValuer) LogValue() slog.Value {
	return slog.AnyValue(GroupLogValuer{})
}
