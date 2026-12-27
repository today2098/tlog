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
	const logs = `2026-12-26T22:01:00.000Z [INFO ] Starting application
[DEBUG] Debugging message
2026-12-26T22:01:30.000Z [WARN ] Low disk space
  name: component1
  number: 3
  size:
    available: 500MB
    total: 1GB
2026-12-26T22:02:00.000Z [ERROR] Failed to start service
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
	//     "time": "2026-12-26T22:01:00.000Z"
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
	//     "time": "2026-12-26T22:01:30.000Z"
	//   },
	//   {
	//     "level": "ERROR",
	//     "msg": "Failed to start service",
	//     "time": "2026-12-26T22:02:00.000Z"
	//   }
	// ]
}
