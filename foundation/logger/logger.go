// Package logger provides a structured, context-aware logger interface and constructor.
package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
)

// Interface defines the minimal logger contract used by the application.
type Interface interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
	Warn(msg string, args ...any)
	Debug(msg string, args ...any)
	With(args ...any) Interface
	WithGroup(name string) Interface
}

// slogAdapter adapts *slog.Logger to Interface.
type slogAdapter struct {
	*slog.Logger
}

func (s slogAdapter) With(args ...any) Interface {
	return slogAdapter{Logger: s.Logger.With(args...)}
}

func (s slogAdapter) WithGroup(name string) Interface {
	return slogAdapter{Logger: s.Logger.WithGroup(name)}
}

// New returns a new logger writing JSON to w. If w is nil, os.Stdout is used.
func New(w io.Writer) Interface {
	if w == nil {
		w = os.Stdout
	}
	return slogAdapter{
		Logger: slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo})),
	}
}

// FromContext returns the logger from ctx if set, otherwise a no-op logger.
// Middleware can set the logger with context.WithValue(ctx, loggerKey, l).
func FromContext(ctx context.Context) Interface {
	if l, ok := ctx.Value(contextKey{}).(Interface); ok {
		return l
	}
	return New(os.Stdout)
}

// contextKey is used to store the logger in context.
type contextKey struct{}

// WithContext returns a copy of ctx with the logger attached.
func WithContext(ctx context.Context, l Interface) context.Context {
	return context.WithValue(ctx, contextKey{}, l)
}
