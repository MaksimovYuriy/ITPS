package logger

import (
	"fmt"
	"log/slog"
	"os"
)

func New(path string) (*slog.Logger, *os.File, error) {
	file, err := os.OpenFile(
		path,
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0o600,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("open log file: %w", err)
	}

	logger := slog.New(slog.NewTextHandler(
		file,
		&slog.HandlerOptions{
			Level: slog.LevelInfo,
		},
	))
	return logger, file, nil
}
