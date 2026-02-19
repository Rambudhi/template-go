package utils

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"

	"templateweb/internal/pkg/log"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ShouldSkipIntegrationTest checks whether you run this test for
// integration test or not. Use this in your tests that requires real external
// dependencies.
//
//	if ShouldSkipIntegrationTest(t) {
//		return
//	}
//
// NOTE:
// Integration tests are usually run in your own machine, as running the
// test on a CI/CD pipeline would not make any sense.
//
// To run a test that includes integration tests:
//
//   - real connection to database
//
//   - real connection to external API
//
// run the test using env variable:
//
//	TEST_ENV=local go test -v -count 1 ./...
func ShouldSkipIntegrationTest(t testing.TB) bool {
	skip := true
	if os.Getenv("TEST_ENV") == "local" {
		skip = false
		t.Log("[PRE-TEST] TEST_ENV=local. Running the test... ", t.Name())
	} else {
		skip = true
		t.Skip("[PRE-TEST] TEST_ENV != local. Skipping test...", t.Name())
	}

	return skip
}

// InitTestLogger initializes the test logger
func InitTestLogger() {
	sync.OnceFunc(func() {
		log.InitGlobal(log.Options{
			LogType:  log.LogTypeText,
			Writer:   os.Stdout,
			MinLevel: log.LogLevelDebug,
			UseFile:  nil,
		})

		gin.DebugPrintFunc = func(format string, values ...any) {
			log.Debug(context.Background(), fmt.Sprintf(format, values...))
		}

		gin.SetMode(gin.DebugMode)
	})()
}

func CreateTestContext(t *testing.T) context.Context {
	ctx := context.Background()
	return log.InjectLoggerMetadata(ctx, log.LoggerContext{
		AppName:    "TEST",
		AppVersion: "TEST",
		AppPort:    "",
		ThreadID:   uuid.NewString(),
		Tag:        "TEST-" + t.Name(),
	})
}
