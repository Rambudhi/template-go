package log

import (
	"context"
	"errors"
)

type contextKey string

const (
	ctxRequestIP   contextKey = "ctx-request-ip"
	ctxErrorKey    contextKey = "ctx-error-message"
	ctxThreadID    contextKey = "ctx-thread-id"
	ctxAppMetadata contextKey = "ctx-app-metadata"
)

type LoggerContext struct {
	AppName    string
	AppVersion string
	AppPort    string
	ThreadID   string
	Tag        string
}

func InjectLoggerMetadata(ctx context.Context, loggerMeta LoggerContext) context.Context {
	return setContext(ctx, ctxAppMetadata, loggerMeta)
}

func ExtractLoggerMetadata(ctx context.Context) LoggerContext {
	var empty LoggerContext
	appMeta, ok := ctx.Value(ctxAppMetadata).(LoggerContext)
	if !ok {
		return empty
	}

	return appMeta
}

// SetError joins any available error currently in the context with the new error
func SetError(ctx context.Context, err error) context.Context {
	currentErr := GetError(ctx)
	return setContext(ctx, ctxErrorKey, errors.Join(err, currentErr))
}

// GetError gets an error message from this context
func GetError(ctx context.Context) error {
	err, ok := ctx.Value(ctxErrorKey).(error)
	if !ok {
		return nil
	}

	return err
}

// SetIPAddress sets IP address for this context
func SetIPAddress(ctx context.Context, ipAddress string) context.Context {
	return setContext(ctx, ctxRequestIP, ipAddress)
}

// GetIPAddress gets an IP address from this context
func GetIPAddress(ctx context.Context) string {
	ip, _ := ctx.Value(ctxRequestIP).(string)
	return ip
}

func SetThreadID(ctx context.Context, threadID string) context.Context {
	return setContext(ctx, ctxThreadID, threadID)
}

func GetThreadID(ctx context.Context) string {
	id, _ := ctx.Value(ctxThreadID).(string)
	return id
}

func setContext(ctx context.Context, key contextKey, val any) context.Context {
	ctx = context.WithValue(ctx, key, val)
	return ctx
}
