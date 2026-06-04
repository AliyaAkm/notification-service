package middleware

import (
	"crypto/subtle"
	"notification-service/internal/http/respond"
	"strings"

	"github.com/gin-gonic/gin"
)

func InternalAPIKey(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.TrimSpace(secret) == "" {
			respond.Error(c, 500, "internal_auth_not_configured", "internal api key is not configured")
			c.Abort()
			return
		}

		token := c.GetHeader("X-Internal-API-Key")
		if token == "" {
			token = strings.TrimPrefix(c.GetHeader("Authorization"), "Internal ")
		}

		if subtle.ConstantTimeCompare([]byte(token), []byte(secret)) != 1 {
			respond.Error(c, 403, "forbidden", "invalid internal api key")
			c.Abort()
			return
		}

		c.Next()
	}
}
