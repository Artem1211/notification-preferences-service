package policies

import (
	"context"

	"notification-preferences-service/internal/domain"
)

type repository interface {
	Upsert(ctx context.Context, req CreatePolicyRequest) (Policy, error)
	FindAll(ctx context.Context, limit, offset int32) (PolicyList, error)
	FindForEvaluation(ctx context.Context, t domain.NotificationType, c domain.Channel, region string) (*Policy, error)
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Upsert(ctx context.Context, req CreatePolicyRequest) (Policy, error) {
	return s.repo.Upsert(ctx, req)
}

func (s *Service) FindAll(ctx context.Context, limit, offset int32) (PolicyList, error) {
	return s.repo.FindAll(ctx, limit, offset)
}

func (s *Service) FindForEvaluation(
	ctx context.Context,
	t domain.NotificationType,
	c domain.Channel,
	region string,
) (*Policy, error) {
	return s.repo.FindForEvaluation(ctx, t, c, region)
}
