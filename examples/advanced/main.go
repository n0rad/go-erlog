package main

import (
	"os"

	"github.com/n0rad/go-erlog/data"
	"github.com/n0rad/go-erlog/logs"
	_ "github.com/n0rad/go-erlog/register"
)

func main() {
	logger := logs.GetLog("newlog") // another logger

	//	logger.(*erlog.ErlogLogger).Appenders[0].(*erlog.ErlogWriterAppender).Out = os.Stdout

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
