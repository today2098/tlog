package parser

import "fmt"

// Error represents an error that occurred while parsing tlog output.
// It includes the underlying error if any, a message, the line number,
// and the raw data.
type Error struct {
	Message string
	cause   error
	Line    int
	data    []byte
}

var _ error = (*Error)(nil)

func newError(msg string, cause error, line int, data []byte) *Error {
	return &Error{
		Message: msg,
		cause:   cause,
		Line:    line,
		data:    data,
	}
}

func (e *Error) Error() string {
	if e.cause == nil {
		return fmt.Sprintf("%s: line %d: %q", e.Message, e.Line, e.data)
	}
	return fmt.Sprintf("%s: %v: line %d: %q", e.Message, e.cause, e.Line, e.data)
}

func (e *Error) Unwrap() error {
	return e.cause
}
