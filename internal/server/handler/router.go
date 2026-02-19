package handler

import (
	"templateweb/internal/infrastructure/container"

	"github.com/gin-gonic/gin"
)

func SetupRouter(e *gin.Engine, cnt *container.Container) {
	handler := SetupHandler(cnt).Validate()

	v1 := e.Group("/v1")
	v1.GET("/ping", handler.healthCheckHandler.HealthCheck)

	example := v1.Group("/example")
	{
		example.GET("/unauthorized", ExampleUnauthorized)
		example.GET("/forbidden", ExampleForbidden)
		example.GET("/invalid-format", ExampleInvalidFormat)
		example.GET("/panic", ExamplePanicHandler)
		example.POST("/sensitive-fields", ExampleSensitiveField)
	}

	protected := example.Group("/protected")
	protected.Use(ExampleMiddlewareUnauthorized())
	{
		protected.GET("/ping", handler.healthCheckHandler.HealthCheck)
	}
}
