package parser

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"slices"
)

// Keys for the log entry map.
const (
	KeyPrefix  = "prefix"
	KeyLevel   = slog.LevelKey
	KeyMessage = slog.MessageKey
	KeyAttrs   = "attrs"
)

// ErrInvalidFormat indicates that the log format is invalid.
var ErrInvalidFormat = errors.New("invalid format")

var (
	reHeader      = regexp.MustCompile(`^(?:(.*?) )??\[((?:DEBUG|INFO|WARN|ERROR)(?:[+-]\d+)?) *\] (.*)$`)
	reKeyOnly     = regexp.MustCompile(`^(\s*)(.+?):$`)
	reKeyAndValue = regexp.MustCompile(`^(\s*)(.+?): (.*)$`)
	reTextValue   = regexp.MustCompile(`^(\s*)\| (.*)$`)
)

func extractHeader(line string) (map[string]any, string, error) {
	m := reHeader.FindStringSubmatch(line)
	if m == nil {
		return nil, "", fmt.Errorf("%w: header: %q", ErrInvalidFormat, line)
	}

	res := map[string]any{
		KeyLevel:   m[2],
		KeyMessage: nil,
	}

	if m[1] != "" {
		res[KeyPrefix] = m[1]
	}

	return res, m[3], nil
}

func extractKeyOnly(line string) (int, string, error) {
	m := reKeyOnly.FindStringSubmatch(line)
	if m == nil {
		return 0, "", fmt.Errorf("%w: key-only line: %q", ErrInvalidFormat, line)
	}

	return len(m[1]), m[2], nil
}

func extractKeyAndValue(line string) (int, string, string, error) {
	m := reKeyAndValue.FindStringSubmatch(line)
	if m == nil {
		return 0, "", "", fmt.Errorf("%w: key-and-value line: %q", ErrInvalidFormat, line)
	}

	return len(m[1]), m[2], m[3], nil
}

func extractTextValue(line string) (int, string, error) {
	m := reTextValue.FindStringSubmatch(line)
	if m == nil {
		return 0, "", fmt.Errorf("%w: text value line: %q", ErrInvalidFormat, line)
	}

	return len(m[1]), m[2], nil
}

// Parse parses the tlog from r and returns a slice of entries as maps.
func Parse(r io.Reader) ([]map[string]any, error) {
	type stateType int
	const (
		stateFirst stateType = iota
		stateHeader
		stateKeyOnly
		stateKeyAndValue
		stateTextValue
	)

	type group struct {
		depth int
		entry map[string]any
	}

	res := make([]map[string]any, 0)
	state := stateFirst
	var groups []group
	preKey := ""
	var buf bytes.Buffer

	checkEmptyGroup := func(depth int) error {
		if state == stateKeyOnly && depth <= groups[len(groups)-1].depth {
			return fmt.Errorf("%w: empty group exists", ErrInvalidFormat)
		}
		return nil
	}
	shrinkGroups := func(depth int) {
		for groups[len(groups)-1].depth >= depth {
			groups = groups[:len(groups)-1]
		}
	}
	cleanBuffer := func() error {
		switch state {
		case stateHeader:
			res[len(res)-1][KeyMessage] = buf.String()
			buf.Reset()
		case stateTextValue:
			groups[len(groups)-1].entry[preKey] = buf.String()
			buf.Reset()
		}
		return nil
	}
	setAttrs := func() {
		if state != stateFirst && state != stateHeader {
			res[len(res)-1][KeyAttrs] = groups[0].entry
		}
	}

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()

		switch {
		case state == stateFirst:
			header, msg, err := extractHeader(line)
			if err != nil {
				return nil, fmt.Errorf("first line must be a valid header: %w", err)
			}

			res = append(res, header)
			state = stateHeader
			groups = []group{{depth: -1, entry: make(map[string]any)}}
			if _, err := buf.WriteString(msg); err != nil {
				return nil, err
			}
		case state != stateKeyOnly && reHeader.MatchString(line):
			if err := checkEmptyGroup(-1); err != nil {
				return nil, err
			}
			if err := cleanBuffer(); err != nil {
				return nil, err
			}
			setAttrs()

			header, msg, err := extractHeader(line)
			if err != nil {
				return nil, err
			}

			res = append(res, header)
			state = stateHeader
			groups = []group{{depth: -1, entry: make(map[string]any)}}
			if _, err := buf.WriteString(msg); err != nil {
				return nil, err
			}
		case reKeyOnly.MatchString(line):
			if err := cleanBuffer(); err != nil {
				return nil, err
			}

			depth, key, err := extractKeyOnly(line)
			if err != nil {
				return nil, err
			}
			if err := checkEmptyGroup(depth); err != nil {
				return nil, err
			}

			state = stateKeyOnly
			entry := make(map[string]any)
			shrinkGroups(depth)
			groups[len(groups)-1].entry[key] = entry
			groups = append(groups, group{depth, entry})
			preKey = key
		case reKeyAndValue.MatchString(line):
			if err := cleanBuffer(); err != nil {
				return nil, err
			}

			depth, key, value, err := extractKeyAndValue(line)
			if err != nil {
				return nil, err
			}
			if err := checkEmptyGroup(depth); err != nil {
				return nil, err
			}

			state = stateKeyAndValue
			shrinkGroups(depth)
			groups[len(groups)-1].entry[key] = value
		case (state == stateKeyOnly || state == stateTextValue) && reTextValue.MatchString(line):
			if state == stateKeyOnly {
				groups = groups[:len(groups)-1]
			}

			depth, value, err := extractTextValue(line)
			if err != nil {
				return nil, err
			}
			if err := checkEmptyGroup(depth); err != nil {
				return nil, err
			}

			if state == stateTextValue {
				if _, err := buf.WriteRune('\n'); err != nil {
					return nil, err
				}
			}

			state = stateTextValue
			if _, err := buf.WriteString(value); err != nil {
				return nil, err
			}
		case state == stateHeader:
			if _, err := buf.WriteRune('\n'); err != nil {
				return nil, err
			}
			if _, err := buf.WriteString(line); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("%w: unexpected line: %q", ErrInvalidFormat, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if err := cleanBuffer(); err != nil {
		return nil, err
	}

	if err := checkEmptyGroup(-1); err != nil {
		return nil, err
	}

	setAttrs()

	return slices.Clip(res), nil
}
