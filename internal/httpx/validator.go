package httpx

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func BindJSON(c *gin.Context, dto interface{}) bool {
	if err := c.ShouldBindJSON(dto); err != nil {
		RespondError(c, http.StatusBadRequest, formatBindError(err))
		return false
	}
	return true
}

func BindQuery(c *gin.Context, dto interface{}) bool {
	if err := c.ShouldBindQuery(dto); err != nil {
		RespondError(c, http.StatusBadRequest, formatBindError(err))
		return false
	}
	return true
}

func formatBindError(err error) string {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return "Invalid request body"
	}

	messages := make([]string, 0, len(validationErrors))
	for _, fieldErr := range validationErrors {
		messages = append(messages, fieldErr.Field()+" failed on "+fieldErr.Tag())
	}
	return strings.Join(messages, "; ")
}
