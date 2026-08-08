package policies

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"notification-preferences-service/internal/httpx"
)

const defaultListLimit = 20

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Upsert godoc
// @Summary Create or update global policy (upsert)
// @Tags policies
// @Security x-api-key
// @Param body body CreatePolicyRequest true "Policy"
// @Success 201 {object} Policy
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /policies [post]
func (h *Handler) Upsert(c *gin.Context) {
	var req CreatePolicyRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	req.Region = strings.ToUpper(req.Region)

	result, err := h.service.Upsert(c.Request.Context(), req)
	if err != nil {
		httpx.RespondError(c, http.StatusInternalServerError, "Internal server error")
		return
	}
	c.JSON(http.StatusCreated, result)
}

// FindAll godoc
// @Summary List global policies
// @Tags policies
// @Security x-api-key
// @Param limit query int false "Limit" minimum(1) maximum(100)
// @Param offset query int false "Offset" minimum(0)
// @Success 200 {object} PolicyList
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /policies [get]
func (h *Handler) FindAll(c *gin.Context) {
	var query ListPoliciesQuery
	if !httpx.BindQuery(c, &query) {
		return
	}
	if query.Limit == 0 {
		query.Limit = defaultListLimit
	}

	result, err := h.service.FindAll(c.Request.Context(), query.Limit, query.Offset)
	if err != nil {
		httpx.RespondError(c, http.StatusInternalServerError, "Internal server error")
		return
	}
	c.JSON(http.StatusOK, result)
}
