package policies

import (
	"context"
	"database/sql"
	"errors"

	"notification-preferences-service/internal/db/sqlcgen"
	"notification-preferences-service/internal/domain"
)

type Repository struct {
	queries *sqlcgen.Queries
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{queries: sqlcgen.New(db)}
}

func (r *Repository) Upsert(ctx context.Context, req CreatePolicyRequest) (Policy, error) {
	row, err := r.queries.UpsertPolicy(ctx, sqlcgen.UpsertPolicyParams{
		NotificationType: sqlcgen.NotificationType(req.NotificationType),
		Channel:          sqlcgen.Channel(req.Channel),
		Region:           req.Region,
		Enabled:          req.Enabled,
	})
	if err != nil {
		return Policy{}, err
	}
	return toPolicy(row), nil
}

func (r *Repository) FindAll(ctx context.Context, limit, offset int32) (PolicyList, error) {
	rows, err := r.queries.ListPolicies(ctx, sqlcgen.ListPoliciesParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return PolicyList{}, err
	}

	total, err := r.queries.CountPolicies(ctx)
	if err != nil {
		return PolicyList{}, err
	}

	items := make([]Policy, len(rows))
	for i, row := range rows {
		items[i] = toPolicy(row)
	}
	return PolicyList{Items: items, Total: total}, nil
}

func (r *Repository) FindForEvaluation(
	ctx context.Context,
	t domain.NotificationType,
	c domain.Channel,
	region string,
) (*Policy, error) {
	row, err := r.queries.FindPolicyForEvaluation(ctx, sqlcgen.FindPolicyForEvaluationParams{
		NotificationType: sqlcgen.NotificationType(t),
		Channel:          sqlcgen.Channel(c),
		Region:           region,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	policy := toPolicy(row)
	return &policy, nil
}

func toPolicy(row sqlcgen.GlobalPolicy) Policy {
	return Policy{
		ID:               row.ID,
		NotificationType: domain.NotificationType(row.NotificationType),
		Channel:          domain.Channel(row.Channel),
		Region:           row.Region,
		Enabled:          row.Enabled,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}
