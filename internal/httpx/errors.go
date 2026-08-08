package httpx

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	StatusCode    int    `json:"statusCode"`
	Message       string `json:"message"`
	CorrelationID string `json:"correlationId"`
}

func RespondError(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, ErrorResponse{
		StatusCode:    status,
		Message:       message,
		CorrelationID: CorrelationID(c.Request.Context()),
	})
}

func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				id := CorrelationID(c.Request.Context())
				log.Printf("[%s] panic: %v", shortID(id), r)
				RespondError(c, http.StatusInternalServerError, "Internal server error")
			}
		}()
		c.Next()
	}
}
