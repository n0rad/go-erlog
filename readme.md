# Go erlog

*this is experimental*

In a fusion of logrus and go-errors logic with improvement to provide:
- a logging api supporting fields and stacktrace
- a logging implementation supporting multiple appenders
- log level by appenders
- trace log level
- fields to errors
- stacktrace to errors
- errors to log transformation without losing fields or stackstrace

# install

```shell
go get github.com/n0rad/go-erlog
```

# usage

basic (see [examples/basic](examples/basic)) :
```go
package main

import (
	"github.com/n0rad/go-erlog/logs" // the api
	_ "github.com/n0rad/go-erlog/register" // use erlog implementation, with default appender (colored to stderr)
)

func main() {
	logs.SetLevel(logs.TRACE) // default is INFO

	logs.Trace("I'm trace")
	logs.Debug("I'm debug")
	logs.Info("I'm info")
	logs.Warn("I'm warn")
	logs.Error("I'm error")

	func() {
		defer func() { recover() }()
		func() { logs.Panic("I'm panic") }()
	}()

	logs.Fatal("I'm fatal")
}
```

will produce

![basic](docs/basic.png)

advanced (see [examples/advanced](examples/advanced)) : a dedicated named logger (independent level/appenders from the default one), and logging the same error two ways - through the fluent API and by building a `logs.Entry` manually
```go
package main

import (
	"os"

	"github.com/n0rad/go-erlog/data"
	"github.com/n0rad/go-erlog/logs"
	_ "github.com/n0rad/go-erlog/register"
)

func main() {
	logger := logs.GetLog("newlog") // another logger

	path := "/toto/config"
	if err := os.Mkdir(path, 0777); err != nil {
		logs.WithEF(err, data.WithField("dir", path)).Info("Failed to create config directory")

		// same failure, logged manually via LogEntry through the dedicated logger instead of the default one
		logger.LogEntry(&logs.Entry{
			Fields:  data.WithField("dir", path),
			Level:   logs.WARN,
			Err:     err,
			Message: "Failed to create config directory (via dedicated logger)",
		})
	}

	logger.Info("Dedicated logger is ready")
	logger.Info("Dedicated logger example finished")
}
```

will produce

![advanced](docs/advanced.png)

fields (see [examples/fields](examples/fields)) : attaching structured fields to a log entry, either one at a time or all at once
```go
logs.WithField("dir", "/src/my/path").Info("Cannot open directory")

logs.WithFields(data.WithField("dir", "/src/my/path").WithField("count", 42)).Warn("Cannot process")

if err := os.Mkdir(path, 0777); err != nil {
	logs.WithE(err).WithField("dir", path).Warn("Cannot create dir")
}
```

will produce

![fields](docs/fields.png)

json (see [examples/json](examples/json)) : swap `register` for `register-json` to get one JSON object per line instead of colored text, handy for log shipping
```go
import _ "github.com/n0rad/go-erlog/register-json"
```

will produce

![json](docs/json.png)

# errors

`errs.EntryError` wraps one or more underlying errors and can carry structured
fields plus a stacktrace, so an error keeps enough context to be logged
usefully at the point it's finally handled instead of only at the point it
occurred.

wrapping an error, with fields :
```go
package main

import (
	"os"

	"github.com/n0rad/go-erlog/data"
	"github.com/n0rad/go-erlog/errs"
	"github.com/n0rad/go-erlog/logs"
	_ "github.com/n0rad/go-erlog/register"
)

func readConfig(path string) error {
	if _, err := os.ReadFile(path); err != nil {
		// WithEF wraps err and attaches fields describing the failure context
		return errs.WithEF(err, data.WithField("path", path), "Failed to read config file")
	}
	return nil
}

func main() {
	if err := readConfig("/etc/myapp/config.yaml"); err != nil {
		logs.WithE(err).Error("Startup failed")
	}
}
```

adding fields/errors incrementally with the fluent API :
```go
err := errs.With("Failed to process batch").
	WithField("batch", 42).
	WithFields(data.WithField("retryable", true).WithField("size", 128)).
	WithErr(someLowLevelErr)
```

wrapping multiple causes at once :
```go
// e.g. several validations failed independently, keep every cause
err := errs.With("Batch validation failed").WithErrs(err1, err2, err3)
```

checking for a specific sentinel error, even deep inside wrapped `Errs` :
```go
_, err := os.Open(path)
wrapped := errs.WithEF(err, data.WithField("path", path), "Failed to open file")

if errs.Is(wrapped, os.ErrNotExist) {
	// handled: wrapped ultimately contains os.ErrNotExist
}
```
`errs.Is` recursively searches every error in `Errs` (and their own nested
`Errs`, if they are themselves `*EntryError`), so it still matches even when
the sentinel is buried several `WithE`/`WithErr` calls deep. Use `errs.IsExact`
instead when you only want to compare `e1` directly against `e2` (same
pointer, or same `*EntryError` message, or same `Error()` string) without
descending into wrapped causes.


