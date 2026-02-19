package handler

import (
	"fmt"
	"net/http"

	"templateweb/internal/pkg/log"

	"github.com/gin-gonic/gin"
)

func ExampleUnauthorized(c *gin.Context) {
	c.Set("unauthorized", true)
	c.Abort()
}

func ExampleForbidden(c *gin.Context) {
	c.Set("forbidden", true)
	c.Abort()
}

func ExampleInvalidFormat(c *gin.Context) {
	c.Set("invalid-format", true)
	c.Abort()
}

func ExampleMiddlewareUnauthorized() gin.HandlerFunc {
	return func(c *gin.Context) {
		if true {
			c.Set("unauthorized", true)
			c.Error(fmt.Errorf("this is additional error #1"))
			c.Error(fmt.Errorf("another one is additional error #2"))
			c.Abort()
			return
		}

		c.Next()
	}
}

func ExamplePanicHandler(c *gin.Context) {
	panic("un un something panicked!")
}

func ExampleSensitiveField(c *gin.Context) {
	req := map[string]any{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		log.Info(c.Request.Context(), "failed to bind request body", err.Error())
	} else {
		log.Info(c.Request.Context(), "can still access the values here")
		if val, ok := req["password"]; ok {
			log.Info(c.Request.Context(), "password", val)
		}
		if val, ok := req["cvc"]; ok {
			log.Info(c.Request.Context(), "cvc", val)
		}
		if val, ok := req["cvv"]; ok {
			log.Info(c.Request.Context(), "cvv", val)
		}
	}

	c.JSON(http.StatusOK, map[string]any{
		"pin":         "123456",
		"password":    "01928412751265alskdjalskdj",
		"pwd":         "askdjalsdk180291725",
		"credit_card": "12095812576128957125",
		"creditCard":  "1029581278516725912857125",
		"message":     "check the log",
	})
}
