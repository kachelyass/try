package logging

import (
	"io"
	"log/slog"
	"net"
	"os"
)

func New(level string, logstashAddr string) *slog.Logger {
	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}
	writer := io.Writer(os.Stdout)
	if logstashAddr != "" {
		if conn, err := net.Dial("tcp", logstashAddr); err == nil {
			writer = io.MultiWriter(os.Stdout, conn)
		}
	}
	return slog.New(slog.NewJSONHandler(writer, &slog.HandlerOptions{Level: slogLevel}))
}
