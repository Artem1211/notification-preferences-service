package evaluation

import (
	"notification-preferences-service/internal/policies"
	"notification-preferences-service/internal/preferences"
)

func Wire(policiesSvc *policies.Service, preferencesSvc *preferences.Service) *Handler {
	service := NewService(policiesSvc, preferencesSvc)
	return NewHandler(service)
}
