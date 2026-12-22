package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

const maxLogFileSize = 5 << 20 // 5 MiB

// newLogger creates a logger that writes to stderr and a log file.
// If the log file cannot be opened, an error is returned so the caller can
// fall back to a stderr-only logger.
func newLogger(logFile string) (*slog.Logger, func(), error) {
	if err := os.MkdirAll(filepath.Dir(logFile), 0o755); err != nil {
		return nil, nil, fmt.Errorf("create log directory: %w", err)
	}

	// Keep log growth bounded by rotating once per startup when the file is large.
	if info, err := os.Stat(logFile); err == nil && info.Size() > maxLogFileSize {
		_ = os.Rename(logFile, logFile+".1")
	}

	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, fmt.Errorf("open log file: %w", err)
	}

	writer := io.MultiWriter(os.Stderr, file)
	logger := slog.New(slog.NewTextHandler(writer, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	return logger, func() { _ = file.Close() }, nil
}
