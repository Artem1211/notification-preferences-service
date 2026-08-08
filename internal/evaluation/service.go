package evaluation

import (
	"context"

	"notification-preferences-service/internal/domain"
	"notification-preferences-service/internal/policies"
	"notification-preferences-service/internal/preferences"
)

type policiesService interface {
	FindForEvaluation(ctx context.Context, t domain.NotificationType, c domain.Channel, region string) (*policies.Policy, error)
}

type preferencesService interface {
	GetQuietHours(ctx context.Context, userID string) (*preferences.QuietHours, error)
	GetUserPreference(ctx context.Context, userID string, t domain.NotificationType, c domain.Channel) (*preferences.UserPreference, error)
	GetDefaultPreference(ctx context.Context, t domain.NotificationType, c domain.Channel) (*preferences.DefaultPreference, error)
}

type Service struct {
	policies    policiesService
	preferences preferencesService
}

func NewService(policiesSvc policiesService, preferencesSvc preferencesService) *Service {
	return &Service{policies: policiesSvc, preferences: preferencesSvc}
}

func (s *Service) Evaluate(ctx context.Context, req EvaluateRequest) (EvaluateResult, error) {
	policy, err := s.policies.FindForEvaluation(ctx, req.NotificationType, req.Channel, req.Region)
	if err != nil {
		return EvaluateResult{}, err
	}
	if policy != nil && !policy.Enabled {
		return buildResult(domain.DecisionDeny, domain.ReasonBlockedByGlobalPolicy), nil
	}

	if domain.IsMarketingType(req.NotificationType) {
		quietHours, err := s.preferences.GetQuietHours(ctx, req.UserID)
		if err != nil {
			return EvaluateResult{}, err
		}
		if quietHours != nil {
			inQuietHours, err := isInQuietHours(*quietHours, req.Datetime)
			if err != nil {
				return EvaluateResult{}, err
			}
			if inQuietHours {
				return buildResult(domain.DecisionDeny, domain.ReasonQuietHours), nil
			}
		}
	}

	userPref, err := s.preferences.GetUserPreference(ctx, req.UserID, req.NotificationType, req.Channel)
	if err != nil {
		return EvaluateResult{}, err
	}
	if userPref != nil {
		if !userPref.Enabled {
			return buildResult(domain.DecisionDeny, domain.ReasonUserPreferenceDisabled), nil
		}
		return buildResult(domain.DecisionAllow, domain.ReasonUserPreferenceEnabled), nil
	}

	defaultPref, err := s.preferences.GetDefaultPreference(ctx, req.NotificationType, req.Channel)
	if err != nil {
		return EvaluateResult{}, err
	}
	if defaultPref != nil && !defaultPref.Enabled {
		return buildResult(domain.DecisionDeny, domain.ReasonDefaultPreferenceDisabled), nil
	}

	return buildResult(domain.DecisionAllow, domain.ReasonDefaultAllowed), nil
}

func buildResult(decision domain.Decision, reason domain.EvaluationReason) EvaluateResult {
	return EvaluateResult{Decision: decision, Reason: reason}
}
