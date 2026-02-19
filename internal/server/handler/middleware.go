package handler

import (
	"fmt"
	"slices"
	"strings"

	"templateweb/internal/pkg/log"
	"templateweb/internal/pkg/utils"

	"github.com/gin-gonic/gin"
)

func MiddlewareAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		token := c.GetHeader("Authorization")
		if token == "" {
			c.Set("unauthorized", true)
			c.Abort()
			return
		}

		sliceToken := strings.Split(token, "Bearer ")
		if len(sliceToken) < 2 {
			c.Set("unauthorized", true)
			c.Abort()
			err := fmt.Errorf("token slice is not greater than 2")
			log.Error(ctx, "authentication failed", err)
			return
		}

		claims, err := utils.VerifyJWT[utils.UserDefinedClaim](sliceToken[1])
		if err != nil {
			c.Set("unauthorized", true)
			c.Abort()
			err := fmt.Errorf("invalid basic auth provided")
			log.Error(ctx, "authentication failed", err)
			return
		}

		// inject the jwt claim
		ctx = utils.InjectJWTClaim(ctx, claims)

		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

func MiddlewareValidRole(validRole ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if len(validRole) < 1 {
			c.Next()
			return
		}

		ctx := c.Request.Context()
		claims := utils.ExtractJWTClaim[utils.UserDefinedClaim](ctx)

		if !slices.Contains(validRole, claims.Role) {
			c.Set("forbidden", true)
			c.Abort()
			log.Warn(ctx, "invalid role", claims)
			c.Error(fmt.Errorf("role is forbidden: %s", claims.Role))
			return
		}

		c.Next()
	}
}
