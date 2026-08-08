package testutil

import (
	"database/sql"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"notification-preferences-service/internal/db"
)

func ConnectDB(t *testing.T) *sql.DB {
	t.Helper()
	conn, err := db.Connect(os.Getenv("DATABASE_URL"))
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	return conn
}
