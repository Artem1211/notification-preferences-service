package preferences

import (
	"context"

	"notification-preferences-service/internal/domain"
)

type repository interface {
	GetDefaults(ctx context.Context) ([]DefaultPreference, error)
	GetDefaultPreference(ctx context.Context, t domain.NotificationType, c domain.Channel) (*DefaultPreference, error)
	GetUserPreferences(ctx context.Context, userID string) ([]UserPreference, error)
	GetUserPreference(ctx context.Context, userID string, t domain.NotificationType, c domain.Channel) (*UserPreference, error)
	UpsertPreference(ctx context.Context, userID string, t domain.NotificationType, c domain.Channel, enabled bool) (UserPreference, error)
	DeletePreference(ctx context.Context, userID string, t domain.NotificationType, c domain.Channel) error
	GetQuietHours(ctx context.Context, userID string) (*QuietHours, error)
	UpsertQuietHours(ctx context.Context, userID, start, end, timezone string) (QuietHours, error)
	DeleteQuietHours(ctx context.Context, userID string) error
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetUserPreferences(ctx context.Context, userID string) (UserPreferencesResponse, error) {
	defaults, err := s.repo.GetDefaults(ctx)
	if err != nil {
		return UserPreferencesResponse{}, err
	}

	userPrefs, err := s.repo.GetUserPreferences(ctx, userID)
	if err != nil {
		return UserPreferencesResponse{}, err
	}

	quietHours, err := s.repo.GetQuietHours(ctx, userID)
	if err != nil {
		return UserPreferencesResponse{}, err
	}

	overrides := make(map[string]UserPreference, len(userPrefs))
	for _, p := range userPrefs {
		overrides[string(p.NotificationType)+":"+string(p.Channel)] = p
	}

	entries := make([]PreferenceEntry, len(defaults))
	for i, d := range defaults {
		override, hasOverride := overrides[string(d.NotificationType)+":"+string(d.Channel)]
		entry := PreferenceEntry{
			NotificationType: d.NotificationType,
			Channel:          d.Channel,
			Enabled:          d.Enabled,
			Source:           "default",
		}
		if hasOverride {
			entry.Enabled = override.Enabled
			entry.Source = "user"
		}
		entries[i] = entry
	}

	return UserPreferencesResponse{UserID: userID, Preferences: entries, QuietHours: quietHours}, nil
}

func (s *Service) UpsertPreference(
	ctx context.Context,
	userID string,
	req UpdatePreferenceRequest,
) (UserPreference, error) {
	return s.repo.UpsertPreference(ctx, userID, req.NotificationType, req.Channel, req.Enabled)
}

func (s *Service) DeletePreference(
	ctx context.Context,
	userID string,
	t domain.NotificationType,
	c domain.Channel,
) error {
	return s.repo.DeletePreference(ctx, userID, t, c)
}

func (s *Service) GetQuietHours(ctx context.Context, userID string) (*QuietHours, error) {
	return s.repo.GetQuietHours(ctx, userID)
}

func (s *Service) UpsertQuietHours(
	ctx context.Context,
	userID string,
	req UpdateQuietHoursRequest,
) (QuietHours, error) {
	return s.repo.UpsertQuietHours(ctx, userID, req.Start, req.End, req.Timezone)
}

func (s *Service) DeleteQuietHours(ctx context.Context, userID string) error {
	return s.repo.DeleteQuietHours(ctx, userID)
}

func (s *Service) GetDefaultPreference(
	ctx context.Context,
	t domain.NotificationType,
	c domain.Channel,
) (*DefaultPreference, error) {
	return s.repo.GetDefaultPreference(ctx, t, c)
}

func (s *Service) GetUserPreference(
	ctx context.Context,
	userID string,
	t domain.NotificationType,
	c domain.Channel,
) (*UserPreference, error) {
	return s.repo.GetUserPreference(ctx, userID, t, c)
}
