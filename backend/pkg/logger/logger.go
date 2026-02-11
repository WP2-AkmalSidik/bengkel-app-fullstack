package logger

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

type contextKey string

const (
	correlationIDKey contextKey = "correlation_id"
)

// Logger wraps zerolog.Logger for structured logging.
type Logger struct {
	log zerolog.Logger
}

// New creates a new Logger instance.
func New(level string, pretty bool) *Logger {
	var writer io.Writer = os.Stdout

	if pretty {
		writer = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
	}

	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.InfoLevel
	}

	log := zerolog.New(writer).
		Level(lvl).
		With().
		Timestamp().
		Caller().
		Logger()

	return &Logger{log: log}
}

// WithCorrelationID adds correlation ID to context.
func WithCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, correlationIDKey, id)
}

// CorrelationIDFromContext extracts correlation ID from context.
func CorrelationIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value(correlationIDKey).(string); ok {
		return id
	}
	return ""
}

func (l *Logger) withContext(ctx context.Context) *zerolog.Logger {
	logCtx := l.log.With()
	if id := CorrelationIDFromContext(ctx); id != "" {
		logCtx = logCtx.Str("correlation_id", id)
	}
	logger := logCtx.Logger()
	return &logger
}

// Info logs an info-level message.
func (l *Logger) Info(ctx context.Context, msg string, fields ...map[string]interface{}) {
	event := l.withContext(ctx).Info()
	if len(fields) > 0 {
		event = event.Fields(fields[0])
	}
	event.Msg(msg)
}

// Error logs an error-level message.
func (l *Logger) Error(ctx context.Context, msg string, err error, fields ...map[string]interface{}) {
	event := l.withContext(ctx).Error()
	if err != nil {
		event = event.Err(err)
	}
	if len(fields) > 0 {
		event = event.Fields(fields[0])
	}
	event.Msg(msg)
}

// Warn logs a warn-level message.
func (l *Logger) Warn(ctx context.Context, msg string, fields ...map[string]interface{}) {
	event := l.withContext(ctx).Warn()
	if len(fields) > 0 {
		event = event.Fields(fields[0])
	}
	event.Msg(msg)
}

// Debug logs a debug-level message.
func (l *Logger) Debug(ctx context.Context, msg string, fields ...map[string]interface{}) {
	event := l.withContext(ctx).Debug()
	if len(fields) > 0 {
		event = event.Fields(fields[0])
	}
	event.Msg(msg)
}

// Fatal logs a fatal-level message and exits.
func (l *Logger) Fatal(ctx context.Context, msg string, err error) {
	l.withContext(ctx).Fatal().Err(err).Msg(msg)
}

// GetZerolog returns the underlying zerolog.Logger for Fiber adapter.
func (l *Logger) GetZerolog() zerolog.Logger {
	return l.log
}
