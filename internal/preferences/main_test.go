package preferences

import (
	"os"
	"testing"

	"notification-preferences-service/internal/testutil"
)

func TestMain(m *testing.M) {
	dsn, teardown := testutil.StartPostgres("../../migrations", "preferences_test")
	os.Setenv("DATABASE_URL", dsn)

	code := m.Run()

	teardown()
	os.Exit(code)
}
