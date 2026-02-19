package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"templateweb/internal/config"
	"templateweb/internal/infrastructure/container"
	"templateweb/internal/pkg/constants"
	"templateweb/internal/pkg/utils"

	"github.com/gin-gonic/gin"
)

func TestLoggerMiddleware(t *testing.T) {
	utils.InitTestLogger()

	target := "/test"
	body := bytes.NewBuffer([]byte(""))
	e := gin.New()
	e.Use(PanicRecovery())
	e.Use(AttachLoggingMetadata(&container.Container{AppConfig: &config.App{}}))
	e.Use(GinRequestLogger(map[string]bool{}))
	e.GET(target, func(ctx *gin.Context) {
		ctx.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, target, body)
	resp := httptest.NewRecorder()
	e.ServeHTTP(resp, req)
}

func TestLoggerMiddleware_ExtraLargeBody(t *testing.T) {
	utils.InitTestLogger()

	target := "/test"
	body := bytes.NewBuffer(make([]byte, 1024*100))
	e := gin.New()
	e.Use(PanicRecovery())
	e.Use(AttachLoggingMetadata(&container.Container{AppConfig: &config.App{}}))
	e.Use(GinRequestLogger(map[string]bool{}))
	e.GET(target, func(ctx *gin.Context) {
		ctx.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, target, body)
	resp := httptest.NewRecorder()
	e.ServeHTTP(resp, req)
}

func TestPanicMiddleware(t *testing.T) {
	utils.InitTestLogger()

	target := "/test"
	body := bytes.NewBuffer([]byte{})
	e := gin.New()
	e.Use(PanicRecovery())
	e.Use(AttachLoggingMetadata(&container.Container{AppConfig: &config.App{}}))
	e.Use(GinRequestLogger(map[string]bool{}))

	e.GET(target, func(ctx *gin.Context) {
		panic("uh oh i panicked")
	})

	req := httptest.NewRequest(http.MethodGet, target, body)
	resp := httptest.NewRecorder()
	e.ServeHTTP(resp, req)

	if resp.Code != http.StatusInternalServerError {
		t.Fatal("should return http 500")
	}

	respBody := constants.DefaultResponse{}
	json.NewDecoder(resp.Result().Body).Decode(&respBody)
	if len(respBody.Errors) != 1 {
		t.Fatal("should have ERRORTRACE in response")
	}

	if !strings.HasPrefix(respBody.Errors[0], "ERRORTRACE:") {
		t.Fatal("should have ERRORTRACE in response")
	}

	t.Log("respBody", respBody)
}

func TestErrorHandlerMiddleware(t *testing.T) {
	utils.InitTestLogger()

	body := bytes.NewBuffer([]byte(""))

	baseTarget := "/test"
	statusResponseMap := map[string]string{
		"unauthorized":   constants.APIStatusUnauthorized,
		"invalid-format": constants.APIStatusInvalidRequestFormat,
		"forbidden":      constants.APIStatusForbidden,
		"generic":        constants.APIStatusGeneralError,
	}
	for verb, expectedStatus := range statusResponseMap {
		t.Run(verb, func(t *testing.T) {
			targetPath := baseTarget + "/" + verb
			e := gin.New()
			e.Use(PanicRecovery())
			e.Use(AttachLoggingMetadata(&container.Container{AppConfig: &config.App{}}))
			e.Use(GinRequestLogger(map[string]bool{}))
			e.Use(ErrorHandler())

			e.GET(targetPath, func(ctx *gin.Context) {
				if verb != "generic" {
					ctx.Set(verb, true)
					ctx.Error(errors.New("something happened!"))
				} else {
					ctx.Error(fmt.Errorf("generic error happened!"))
				}
			})

			req := httptest.NewRequest(http.MethodGet, targetPath, body)
			resp := httptest.NewRecorder()
			e.ServeHTTP(resp, req)

			respBody := constants.DefaultResponse{}
			json.NewDecoder(resp.Result().Body).Decode(&respBody)

			if respBody.Status != expectedStatus {
				t.Fatal("expected:", expectedStatus, "; got:", respBody.Status)
			}
			t.Log("respBody", respBody)
		})
	}
}
