package preferences

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"notification-preferences-service/internal/domain"
	"notification-preferences-service/internal/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetPreferences godoc
// @Summary Get user preferences (defaults merged with user overrides)
// @Tags preferences
// @Security x-api-key
// @Param id path string true "User ID"
// @Success 200 {object} UserPreferencesResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /users/{id}/preferences [get]
func (h *Handler) GetPreferences(c *gin.Context) {
	userID := c.Param("id")

	result, err := h.service.GetUserPreferences(c.Request.Context(), userID)
	if err != nil {
		httpx.RespondError(c, http.StatusInternalServerError, "Internal server error")
		return
	}
	c.JSON(http.StatusOK, result)
}

// UpsertPreference godoc
// @Summary Update user preference (upsert, idempotent)
// @Tags preferences
// @Security x-api-key
// @Param id path string true "User ID"
// @Param body body UpdatePreferenceRequest true "Preference"
// @Success 201 {object} UserPreference
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /users/{id}/preferences [post]
func (h *Handler) UpsertPreference(c *gin.Context) {
	userID := c.Param("id")

	var req UpdatePreferenceRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.UpsertPreference(c.Request.Context(), userID, req)
	if err != nil {
		httpx.RespondError(c, http.StatusInternalServerError, "Internal server error")
		return
	}
	c.JSON(http.StatusCreated, result)
}

// DeletePreference godoc
// @Summary Reset user preference to default (delete override)
// @Tags preferences
// @Security x-api-key
// @Param id path string true "User ID"
// @Param type path string true "Notification type"
// @Param channel path string true "Channel"
// @Success 204
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /users/{id}/preferences/{type}/{channel} [delete]
func (h *Handler) DeletePreference(c *gin.Context) {
	userID := c.Param("id")
	notificationType := domain.NotificationType(c.Param("type"))
	channel := domain.Channel(c.Param("channel"))

	if !notificationType.Valid() || !channel.Valid() {
		httpx.RespondError(c, http.StatusBadRequest, "Invalid notification type or channel")
		return
	}

	err := h.service.DeletePreference(c.Request.Context(), userID, notificationType, channel)
	if err != nil {
		if errors.Is(err, ErrPreferenceNotFound) {
			httpx.RespondError(c, http.StatusNotFound, err.Error())
			return
		}
		httpx.RespondError(c, http.StatusInternalServerError, "Internal server error")
		return
	}
	c.Status(http.StatusNoContent)
}

// UpsertQuietHours godoc
// @Summary Set quiet hours for user (upsert)
// @Tags preferences
// @Security x-api-key
// @Param id path string true "User ID"
// @Param body body UpdateQuietHoursRequest true "Quiet hours"
// @Success 200 {object} QuietHours
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /users/{id}/quiet-hours [put]
func (h *Handler) UpsertQuietHours(c *gin.Context) {
	userID := c.Param("id")

	var req UpdateQuietHoursRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.UpsertQuietHours(c.Request.Context(), userID, req)
	if err != nil {
		httpx.RespondError(c, http.StatusInternalServerError, "Internal server error")
		return
	}
	c.JSON(http.StatusOK, result)
}

// DeleteQuietHours godoc
// @Summary Delete quiet hours for user
// @Tags preferences
// @Security x-api-key
// @Param id path string true "User ID"
// @Success 204
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /users/{id}/quiet-hours [delete]
func (h *Handler) DeleteQuietHours(c *gin.Context) {
	userID := c.Param("id")

	err := h.service.DeleteQuietHours(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrQuietHoursNotFound) {
			httpx.RespondError(c, http.StatusNotFound, err.Error())
			return
		}
		httpx.RespondError(c, http.StatusInternalServerError, "Internal server error")
		return
	}
	c.Status(http.StatusNoContent)
}
