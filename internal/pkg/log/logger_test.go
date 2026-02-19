package log

import (
	"net/http"
	"os"
	"testing"
	"time"
)

func TestLogger(t *testing.T) {
	l := InitGlobal(Options{
		LogType:  LogTypeJSON,
		Writer:   os.Stdout,
		MinLevel: LogLevelDebug,
		// UseFile: &FileOptions{
		// 	Filename:   "log/test.log",
		// 	MaxSizeMB:  15,
		// 	MaxAge:     30,
		// 	MaxBackups: 20,
		// },
	})

	ctx := InjectLoggerMetadata(t.Context(), LoggerContext{
		AppName:    "test",
		AppVersion: "1.0",
		AppPort:    "15000",
		ThreadID:   "ALSDLKASJDQW1924j",
		Tag:        "TAG",
	})

	Info(ctx, "hello", "message1", "world")
	l.Info(ctx, "hello", "message2", "from the logger instead")
	Info(ctx, "hello", "odd", "number", "of arguments should not produce bad key")
	HTTPLogTraffic(ctx, "test component", http.MethodGet, "/test/uri", http.Header{}, nil, nil, http.StatusOK, 5*time.Second)
}
