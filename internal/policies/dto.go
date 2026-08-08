package policies

import (
	"time"

	"notification-preferences-service/internal/domain"
)

type Policy struct {
	ID               string                  `json:"id"`
	NotificationType domain.NotificationType `json:"notificationType"`
	Channel          domain.Channel          `json:"channel"`
	Region           string                  `json:"region"`
	Enabled          bool                    `json:"enabled"`
	CreatedAt        time.Time               `json:"createdAt"`
	UpdatedAt        time.Time               `json:"updatedAt"`
}

type PolicyList struct {
	Items []Policy `json:"items"`
	Total int64    `json:"total"`
}

type CreatePolicyRequest struct {
	NotificationType domain.NotificationType `json:"notificationType" binding:"required,oneof=transactional_email marketing_email transactional_sms marketing_sms transactional_push marketing_push,typechannel=Channel" example:"marketing_email"`
	Channel          domain.Channel          `json:"channel" binding:"required,oneof=email sms push" example:"email"`
	Region           string                  `json:"region" binding:"required,min=1" example:"EU"`
	Enabled          bool                    `json:"enabled" example:"false"`
}

type ListPoliciesQuery struct {
	Limit  int32 `form:"limit" binding:"omitempty,min=1,max=100" example:"20"`
	Offset int32 `form:"offset" binding:"omitempty,min=0" example:"0"`
}
