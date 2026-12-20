package parser_test

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strings"

	"github.com/today2098/tlog/internal/parser"
)

func ExampleParse() {
	const logs = `2006-01-02T15:04:05Z07:00 [INFO ] Starting application
[DEBUG] Debugging message
2006-01-02T15:04:06Z07:00 [WARN ] Low disk space
  name: component1
  number: 3
  size:
    available: 500MB
    total: 1GB
2006-01-02T15:04:07Z07:00 [ERROR] Failed to start service
`

	parsed, err := parser.Parse(strings.NewReader(logs))
	if err != nil {
		panic(err)
	}

	var buf bytes.Buffer
	if err := json.MarshalWrite(&buf, parsed, jsontext.WithIndent("  "), json.Deterministic(true)); err != nil {
		panic(err)
	}

	fmt.Println(buf.String())
	// Output:
	// [
	//   {
	//     "level": "INFO",
	//     "msg": "Starting application",
	//     "prefix": "2006-01-02T15:04:05Z07:00"
	//   },
	//   {
	//     "level": "DEBUG",
	//     "msg": "Debugging message"
	//   },
	//   {
	//     "attrs": {
	//       "name": "component1",
	//       "number": "3",
	//       "size": {
	//         "available": "500MB",
	//         "total": "1GB"
	//       }
	//     },
	//     "level": "WARN",
	//     "msg": "Low disk space",
	//     "prefix": "2006-01-02T15:04:06Z07:00"
	//   },
	//   {
	//     "level": "ERROR",
	//     "msg": "Failed to start service",
	//     "prefix": "2006-01-02T15:04:07Z07:00"
	//   }
	// ]
}
