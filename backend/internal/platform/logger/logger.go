package logger

import (
	"context"
	"io"
	"log/slog"
	"os"

	"whatsapp-concierge/backend/internal/platform/trace"
)

// New returns a JSON slog.Logger writing to w (defaults to os.Stdout).
func New(w io.Writer, level slog.Level) *slog.Logger {
	if w == nil {
		w = os.Stdout
	}
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
	return slog.New(h)
}

// WithTrace attaches trace_id from context to the logger if present.
func WithTrace(ctx context.Context, l *slog.Logger) *slog.Logger {
	if l == nil {
		return slog.Default()
	}
	if id := trace.FromContext(ctx); id != "" {
		return l.With("trace_id", id)
	}
	return l
}
