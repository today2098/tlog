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

type ErrorTextAppender struct{}

var _ encoding.TextAppender = (*ErrorTextAppender)(nil)

func (ErrorTextAppender) AppendText(b []byte) ([]byte, error) {
	return nil, errors.New("boom")
}

type PanicTextAppender struct{}

var _ encoding.TextAppender = (*PanicTextAppender)(nil)

func (PanicTextAppender) AppendText(b []byte) ([]byte, error) {
	panic("boom")
}

type TextMarshaler struct{}

var _ encoding.TextMarshaler = (*TextMarshaler)(nil)

func (TextMarshaler) MarshalText() ([]byte, error) {
	return []byte("text"), nil
}

type ErrorTextMarshaler struct{}

var _ encoding.TextMarshaler = (*ErrorTextMarshaler)(nil)

func (ErrorTextMarshaler) MarshalText() ([]byte, error) {
	return nil, errors.New("boom")
}

type PanicTextMarshaler struct{}

var _ encoding.TextMarshaler = (*PanicTextMarshaler)(nil)

func (PanicTextMarshaler) MarshalText() ([]byte, error) {
	panic("boom")
}

type PtrStringer struct {
	S string
}

var _ fmt.Stringer = (*PtrStringer)(nil)

func (p *PtrStringer) String() string {
	return p.S
}

type PanicStringer struct{}

var _ fmt.Stringer = (*PanicStringer)(nil)

func (PanicStringer) String() string {
	panic("boom")
}

type LoggingStringer struct {
	s      string
	logger *slog.Logger
}

var _ fmt.Stringer = (*LoggingStringer)(nil)

func NewLoggingStringer(s string, logger *slog.Logger) *LoggingStringer {
	return &LoggingStringer{
		s:      s,
		logger: logger,
	}
}

func (s *LoggingStringer) String() string {
	s.logger.Info("inner")
	return s.s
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
