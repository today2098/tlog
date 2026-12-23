package testdata

import (
	"encoding"
	"errors"
	"slices"
)

type TextAppender struct {
	V []byte
}

var _ encoding.TextAppender = (*TextAppender)(nil)

func (t *TextAppender) AppendText(b []byte) ([]byte, error) {
	return append(b, t.V...), nil
}

type TextMarshaler struct {
	V []byte
}

var _ encoding.TextMarshaler = (*TextMarshaler)(nil)

func (t *TextMarshaler) MarshalText() ([]byte, error) {
	return slices.Clip(t.V), nil
}

type TextAppenderE struct{}

var _ encoding.TextAppender = (*TextAppenderE)(nil)

func (t *TextAppenderE) AppendText(b []byte) ([]byte, error) {
	return nil, errors.New("TextAppenderE")
}

type TextMarshalerE struct{}

var _ encoding.TextMarshaler = (*TextMarshalerE)(nil)

func (t *TextMarshalerE) MarshalText() ([]byte, error) {
	return nil, errors.New("TextMarshalerE")
}

type TextMarshalerP struct{}

var _ encoding.TextMarshaler = (*TextMarshalerP)(nil)

func (t *TextMarshalerP) MarshalText() ([]byte, error) {
	panic("TextMarshalerP")
}
