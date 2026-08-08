package httpx

import (
	"log/slog"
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

func RespondInternalError(c *gin.Context) {
	RespondError(c, http.StatusInternalServerError, "Internal server error")
}

func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("panic recovered",
					"correlationId", CorrelationID(c.Request.Context()),
					"error", r,
				)
				RespondInternalError(c)
			}
		}()
		c.Next()
	}
}
