package main

import (
	"github.com/n0rad/go-erlog/logs"
	_ "github.com/n0rad/go-erlog/register"
)

func main() {
	// the default logger, level defaults to INFO
	logs.Info("using the default logger")

	// a dedicated, named logger has its own independent level
	dedicated := logs.GetLog("my-component")
	dedicated.SetLevel(logs.TRACE)

	dedicated.Trace("this shows up, the dedicated logger is set to TRACE")
	logs.Trace("this does NOT show up, the default logger is still at INFO")

	dedicated.Info("dedicated logger, info level")
}
