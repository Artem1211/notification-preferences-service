package policies

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"notification-preferences-service/internal/domain"
)

type fakeRepository struct {
	upserted      Policy
	list          PolicyList
	forEvaluation *Policy
	lastLimit     int32
	lastOffset    int32
}

func (f *fakeRepository) Upsert(ctx context.Context, req CreatePolicyRequest) (Policy, error) {
	return f.upserted, nil
}

func (f *fakeRepository) FindAll(ctx context.Context, limit, offset int32) (PolicyList, error) {
	f.lastLimit, f.lastOffset = limit, offset
	return f.list, nil
}

func (f *fakeRepository) FindForEvaluation(
	ctx context.Context, t domain.NotificationType, c domain.Channel, region string,
) (*Policy, error) {
	return f.forEvaluation, nil
}

func TestService_FindAll_DelegatesLimitOffset(t *testing.T) {
	repo := &fakeRepository{list: PolicyList{Total: 5}}
	service := NewService(repo)

	result, err := service.FindAll(context.Background(), 10, 20)

	require.NoError(t, err)
	assert.Equal(t, int64(5), result.Total)
	assert.Equal(t, int32(10), repo.lastLimit)
	assert.Equal(t, int32(20), repo.lastOffset)
}

func TestService_FindForEvaluation_ReturnsNilWhenNoPolicy(t *testing.T) {
	repo := &fakeRepository{forEvaluation: nil}
	service := NewService(repo)

	result, err := service.FindForEvaluation(context.Background(), domain.NotificationTypeMarketingEmail, domain.ChannelEmail, "EU")

	require.NoError(t, err)
	assert.Nil(t, result)
}
