package evaluation

import "notification-preferences-service/internal/domain"

type EvaluateRequest struct {
	UserID           string                  `json:"userId" binding:"required,min=1" example:"user-1"`
	NotificationType domain.NotificationType `json:"notificationType" binding:"required,oneof=transactional_email marketing_email transactional_sms marketing_sms transactional_push marketing_push,typechannel=Channel"`
	Channel          domain.Channel          `json:"channel" binding:"required,oneof=email sms push"`
	Region           string                  `json:"region" binding:"required,min=1" example:"EU"`
	Datetime         string                  `json:"datetime" binding:"required,iso8601" example:"2026-05-21T21:30:00Z"`
}

type EvaluateResult struct {
	Decision domain.Decision         `json:"decision" enums:"allow,deny"`
	Reason   domain.EvaluationReason `json:"reason"`
}
