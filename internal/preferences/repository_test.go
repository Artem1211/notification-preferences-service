package preferences

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"notification-preferences-service/internal/db"
	"notification-preferences-service/internal/domain"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	conn, err := db.Connect(os.Getenv("DATABASE_URL"))
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	return conn
}

func TestRepository_UpsertAndGetPreference(t *testing.T) {
	conn := setupTestDB(t)
	repo := NewRepository(conn)
	ctx := context.Background()
	userID := uuid.NewString()

	upserted, err := repo.UpsertPreference(ctx, userID, domain.NotificationTypeMarketingEmail, domain.ChannelEmail, true)
	require.NoError(t, err)
	require.True(t, upserted.Enabled)

	got, err := repo.GetUserPreference(ctx, userID, domain.NotificationTypeMarketingEmail, domain.ChannelEmail)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.True(t, got.Enabled)

	updated, err := repo.UpsertPreference(ctx, userID, domain.NotificationTypeMarketingEmail, domain.ChannelEmail, false)
	require.NoError(t, err)
	require.False(t, updated.Enabled)
}

func TestRepository_GetUserPreference_ReturnsNilWhenMissing(t *testing.T) {
	conn := setupTestDB(t)
	repo := NewRepository(conn)

	got, err := repo.GetUserPreference(context.Background(), uuid.NewString(), domain.NotificationTypeMarketingEmail, domain.ChannelEmail)

	require.NoError(t, err)
	require.Nil(t, got)
}

func TestRepository_DeletePreference_NotFoundReturnsSentinel(t *testing.T) {
	conn := setupTestDB(t)
	repo := NewRepository(conn)

	err := repo.DeletePreference(context.Background(), uuid.NewString(), domain.NotificationTypeMarketingEmail, domain.ChannelEmail)

	require.ErrorIs(t, err, ErrPreferenceNotFound)
}

func TestRepository_QuietHours_UpsertGetDelete(t *testing.T) {
	conn := setupTestDB(t)
	repo := NewRepository(conn)
	ctx := context.Background()
	userID := uuid.NewString()

	upserted, err := repo.UpsertQuietHours(ctx, userID, "22:00", "08:00", "Europe/Kyiv")
	require.NoError(t, err)
	require.Equal(t, "22:00", upserted.Start)

	got, err := repo.GetQuietHours(ctx, userID)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, "08:00", got.End)

	require.NoError(t, repo.DeleteQuietHours(ctx, userID))

	err = repo.DeleteQuietHours(ctx, userID)
	require.ErrorIs(t, err, ErrQuietHoursNotFound)
}

func TestRepository_GetDefaults_ReturnsSeeded(t *testing.T) {
	conn := setupTestDB(t)
	repo := NewRepository(conn)

	defaults, err := repo.GetDefaults(context.Background())

	require.NoError(t, err)
	require.Len(t, defaults, 6)
}
