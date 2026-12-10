package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"runtime"

	"github.com/essp/essp/internal/infrastructure/config"
)

type ctxKey string

const (
	requestIDKey ctxKey = "request_id"
	tenantIDKey  ctxKey = "tenant_id"
	environmentIDKey ctxKey = "environment_id"
)

// Logger wraps slog.Logger with helper methods
type Logger struct {
	*slog.Logger
}

// New creates a new logger based on configuration
func New(cfg *config.LoggingConfig) *Logger {
	var handler slog.Handler
	opts := &slog.HandlerOptions{
		Level:     parseLevel(cfg.Level),
		AddSource: cfg.AddSource,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// Customize time format
			if a.Key == slog.TimeKey {
				return slog.Attr{Key: "timestamp", Value: a.Value}
			}
			return a
		},
	}

	switch cfg.Format {
	case "json":
		handler = slog.NewJSONHandler(os.Stdout, opts)
	case "text":
		handler = slog.NewTextHandler(os.Stdout, opts)
	default:
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	return &Logger{Logger: slog.New(handler)}
}

// NewWithWriter creates a logger writing to a custom writer (useful for testing)
func NewWithWriter(w io.Writer, cfg *config.LoggingConfig) *Logger {
	opts := &slog.HandlerOptions{
		Level:     parseLevel(cfg.Level),
		AddSource: cfg.AddSource,
	}
	handler := slog.NewJSONHandler(w, opts)
	return &Logger{Logger: slog.New(handler)}
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// WithRequestID returns a logger with request ID in context
func (l *Logger) WithRequestID(ctx context.Context, requestID string) *Logger {
	return &Logger{Logger: l.Logger.With("request_id", requestID)}
}

// WithTenant returns a logger with tenant info
func (l *Logger) WithTenant(ctx context.Context, tenantID, environmentID string) *Logger {
	return &Logger{Logger: l.Logger.With("tenant_id", tenantID, "environment_id", environmentID)}
}

// FromContext extracts logger from context or returns default
func FromContext(ctx context.Context, defaultLogger *Logger) *Logger {
	if logger, ok := ctx.Value(ctxKey("logger")).(*Logger); ok {
		return logger
	}
	return defaultLogger
}

// ContextWithLogger returns a new context with logger attached
func ContextWithLogger(ctx context.Context, logger *Logger) context.Context {
	return context.WithValue(ctx, ctxKey("logger"), logger)
}

// RequestIDFromContext extracts request ID from context
func RequestIDFromContext(ctx context.Context) string {
	if v := ctx.Value(requestIDKey); v != nil {
		return v.(string)
	}
	return ""
}

// TenantIDFromContext extracts tenant ID from context
func TenantIDFromContext(ctx context.Context) string {
	if v := ctx.Value(tenantIDKey); v != nil {
		return v.(string)
	}
	return ""
}

// EnvironmentIDFromContext extracts environment ID from context
func EnvironmentIDFromContext(ctx context.Context) string {
	if v := ctx.Value(environmentIDKey); v != nil {
		return v.(string)
	}
	return ""
}

// ContextWithRequestID returns a new context with request ID
func ContextWithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// ContextWithTenant returns a new context with tenant info
func ContextWithTenant(ctx context.Context, tenantID, environmentID string) context.Context {
	ctx = context.WithValue(ctx, tenantIDKey, tenantID)
	ctx = context.WithValue(ctx, environmentIDKey, environmentID)
	return ctx
}

// Helper to get caller info for AddSource
func callerInfo() string {
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		return ""
	}
	return file + ":" + string(rune(line))
}