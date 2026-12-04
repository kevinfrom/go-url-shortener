package logging

import (
	"log/slog"
	"os"

	"github.com/kevinfrom/go-url-shortener/internal/config"
)

func NewLogger(c config.Config) *slog.Logger {
	logLevel := slog.LevelInfo
	if c.Debug() {
		logLevel = slog.LevelDebug
	}
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: logLevel,
	})
	return slog.New(handler).With("port", c.Port())
}
