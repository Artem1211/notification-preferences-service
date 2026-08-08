package preferences

import (
	"time"

	"notification-preferences-service/internal/domain"
)

type DefaultPreference struct {
	NotificationType domain.NotificationType `json:"notificationType"`
	Channel          domain.Channel          `json:"channel"`
	Enabled          bool                    `json:"enabled"`
}

type UserPreference struct {
	ID               string                  `json:"id"`
	UserID           string                  `json:"userId"`
	NotificationType domain.NotificationType `json:"notificationType"`
	Channel          domain.Channel          `json:"channel"`
	Enabled          bool                    `json:"enabled"`
	CreatedAt        time.Time               `json:"createdAt"`
	UpdatedAt        time.Time               `json:"updatedAt"`
}

type QuietHours struct {
	UserID   string `json:"userId"`
	Start    string `json:"start" example:"22:00"`
	End      string `json:"end" example:"08:00"`
	Timezone string `json:"timezone" example:"Europe/Kyiv"`
}

type PreferenceEntry struct {
	NotificationType domain.NotificationType `json:"notificationType"`
	Channel          domain.Channel          `json:"channel"`
	Enabled          bool                    `json:"enabled"`
	Source           string                  `json:"source" enums:"default,user"`
}

type UserPreferencesResponse struct {
	UserID      string            `json:"userId"`
	Preferences []PreferenceEntry `json:"preferences"`
	QuietHours  *QuietHours       `json:"quietHours"`
}

type UpdatePreferenceRequest struct {
	NotificationType domain.NotificationType `json:"notificationType" binding:"required,oneof=transactional_email marketing_email transactional_sms marketing_sms transactional_push marketing_push,typechannel=Channel" example:"transactional_email"`
	Channel          domain.Channel          `json:"channel" binding:"required,oneof=email sms push" example:"email"`
	Enabled          bool                    `json:"enabled" example:"false"`
}

type UpdateQuietHoursRequest struct {
	Start    string `json:"start" binding:"required,hhmm" example:"22:00"`
	End      string `json:"end" binding:"required,hhmm" example:"08:00"`
	Timezone string `json:"timezone" binding:"required,tzvalid" example:"Europe/Kyiv"`
}
