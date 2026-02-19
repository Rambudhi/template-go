//go:build zerolog

package log

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/rs/zerolog"
	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger struct{ zl zerolog.Logger }

// Init initialize the logger
func Init(opts Options) *Logger {
	if opts.UseFile != nil {
		opts.Writer = zerolog.MultiLevelWriter(opts.Writer, &lumberjack.Logger{
			Filename:   opts.UseFile.Filename,
			MaxSize:    opts.UseFile.MaxSizeMB,
			MaxAge:     opts.UseFile.MaxAge,
			MaxBackups: opts.UseFile.MaxBackups,
			LocalTime:  true,
			Compress:   true,
		})
	}

	// zerolog only knows json formatted logs
	zl := zerolog.New(opts.Writer).With().Timestamp().Logger()

	switch opts.MinLevel {
	case LogLevelDebug:
		zl = zl.Level(zerolog.DebugLevel)
	case LogLevelInfo:
		zl = zl.Level(zerolog.InfoLevel)
	case LogLevelWarn:
		zl = zl.Level(zerolog.WarnLevel)
	case LogLevelError:
		zl = zl.Level(zerolog.ErrorLevel)
	default:
		zl = zl.Level(zerolog.InfoLevel)
	}

	return &Logger{zl}
}

// Info logs Info using global logger.
// Args should be passed as alternating key-value pairs (string, any, string, any, ...).
func (l *Logger) Info(ctx context.Context, msg string, args ...any) {
	e := l.zl.Info().Ctx(ctx)
	e = formatLogs(e, ctx, args)
	e.Msg(msg)
}

// Warn logs Warning using global logger.
// Args should be passed as alternating key-value pairs (string, any, string, any, ...).
func (l *Logger) Warn(ctx context.Context, msg string, args ...any) {
	e := l.zl.Warn().Ctx(ctx)
	e = formatLogs(e, ctx, args)
	e.Msg(msg)
}

// Error logs Error using global logger.
// Args should be passed as alternating key-value pairs (string, any, string, any, ...).
func (l *Logger) Error(ctx context.Context, msg string, args ...any) {
	e := l.zl.Error().Ctx(ctx)
	e = formatLogs(e, ctx, args)
	e.Msg(msg)
}

// Debug logs Debug level using global logger.
// Args should be passed as alternating key-value pairs (string, any, string, any, ...).
func (l *Logger) Debug(ctx context.Context, msg string, args ...any) {
	e := l.zl.Debug().Ctx(ctx)
	e = formatLogs(e, ctx, args)
	e.Msg(msg)
}

// Fatal logs to error and panics.
//
// THIS SHOULD NOT BE USED UNLESS NECESSARY
func (l *Logger) Fatal(ctx context.Context, msg string, args ...any) {
	e := l.zl.Fatal().Ctx(ctx)
	e = formatLogs(e, ctx, args)
	e.Msg(msg)
	// Note: zerolog.Fatal() already calls os.Exit(1), so panic is redundant
	// but keeping it for consistency with slog implementation
	panic(fmt.Sprintln("fatal error:"+msg, args))
}

// ----------------------------------------------

// Info logs Info using global logger.
// Args should be passed as alternating key-value pairs (string, any, string, any, ...).
func Info(ctx context.Context, msg string, args ...any) {
	e := log.zl.Info().Ctx(ctx)
	e = formatLogs(e, ctx, args)
	e.Msg(msg)
}

// Warn logs Warning using global logger.
// Args should be passed as alternating key-value pairs (string, any, string, any, ...).
func Warn(ctx context.Context, msg string, args ...any) {
	e := log.zl.Warn().Ctx(ctx)
	e = formatLogs(e, ctx, args)
	e.Msg(msg)
}

// Error logs Error using global logger.
// Args should be passed as alternating key-value pairs (string, any, string, any, ...).
func Error(ctx context.Context, msg string, args ...any) {
	e := log.zl.Error().Ctx(ctx)
	e = formatLogs(e, ctx, args)
	e.Msg(msg)
}

