package logging

import (
	"errors"
	"log/slog"
	"os"

	"github.com/kevinfrom/go-url-shortener/internal/config"
)

var logger *slog.Logger

func InitLogger(c *config.Config) error {
	if logger != nil {
		return errors.New("logger already initialized")
	}
	logLevel := slog.LevelInfo
	if c.Debug() {
		logLevel = slog.LevelDebug
	}
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: logLevel,
	})
	logger = slog.New(handler).With("port", c.Port())
	return nil
}

func GetLogger() (*slog.Logger, error) {
	if logger == nil {
		return logger, errors.New("logger not initialized")
	}
	return logger, nil
}
