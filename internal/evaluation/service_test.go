package evaluation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"notification-preferences-service/internal/domain"
	"notification-preferences-service/internal/policies"
	"notification-preferences-service/internal/preferences"
)

type fakePoliciesService struct {
	policy *policies.Policy
}

func (f *fakePoliciesService) FindForEvaluation(
	ctx context.Context, t domain.NotificationType, c domain.Channel, region string,
) (*policies.Policy, error) {
	return f.policy, nil
}

type fakePreferencesService struct {
	quietHours  *preferences.QuietHours
	userPref    *preferences.UserPreference
	defaultPref *preferences.DefaultPreference
}

func (f *fakePreferencesService) GetQuietHours(ctx context.Context, userID string) (*preferences.QuietHours, error) {
	return f.quietHours, nil
}

func (f *fakePreferencesService) GetUserPreference(
	ctx context.Context, userID string, t domain.NotificationType, c domain.Channel,
) (*preferences.UserPreference, error) {
	return f.userPref, nil
}

func (f *fakePreferencesService) GetDefaultPreference(
	ctx context.Context, t domain.NotificationType, c domain.Channel,
) (*preferences.DefaultPreference, error) {
	return f.defaultPref, nil
}

func baseRequest() EvaluateRequest {
	return EvaluateRequest{
		UserID:           "user-1",
		NotificationType: domain.NotificationTypeMarketingEmail,
		Channel:          domain.ChannelEmail,
		Region:           "EU",
		Datetime:         "2026-05-21T12:00:00Z",
	}
}

func TestEvaluate_DeniesWhenGlobalPolicyDisabled(t *testing.T) {
	service := NewService(
		&fakePoliciesService{policy: &policies.Policy{Enabled: false}},
		&fakePreferencesService{},
	)

	result, err := service.Evaluate(context.Background(), baseRequest())

	require.NoError(t, err)
	assert.Equal(t, domain.DecisionDeny, result.Decision)
	assert.Equal(t, domain.ReasonBlockedByGlobalPolicy, result.Reason)
}

func TestEvaluate_DeniesDuringQuietHoursForMarketingType(t *testing.T) {
	service := NewService(
		&fakePoliciesService{},
		&fakePreferencesService{quietHours: &preferences.QuietHours{Start: "00:00", End: "23:59", Timezone: "UTC"}},
	)

	result, err := service.Evaluate(context.Background(), baseRequest())

	require.NoError(t, err)
	assert.Equal(t, domain.DecisionDeny, result.Decision)
	assert.Equal(t, domain.ReasonQuietHours, result.Reason)
}

func TestEvaluate_IgnoresQuietHoursForTransactionalType(t *testing.T) {
	req := baseRequest()
	req.NotificationType = domain.NotificationTypeTransactionalEmail

	service := NewService(
		&fakePoliciesService{},
		&fakePreferencesService{
			quietHours: &preferences.QuietHours{Start: "00:00", End: "23:59", Timezone: "UTC"},
			userPref:   &preferences.UserPreference{Enabled: true},
		},
	)

	result, err := service.Evaluate(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, domain.DecisionAllow, result.Decision)
}

func TestEvaluate_UserPreferenceOverridesDefault(t *testing.T) {
	service := NewService(
		&fakePoliciesService{},
		&fakePreferencesService{userPref: &preferences.UserPreference{Enabled: false}},
	)

	result, err := service.Evaluate(context.Background(), baseRequest())

	require.NoError(t, err)
	assert.Equal(t, domain.DecisionDeny, result.Decision)
	assert.Equal(t, domain.ReasonUserPreferenceDisabled, result.Reason)
}

func TestEvaluate_FallsBackToDisabledDefault(t *testing.T) {
	service := NewService(
		&fakePoliciesService{},
		&fakePreferencesService{defaultPref: &preferences.DefaultPreference{Enabled: false}},
	)

	result, err := service.Evaluate(context.Background(), baseRequest())

	require.NoError(t, err)
	assert.Equal(t, domain.DecisionDeny, result.Decision)
	assert.Equal(t, domain.ReasonDefaultPreferenceDisabled, result.Reason)
}

func TestEvaluate_AllowsByDefaultWhenNothingConfigured(t *testing.T) {
	service := NewService(&fakePoliciesService{}, &fakePreferencesService{})

	result, err := service.Evaluate(context.Background(), baseRequest())

	require.NoError(t, err)
	assert.Equal(t, domain.DecisionAllow, result.Decision)
	assert.Equal(t, domain.ReasonDefaultAllowed, result.Reason)
}