// Debug logs Debug level using global logger.
// Args should be passed as alternating key-value pairs (string, any, string, any, ...).
func Debug(ctx context.Context, msg string, args ...any) {
	e := log.zl.Debug().Ctx(ctx)
	e = formatLogs(e, ctx, args)
	e.Msg(msg)
}

// Fatal logs to error and panics.
//
// THIS SHOULD NOT BE USED UNLESS NECESSARY
func Fatal(ctx context.Context, msg string, args ...any) {
	e := log.zl.Fatal().Ctx(ctx)
	e = formatLogs(e, ctx, args)
	e.Msg(msg)
	// Note: zerolog.Fatal() already calls os.Exit(1), so panic is redundant
	// but keeping it for consistency with slog implementation
	panic(fmt.Sprintln("fatal error:"+msg, args))
}

func (l *Logger) HTTPLogTraffic(ctx context.Context, targetComponent, method, uri string, header http.Header, requestBody, responseBody []byte, status int, lag time.Duration) {
	prepareHTTPLog(l.zl.Info().Ctx(ctx), ctx, targetComponent, method, uri, header, requestBody, responseBody, status, lag).Msg("HTTP-TRAFFIC")
}

func HTTPLogTraffic(ctx context.Context, targetComponent, method, uri string, header http.Header, requestBody, responseBody []byte, status int, lag time.Duration) {
	prepareHTTPLog(log.zl.Info().Ctx(ctx), ctx, targetComponent, method, uri, header, requestBody, responseBody, status, lag).Msg("HTTP-TRAFFIC")
}

func prepareHTTPLog(e *zerolog.Event, ctx context.Context, targetComponent, method, uri string, header http.Header, requestBody, responseBody []byte, status int, lag time.Duration) *zerolog.Event {
	e = prepareZerologAttributes(ctx, e)
	e = e.
		Str("target_component", targetComponent).
		Str("method", method).
		Str("uri", uri).
		Any("header", header)

	if len(requestBody) > 0 {
		e = e.Str("request", string(requestBody))
	} else {
		e = e.Str("request", "")
	}

	if len(responseBody) > 0 {
		e = e.Str("response", string(responseBody))
	} else {
		e = e.Str("response", "")
	}

	e = e.
		Int("status", status).
		Str("lag", lag.String())

	return e
}

// formatLogs converts key-value pairs from ...any to zerolog event chains
func formatLogs(e *zerolog.Event, ctx context.Context, args []any) *zerolog.Event {
	e = prepareZerologAttributes(ctx, e)

	for i := range args {
		key := fmt.Sprintf("x_data_%d", i+1)

		// Type switch to use appropriate zerolog method for better performance
		switch v := args[i].(type) {
		case string:
			e = e.Str(key, v)
		case int:
			e = e.Int(key, v)
		case int8:
			e = e.Int8(key, v)
		case int16:
			e = e.Int16(key, v)
		case int32:
			e = e.Int32(key, v)
		case int64:
			e = e.Int64(key, v)
		case uint:
			e = e.Uint(key, v)
		case uint8:
			e = e.Uint8(key, v)
		case uint16:
			e = e.Uint16(key, v)
		case uint32:
			e = e.Uint32(key, v)
		case uint64:
			e = e.Uint64(key, v)
		case float32:
			e = e.Float32(key, v)
		case float64:
			e = e.Float64(key, v)
		case bool:
			e = e.Bool(key, v)
		case error:
			e = e.AnErr(key, v)
		case time.Duration:
			e = e.Str(key, v.String())
		case time.Time:
			e = e.Time(key, v)
		case []byte:
			e = e.Bytes(key, v)
		default:
			e = e.Interface(key, v)
		}
	}
	return e
}

func prepareZerologAttributes(ctx context.Context, e *zerolog.Event) *zerolog.Event {
	metadata := ExtractLoggerMetadata(ctx)
	return e.Str("x_app_name", metadata.AppName).
		Str("x_app_version", metadata.AppVersion).
		Str("x_app_port", metadata.AppPort).
		Str("x_app_tag", metadata.Tag).
		Str("x_app_thread_id", metadata.ThreadID)
}
