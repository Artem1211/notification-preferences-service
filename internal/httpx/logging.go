package httpx

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		method, path := c.Request.Method, c.Request.URL.Path

		c.Next()

		id := CorrelationID(c.Request.Context())
		log.Printf("[%s] %s %s → %d (%s)", shortID(id), method, path, c.Writer.Status(), time.Since(start))
	}
}

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}
