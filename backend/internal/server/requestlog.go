package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

type slogLogFormatter struct {
	logger *slog.Logger
}

type slogLogEntry struct {
	logger *slog.Logger
	start  time.Time
	req    *http.Request
}

func newSlogLogFormatter(logger *slog.Logger) middleware.LogFormatter {
	return &slogLogFormatter{logger: logger}
}

func (f *slogLogFormatter) NewLogEntry(r *http.Request) middleware.LogEntry {
	return &slogLogEntry{
		logger: f.logger,
		start:  time.Now(),
		req:    r,
	}
}

func (e *slogLogEntry) Write(status, bytes int, header http.Header, elapsed time.Duration, extra interface{}) {
	requestID := middleware.GetReqID(e.req.Context())
	e.logger.Info("http_request",
		"request_id", requestID,
		"method", e.req.Method,
		"path", e.req.URL.Path,
		"status", status,
		"bytes", bytes,
		"remote", e.req.RemoteAddr,
		"duration_ms", elapsed.Milliseconds(),
	)
}

func (e *slogLogEntry) Panic(v interface{}, stack []byte) {
	e.logger.Error("http_panic",
		"method", e.req.Method,
		"path", e.req.URL.Path,
		"panic", v,
		"stack", string(stack),
	)
}
