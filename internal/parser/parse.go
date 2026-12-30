// Package parser parses the text written by tlog.Handler and returns the
// records as maps. It is intended for use in tests.
//
// A record is a header line followed by indented attributes:
//
//	2027-01-01T00:00:00.000Z [INFO ] message
//	  key: value
//	  group:
//	    key: value
//	  multiline:
//	    | line1
//	    | line2
//
// Colored output is not supported.
package parser

import (
	"errors"
	"io"
	"log/slog"
)

// Keys of the maps returned by [Parse].
const (
	KeyTime    = slog.TimeKey
	KeySource  = slog.SourceKey
	KeyLevel   = slog.LevelKey
	KeyMessage = slog.MessageKey
	KeyAttrs   = "attrs"
)

// Parse reads tlog output from r and returns one map per record, in input order.
//
// Each map has [KeyLevel] and [KeyMessage]. [KeyTime], [KeySource], and
// [KeyAttrs] are present only if the record has them. The value of [KeyAttrs]
// is a map[string]any in which groups are nested maps and all other values are
// strings. If a key is repeated in the same group, the last one wins.
//
// If the input is malformed, the returned error is a [*ParseError] that wraps
// [ErrInvalidFormat].
func Parse(r io.Reader) ([]map[string]any, error) {
	res := make([]map[string]any, 0)

	rd := newReader(r)
	for {
		raw, offset, err := rd.next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		offset--

		rec, err := newDecoder(raw).decode()
		if err != nil {
			if de, ok := errors.AsType[*decoderError](err); ok {
				return nil, newParseError(de.err, de.msg, de.line+offset, de.data)
			}
			return nil, err
		}

		mp := map[string]any{
			KeyLevel:   rec.level,
			KeyMessage: rec.message,
		}

		if rec.time != "" {
			mp[KeyTime] = rec.time
		}

		if rec.source != "" {
			mp[KeySource] = rec.source
		}

		if len(rec.attrs) > 0 {
			mp[KeyAttrs] = attrsToMap(rec.attrs)
		}

		res = append(res, mp)
	}

	return res, nil
}

func attrsToMap(attrs []*attr) map[string]any {
	m := make(map[string]any, len(attrs))

	for _, a := range attrs {
		if a.group != nil {
			m[a.key] = attrsToMap(a.group)
		} else {
			m[a.key] = a.value
		}
	}

	return m
}
