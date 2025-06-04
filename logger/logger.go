package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/lmittmann/tint"
)

func New(level, file string) (*slog.Logger, error) {
	var logFile io.WriteCloser

	if file == "" {
		logFile = os.Stdout
	} else {
		// Memory leak.
		f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec,mnd
		if err != nil {
			return nil, err
		}

		logFile = f
	}

	var leveler slog.Leveler

	switch strings.ToLower(level) {
	case "info":
		leveler = slog.LevelInfo
	case "debug":
		leveler = slog.LevelDebug
	case "warn":
		leveler = slog.LevelWarn
	case "error":
		leveler = slog.LevelError
	default:
		return nil, fmt.Errorf("unknown logging level: %s", level) //nolint:err113
	}

	var handler slog.Handler

	if strings.HasSuffix(file, ".json") {
		handler = slog.NewJSONHandler(logFile, &slog.HandlerOptions{
			AddSource: true,
			Level:     leveler,
		})
	} else {
		handler = tint.NewHandler(logFile, &tint.Options{
			AddSource: true,
			Level:     leveler,
			NoColor:   file != "",
		})
	}

	l := slog.New(handler)

	return l, nil
}
