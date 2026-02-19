package http

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"slices"
	"time"

	"templateweb/internal/infrastructure/container"
	"templateweb/internal/pkg/constants"
	"templateweb/internal/pkg/log"
	"templateweb/internal/pkg/utils"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupBasicMiddleware sets up basic middleware like logger & panic recoverer
func SetupBasicMiddleware(server *gin.Engine, container *container.Container) {
	server.Use(PanicRecovery())
	server.Use(AttachLoggingMetadata(container))
	server.Use(GinRequestLogger(
		map[string]bool{
			"/":     true,
			"/ping": true,
		},
	))
	server.Use(ErrorHandler())
	server.NoRoute(NoRouteMiddleware())
	server.NoMethod(NoRouteMiddleware())
	server.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodOptions, http.MethodPatch},
		AllowHeaders: []string{
			"Origin",
			"Authorization",
			"Access-Control-Allow-Origin",
			"Content-Type",
			"Accept",
			"Content-Length",
			"Accept-Encoding",
			"X-CSRF-Token",
		},
		ExposeHeaders:    []string{"Content-Length", "Access-Control-Allow-Origin", "Content-Disposition"},
		AllowCredentials: true,
	}))
}

func AttachLoggingMetadata(container *container.Container) gin.HandlerFunc {
	return func(c *gin.Context) {
		threadID := utils.GenerateThreadID()
		injectedContext := log.InjectLoggerMetadata(c.Request.Context(), log.LoggerContext{
			AppName:    container.AppConfig.Name,
			AppVersion: container.AppConfig.Version,
			AppPort:    container.AppConfig.Port,
			ThreadID:   threadID,
			Tag:        container.AppTag,
		})
		c.Request = c.Request.WithContext(injectedContext)

		c.Next()
	}
}

// ErrorHandler is a middleware dedicated to centralize
// error handling BEFORE reaching the actual handler.
// For HTTP example, a call may:
//   - have invalid request format -> sets the c.Set("invalid-format")
//   - failed the authorization middleware -> sets the c.Set("unauthorized")
//
// This middleware will not handle beyond that (business logic error, etc)
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		journeyContext := c.Request.Context()

		// call the handler first
		c.Next()

		// prevent this middleware from being called twice
		if _, handled := c.Get("error-handled"); handled {
			return
		}
		defer c.Set("error-handled", true)

		errorResponse := constants.DefaultResponse{
			Status:  constants.APIStatusGeneralError,
			Message: constants.APIMessageFailed,
			Data:    nil,
			Errors:  c.Errors.Errors(),
		}

		// for generic level response. this may be called outside of
		// business handlers.
		_, invalidRequest := c.Get("invalid-format")
		_, unauthorizedRequest := c.Get("unauthorized")
		_, forbiddenRequest := c.Get("forbidden")
		_, routeNotFoundRequest := c.Get("route-not-found")

		if invalidRequest {
			errorResponse.Status = constants.APIStatusInvalidRequestFormat
			errorResponse.Message = constants.APIMessageInvalidRequestFormat
		} else if unauthorizedRequest {
			errorResponse.Status = constants.APIStatusUnauthorized
			errorResponse.Message = constants.APIMessageUnauthorized
		} else if forbiddenRequest {
			errorResponse.Status = constants.APIStatusForbidden
			errorResponse.Message = constants.APIMessageForbidden
		} else if routeNotFoundRequest {
			errorResponse.Status = constants.APIStatusDataNotFound
			errorResponse.Message = "Unknown endpoint"
		}

		autoSetResponse := invalidRequest || forbiddenRequest || unauthorizedRequest || routeNotFoundRequest
		if autoSetResponse {
			c.JSON(http.StatusOK, errorResponse)
			return
		}

		// response is not set. somebody forgot to set the response? we gotta save them !
		if !c.Writer.Written() {
			log.Error(journeyContext, "ErrorHandler: Forgotten response in this API", c.Request.URL.String())
			c.JSON(http.StatusOK, errorResponse)
			return
		}

		// all-iz-wel, response already set somewhere else
	}
}

