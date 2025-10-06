package logger

import (
	"fiber/dz/config"
	"log/slog"
	"os"
	"strings"

	slogformatter "github.com/samber/slog-formatter"
)

const (
	layout = "2006-01-02 15:04:05 MST"
)

func NewLogger(config *config.LoggerConfig) *slog.Logger {
	var handler slog.Handler

	var lvl = new(slog.LevelVar)
	switch strings.ToLower(config.Level) {
	case "debug":
		lvl.Set(slog.LevelDebug)
	case "info":
		lvl.Set(slog.LevelInfo)
	case "warn":
		lvl.Set(slog.LevelInfo)
	case "error":
		lvl.Set(slog.LevelError)
	default:
		lvl.Set(slog.LevelInfo)
	}

	if config.Format == "json" {
		handler = slogformatter.NewFormatterHandler(
			slogformatter.TimeFormatter(layout, nil),
		)(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
				Level: lvl,
			}),
		)
	} else {
		handler = slogformatter.NewFormatterHandler(
			slogformatter.TimeFormatter(layout, nil),
		)(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
				Level: lvl,
			}),
		)
	}
	return slog.New(handler)
}
