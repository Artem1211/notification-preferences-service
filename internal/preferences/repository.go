package preferences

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

func (r *Repository) GetDefaults(ctx context.Context) ([]DefaultPreference, error) {
	rows, err := r.queries.GetDefaultPreferences(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]DefaultPreference, len(rows))
	for i, row := range rows {
		result[i] = DefaultPreference{
			NotificationType: domain.NotificationType(row.NotificationType),
			Channel:          domain.Channel(row.Channel),
			Enabled:          row.Enabled,
		}
	}
	return result, nil
}

func (r *Repository) GetDefaultPreference(
	ctx context.Context,
	t domain.NotificationType,
	c domain.Channel,
) (*DefaultPreference, error) {
	row, err := r.queries.GetDefaultPreference(ctx, sqlcgen.GetDefaultPreferenceParams{
		NotificationType: sqlcgen.NotificationType(t),
		Channel:          sqlcgen.Channel(c),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &DefaultPreference{
		NotificationType: domain.NotificationType(row.NotificationType),
		Channel:          domain.Channel(row.Channel),
		Enabled:          row.Enabled,
	}, nil
}

func (r *Repository) GetUserPreferences(ctx context.Context, userID string) ([]UserPreference, error) {
	rows, err := r.queries.GetUserPreferencesByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]UserPreference, len(rows))
	for i, row := range rows {
		result[i] = toUserPreference(row)
	}
	return result, nil
}

func (r *Repository) GetUserPreference(
	ctx context.Context,
	userID string,
	t domain.NotificationType,
	c domain.Channel,
) (*UserPreference, error) {
	row, err := r.queries.GetUserPreference(ctx, sqlcgen.GetUserPreferenceParams{
		UserID:           userID,
		NotificationType: sqlcgen.NotificationType(t),
		Channel:          sqlcgen.Channel(c),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	pref := toUserPreference(row)
	return &pref, nil
}

func (r *Repository) UpsertPreference(
	ctx context.Context,
	userID string,
	t domain.NotificationType,
	c domain.Channel,
	enabled bool,
) (UserPreference, error) {
	row, err := r.queries.UpsertUserPreference(ctx, sqlcgen.UpsertUserPreferenceParams{
		UserID:           userID,
		NotificationType: sqlcgen.NotificationType(t),
		Channel:          sqlcgen.Channel(c),
		Enabled:          enabled,
	})
	if err != nil {
		return UserPreference{}, err
	}
	return toUserPreference(row), nil
}

func (r *Repository) DeletePreference(
	ctx context.Context,
	userID string,
	t domain.NotificationType,
	c domain.Channel,
) error {
	_, err := r.queries.DeleteUserPreference(ctx, sqlcgen.DeleteUserPreferenceParams{
		UserID:           userID,
		NotificationType: sqlcgen.NotificationType(t),
		Channel:          sqlcgen.Channel(c),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrPreferenceNotFound
	}
	return err
}

func (r *Repository) GetQuietHours(ctx context.Context, userID string) (*QuietHours, error) {
	row, err := r.queries.GetQuietHours(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	qh := toQuietHours(row)
	return &qh, nil
}

func (r *Repository) UpsertQuietHours(
	ctx context.Context,
	userID string,
	start, end, timezone string,
) (QuietHours, error) {
	row, err := r.queries.UpsertQuietHours(ctx, sqlcgen.UpsertQuietHoursParams{
		UserID:    userID,
		StartTime: start,
		EndTime:   end,
		Timezone:  timezone,
	})
	if err != nil {
		return QuietHours{}, err
	}
	return toQuietHours(row), nil
}

func (r *Repository) DeleteQuietHours(ctx context.Context, userID string) error {
	_, err := r.queries.DeleteQuietHours(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrQuietHoursNotFound
	}
	return err
}

func toUserPreference(row sqlcgen.UserPreference) UserPreference {
	return UserPreference{
		ID:               row.ID,
		UserID:           row.UserID,
		NotificationType: domain.NotificationType(row.NotificationType),
		Channel:          domain.Channel(row.Channel),
		Enabled:          row.Enabled,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}

func toQuietHours(row sqlcgen.QuietHour) QuietHours {
	return QuietHours{
		UserID:   row.UserID,
		Start:    row.StartTime,
		End:      row.EndTime,
		Timezone: row.Timezone,
	}
}