// PanicRecovery recovers the panic, logs the stack trace & panic error into the logger
//
// if the response body is not set yet, then it will set it to general error
func PanicRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				journeyContext := c.Request.Context()
				c.Set("error-handled", true)
				stackTrace := make([]byte, 4096)
				n := runtime.Stack(stackTrace, true)

				log.Error(journeyContext, "PanicRecovery application panicked", err, string(stackTrace[:n]))

				metadata := log.ExtractLoggerMetadata(journeyContext)
				resp := constants.DefaultResponse{
					Status:  constants.APIStatusGeneralError,
					Message: constants.APIMessageFailed,
					Data:    nil,
					Errors:  []string{fmt.Sprint("ERRORTRACE: ", metadata.ThreadID)},
				}
				c.JSON(http.StatusInternalServerError, resp)
			}
		}()

		c.Next()
	}
}

func GinRequestLogger(skipPath map[string]bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if skipPath[c.Request.URL.Path] {
			c.Next()
			return
		}

		reqMethod := c.Request.Method
		reqPath := c.Request.URL.Path
		reqHeader := utils.MaskHTTPHeaders(c.Request.Header)
		reqBody := copyBodyWithMasking(c)
		reqContext := c.Request.Context()

		// hijack the response body
		responseWriter := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:           bytes.NewBuffer([]byte{}),
		}
		c.Writer = responseWriter

		// call the handle
		start := time.Now()
		c.Next()
		finish := time.Since(start)

		if skipResponseLog(c) {
			log.HTTPLogTraffic(reqContext, "self", reqMethod, reqPath, reqHeader, reqBody.Bytes(), nil, c.Writer.Status(), finish)
			return
		}

		respBody := utils.MaskHTTPBodyBytes(responseWriter.Header().Get("Content-Type"), responseWriter.body.Bytes())
		log.HTTPLogTraffic(reqContext, "self", reqMethod, reqPath, reqHeader, reqBody.Bytes(), respBody, c.Writer.Status(), finish)
	}
}

func skipResponseLog(c *gin.Context) bool {
	requestPath := c.Request.URL.String()
	skipPaths := []string{
		"/export",
		"/download",
	}

	return slices.Contains(skipPaths, requestPath)
}

func copyBody(c *gin.Context) *bytes.Buffer {
	journeyContext := c.Request.Context()

	bodyCopy, bodyOriginal, err := utils.CopyBodyToLog(c.Request.Body)
	c.Request.Body = bodyOriginal
	if err != nil {
		log.Error(journeyContext, "MIDDLEWARE failed to read request body", err.Error())
	}

	return bodyCopy
}

// copyBodyWithMasking reads the request body, masks sensitive fields, and returns it for logging
// This is an alternative to copyBody() that masks sensitive fields before logging
func copyBodyWithMasking(c *gin.Context) *bytes.Buffer {
	journeyContext := c.Request.Context()

	bodyCopy, bodyOriginal, err := utils.CopyBodyToLogWithMasking(c.Request.Body, c.GetHeader("Content-Type"))
	c.Request.Body = bodyOriginal
	if err != nil {
		log.Error(journeyContext, "MIDDLEWARE failed to read request body", err.Error())
	}

	return bodyCopy
}

func NoRouteMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Set("route-not-found", true)
		ctx.Abort()
	}
}

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseBodyWriter) Write(b []byte) (int, error) {
	return io.MultiWriter(w.ResponseWriter, w.body).Write(b)
}

// Header implements http.ResponseWriter.
func (w *responseBodyWriter) Header() http.Header {
	return w.ResponseWriter.Header()
}

// WriteHeader implements http.ResponseWriter.
func (w *responseBodyWriter) WriteHeader(statusCode int) {
	w.ResponseWriter.WriteHeader(statusCode)
}
