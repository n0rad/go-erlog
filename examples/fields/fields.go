package main

import (
	"os"

	"github.com/n0rad/go-erlog/data"
	"github.com/n0rad/go-erlog/logs"
	_ "github.com/n0rad/go-erlog/register"
)

func main() {
	logs.SetLevel(logs.TRACE)

	// a single field
	logs.WithField("dir", "/src/my/path").Info("Cannot open directory")

	// multiple fields at once
	logs.WithFields(data.WithField("dir", "/src/my/path").WithField("count", 42)).Warn("Cannot process")

	// fields added incrementally on the same entry
	logs.WithField("dir", "/src/my/path").WithField("count", 42).Info("Processing directory")

	// an error together with a field
	path := "/toto/titi/tata"
	if err := os.Mkdir(path, 0777); err != nil {
		logs.WithE(err).WithField("dir", path).Warn("Cannot create dir")
	}
}
