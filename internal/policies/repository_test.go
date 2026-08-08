package policies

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

func TestRepository_UpsertAndFindForEvaluation(t *testing.T) {
	conn := setupTestDB(t)
	repo := NewRepository(conn)
	ctx := context.Background()
	region := uuid.NewString()

	_, err := repo.Upsert(ctx, CreatePolicyRequest{
		NotificationType: domain.NotificationTypeMarketingEmail,
		Channel:          domain.ChannelEmail,
		Region:           region,
		Enabled:          false,
	})
	require.NoError(t, err)

	found, err := repo.FindForEvaluation(ctx, domain.NotificationTypeMarketingEmail, domain.ChannelEmail, region)
	require.NoError(t, err)
	require.NotNil(t, found)
	require.False(t, found.Enabled)
}

func TestRepository_FindForEvaluation_ReturnsNilWhenMissing(t *testing.T) {
	conn := setupTestDB(t)
	repo := NewRepository(conn)

	found, err := repo.FindForEvaluation(context.Background(), domain.NotificationTypeMarketingEmail, domain.ChannelEmail, uuid.NewString())

	require.NoError(t, err)
	require.Nil(t, found)
}

func TestRepository_FindAll_ReturnsTotalCount(t *testing.T) {
	conn := setupTestDB(t)
	repo := NewRepository(conn)
	ctx := context.Background()
	region := uuid.NewString()

	_, err := repo.Upsert(ctx, CreatePolicyRequest{
		NotificationType: domain.NotificationTypeMarketingSms,
		Channel:          domain.ChannelSms,
		Region:           region,
		Enabled:          true,
	})
	require.NoError(t, err)

	list, err := repo.FindAll(ctx, 100, 0)
	require.NoError(t, err)
	require.GreaterOrEqual(t, list.Total, int64(1))
	require.NotEmpty(t, list.Items)
}
