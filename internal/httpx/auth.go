package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const APIKeyHeader = "x-api-key"

func APIKeyMiddleware(requiredKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if requiredKey == "" {
			c.Next()
			return
		}

		if c.GetHeader(APIKeyHeader) != requiredKey {
			RespondError(c, http.StatusUnauthorized, "Invalid API key")
			return
		}

		c.Next()
	}
}
