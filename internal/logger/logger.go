package logger

import (
	"os"
	"time"

	"github.com/charmbracelet/log"
)

// Create a new logger with the given prefix and the keyvals
func Create(prefix string, keyvals ...any) *log.Logger {
	var base = log.NewWithOptions(os.Stderr, log.Options{
		ReportCaller:    true,
		ReportTimestamp: true,
		TimeFormat:      time.Kitchen,
		Prefix:          prefix,
	})

	return base.With(keyvals...)
}
