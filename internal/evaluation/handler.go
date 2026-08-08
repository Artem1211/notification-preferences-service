package evaluation

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"notification-preferences-service/internal/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Evaluate godoc
// @Summary Check if notification can be sent to user
// @Tags evaluation
// @Security x-api-key
// @Param body body EvaluateRequest true "Evaluation request"
// @Success 200 {object} EvaluateResult
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /evaluate [post]
func (h *Handler) Evaluate(c *gin.Context) {
	var req EvaluateRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	req.Region = strings.ToUpper(req.Region)

	result, err := h.service.Evaluate(c.Request.Context(), req)
	if err != nil {
		httpx.RespondError(c, http.StatusInternalServerError, "Internal server error")
		return
	}
	c.JSON(http.StatusOK, result)
}
