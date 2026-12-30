package parser

import (
	"errors"
	"fmt"
)

// ErrInvalidFormat indicates that the input is not valid tlog output.
var ErrInvalidFormat = errors.New("invalid format")

// ParseError represents an error that occurred while parsing tlog output.
// It includes the underlying error, a message, the line number, and the
// raw data.
type ParseError struct {
	err     error
	Message string
	Line    int
	data    []byte
}

var _ error = (*ParseError)(nil)

func newParseError(err error, msg string, line int, data []byte) *ParseError {
	return &ParseError{
		err:     err,
		Message: msg,
		Line:    line,
		data:    data,
	}
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("%v: %s: line %d: %q", e.err, e.Message, e.Line, e.data)
}

func (e *ParseError) Unwrap() error {
	return e.err
}
