package preferences

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"notification-preferences-service/internal/domain"
)

type fakeRepository struct {
	defaults      []DefaultPreference
	userPrefs     []UserPreference
	quietHours    *QuietHours
	upsertedPref  UserPreference
	deletedPref   error
	upsertedHours QuietHours
	deletedHours  error
}

func (f *fakeRepository) GetDefaults(ctx context.Context) ([]DefaultPreference, error) {
	return f.defaults, nil
}

func (f *fakeRepository) GetDefaultPreference(
	ctx context.Context, t domain.NotificationType, c domain.Channel,
) (*DefaultPreference, error) {
	for _, d := range f.defaults {
		if d.NotificationType == t && d.Channel == c {
			return &d, nil
		}
	}
	return nil, nil
}

func (f *fakeRepository) GetUserPreferences(ctx context.Context, userID string) ([]UserPreference, error) {
	return f.userPrefs, nil
}

func (f *fakeRepository) GetUserPreference(
	ctx context.Context, userID string, t domain.NotificationType, c domain.Channel,
) (*UserPreference, error) {
	for _, p := range f.userPrefs {
		if p.NotificationType == t && p.Channel == c {
			return &p, nil
		}
	}
	return nil, nil
}

func (f *fakeRepository) UpsertPreference(
	ctx context.Context, userID string, t domain.NotificationType, c domain.Channel, enabled bool,
) (UserPreference, error) {
	return f.upsertedPref, nil
}

func (f *fakeRepository) DeletePreference(
	ctx context.Context, userID string, t domain.NotificationType, c domain.Channel,
) error {
	return f.deletedPref
}

func (f *fakeRepository) GetQuietHours(ctx context.Context, userID string) (*QuietHours, error) {
	return f.quietHours, nil
}

func (f *fakeRepository) UpsertQuietHours(
	ctx context.Context, userID, start, end, timezone string,
) (QuietHours, error) {
	return f.upsertedHours, nil
}

func (f *fakeRepository) DeleteQuietHours(ctx context.Context, userID string) error {
	return f.deletedHours
}

func TestService_GetUserPreferences_MergesDefaultsWithOverrides(t *testing.T) {
	repo := &fakeRepository{
		defaults: []DefaultPreference{
			{NotificationType: domain.NotificationTypeTransactionalEmail, Channel: domain.ChannelEmail, Enabled: true},
			{NotificationType: domain.NotificationTypeMarketingEmail, Channel: domain.ChannelEmail, Enabled: false},
		},
		userPrefs: []UserPreference{
			{NotificationType: domain.NotificationTypeMarketingEmail, Channel: domain.ChannelEmail, Enabled: true},
		},
	}
	service := NewService(repo)

	result, err := service.GetUserPreferences(context.Background(), "user-1")

	require.NoError(t, err)
	assert.Equal(t, "user-1", result.UserID)
	require.Len(t, result.Preferences, 2)

	assert.Equal(t, PreferenceEntry{
		NotificationType: domain.NotificationTypeTransactionalEmail,
		Channel:          domain.ChannelEmail,
		Enabled:          true,
		Source:           "default",
	}, result.Preferences[0])

	assert.Equal(t, PreferenceEntry{
		NotificationType: domain.NotificationTypeMarketingEmail,
		Channel:          domain.ChannelEmail,
		Enabled:          true,
		Source:           "user",
	}, result.Preferences[1])
}

func TestService_DeletePreference_PropagatesNotFound(t *testing.T) {
	repo := &fakeRepository{deletedPref: ErrPreferenceNotFound}
	service := NewService(repo)

	err := service.DeletePreference(context.Background(), "user-1", domain.NotificationTypeMarketingEmail, domain.ChannelEmail)

	assert.ErrorIs(t, err, ErrPreferenceNotFound)
}
