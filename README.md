# tlog

[![Go Reference](https://pkg.go.dev/badge/github.com/today2098/tlog.svg)](https://pkg.go.dev/github.com/today2098/tlog)

tlog provides a [`log/slog`](https://pkg.go.dev/log/slog) handler that formats log records as human-readable text for terminals and other text-based environments.
It indents attributes to show how groups are nested.

The implementation follows the [slog-handler-guide](https://go.dev/s/slog-handler-guide).

## Installation

```sh
go get github.com/today2098/tlog
```

## Example

Output:

![output](docs/example.png)

Code:

```go
package main

import (
    "log/slog"
    "os"

    "github.com/today2098/tlog"
)

func main() {
    handler := tlog.NewHandler(os.Stdout, tlog.WithLevel(slog.LevelDebug))
    slog.SetDefault(slog.New(handler))

    slog.Info("This is an info message",
        slog.String("method", "GET"),
        slog.String("path", "/api/v1/resource"),
        slog.Group("response",
            slog.Int("status", 200),
        ),
    )

    slog.Warn("This is a warning message")
    slog.Error("This is an error message")
    slog.Debug("This is a debug message",
        slog.String("key", `tlog makes multiline strings easy to read.

This sentence starts on a new line.`),
    )
}
```
