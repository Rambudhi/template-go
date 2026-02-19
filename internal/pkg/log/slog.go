//go:build slog || (!zerolog && !slog)

package log

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger struct{ sl *slog.Logger }

// Init initialize the logger
func Init(opts Options) *Logger {
	levelMap := map[LogLevel]slog.Level{
		LogLevelInfo:  slog.LevelInfo,
		LogLevelDebug: slog.LevelDebug,
		LogLevelError: slog.LevelError,
		LogLevelWarn:  slog.LevelWarn,
	}

	if opts.UseFile != nil {
		lj := lumberjack.Logger{
			Filename:   opts.UseFile.Filename,
			MaxSize:    opts.UseFile.MaxSizeMB,
			MaxAge:     opts.UseFile.MaxAge,
			MaxBackups: opts.UseFile.MaxBackups,
			LocalTime:  true,
			Compress:   true,
		}

		opts.Writer = io.MultiWriter(&lj, opts.Writer)
	}

	var h slog.Handler
	switch opts.LogType {
	case LogTypeText:
		h = slog.NewTextHandler(opts.Writer, &slog.HandlerOptions{
			AddSource: false,
			Level:     levelMap[opts.MinLevel],
		})

	case LogTypeJSON:
		h = slog.NewJSONHandler(opts.Writer, &slog.HandlerOptions{
			AddSource: false,
			Level:     levelMap[opts.MinLevel],
		})

	default:
		panic("unknown log type: " + opts.LogType)
	}

	return &Logger{slog.New(h)}
}

// Info logs Info message
func (l *Logger) Info(ctx context.Context, msg string, args ...any) {
	l.sl.LogAttrs(ctx, slog.LevelInfo, msg, formatLog(ctx, args...)...)
}

// Warn logs Warning message
func (l *Logger) Warn(ctx context.Context, msg string, args ...any) {
	l.sl.LogAttrs(ctx, slog.LevelWarn, msg, formatLog(ctx, args...)...)
}

// Error logs Error message
func (l *Logger) Error(ctx context.Context, msg string, args ...any) {
	l.sl.LogAttrs(ctx, slog.LevelError, msg, formatLog(ctx, args...)...)
}

// Debug logs Debug
func (l *Logger) Debug(ctx context.Context, msg string, args ...any) {
	l.sl.LogAttrs(ctx, slog.LevelDebug, msg, formatLog(ctx, args...)...)
}

// Fatal logs with error level and panics
//
// THIS SHOULD NOT BE USED UNLESS NECESSARY
func (l *Logger) Fatal(ctx context.Context, msg string, args ...any) {
	l.sl.LogAttrs(ctx, slog.LevelError, msg, formatLog(ctx, args...)...)
	panic(fmt.Sprintln("fatal error:"+msg, args))
}

// Info logs Info using global logger
func Info(ctx context.Context, msg string, args ...any) {
	log.sl.LogAttrs(ctx, slog.LevelInfo, msg, formatLog(ctx, args...)...)
}

// Warn logs Warning using global logger
func Warn(ctx context.Context, msg string, args ...any) {
	log.sl.LogAttrs(ctx, slog.LevelWarn, msg, formatLog(ctx, args...)...)
}

// Error logs Error using global logger
func Error(ctx context.Context, msg string, args ...any) {
	log.sl.LogAttrs(ctx, slog.LevelError, msg, formatLog(ctx, args...)...)
}

// Debug logs Debug level using global logger
func Debug(ctx context.Context, msg string, args ...any) {
	log.sl.LogAttrs(ctx, slog.LevelDebug, msg, formatLog(ctx, args...)...)
}

// Fatal logs to error and panics
//
// THIS SHOULD NOT BE USED UNLESS NECESSARY
func Fatal(ctx context.Context, msg string, args ...any) {
	log.sl.LogAttrs(ctx, slog.LevelError, msg, formatLog(ctx, args...)...)
	panic(fmt.Sprintln("fatal error:"+msg, args))
}

func (l *Logger) HTTPLogTraffic(ctx context.Context, targetComponent, method, uri string, header http.Header, requestBody, responseBody []byte, status int, lag time.Duration) {
	attrs := prepareHTTPLog(ctx, targetComponent, method, uri, header, requestBody, responseBody, status, lag)
	l.sl.LogAttrs(ctx, slog.LevelInfo, "HTTP-TRAFFIC", attrs...)
}

func HTTPLogTraffic(ctx context.Context, targetComponent, method, uri string, header http.Header, requestBody, responseBody []byte, status int, lag time.Duration) {
	attrs := prepareHTTPLog(ctx, targetComponent, method, uri, header, requestBody, responseBody, status, lag)
	log.sl.LogAttrs(ctx, slog.LevelInfo, "HTTP-TRAFFIC", attrs...)
}

func prepareHTTPLog(ctx context.Context, targetComponent, method, uri string, header http.Header, requestBody, responseBody []byte, status int, lag time.Duration) []slog.Attr {
	attrs := prepareSlogAttrs(ctx)
	attrs = append(attrs, slog.String("target_component", targetComponent))
	attrs = append(attrs, slog.String("method", method))
	attrs = append(attrs, slog.String("path", uri))
	attrs = append(attrs, slog.Any("header", header))

	if len(requestBody) > 0 {
		attrs = append(attrs, slog.String("request", string(requestBody)))
	} else {
		attrs = append(attrs, slog.String("request", ""))
	}

	if len(responseBody) > 0 {
		attrs = append(attrs, slog.String("response", string(responseBody)))
	} else {
		attrs = append(attrs, slog.String("response", ""))
	}

	attrs = append(attrs, slog.Int("status", status))
	attrs = append(attrs, slog.String("lag", lag.String()))

	return attrs
}

func formatLog(ctx context.Context, args ...any) []slog.Attr {
	attrs := prepareSlogAttrs(ctx)
	for i := range args {
		key := fmt.Sprintf("x_data_%d", i+1)
		attrs = append(attrs, slog.Any(key, args[i]))
	}

	return attrs
}

func prepareSlogAttrs(ctx context.Context) []slog.Attr {
	metadata := ExtractLoggerMetadata(ctx)
	return []slog.Attr{
		slog.String("x_app_name", metadata.AppName),
		slog.String("x_app_version", metadata.AppVersion),
		slog.String("x_app_tag", metadata.Tag),
		slog.String("x_app_port", metadata.AppPort),
		slog.String("x_app_thread_id", metadata.ThreadID),
	}
}
