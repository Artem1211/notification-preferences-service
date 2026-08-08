package policies

import (
	"os"
	"testing"

	"notification-preferences-service/internal/testutil"
)

func TestMain(m *testing.M) {
	dsn, teardown := testutil.StartPostgres("../../migrations", "policies_test")
	os.Setenv("DATABASE_URL", dsn)

	code := m.Run()

	teardown()
	os.Exit(code)
}
