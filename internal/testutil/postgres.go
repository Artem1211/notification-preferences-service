package testutil

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func StartPostgres(migrationsPath, dbName string) (dsn string, teardown func()) {
	ctx := context.Background()

	container, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbName),
		postgres.WithPassword(dbName),
	)
	if err != nil {
		fmt.Println("failed to start test database:", err)
		os.Exit(1)
	}

	dsn, err = container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Println("failed to get connection string:", err)
		_ = container.Terminate(ctx)
		os.Exit(1)
	}

	const maxAttempts = 5
	var migrateErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		migrateCmd := exec.CommandContext(ctx, "migrate", "-path", migrationsPath, "-database", dsn, "up")
		output, err := migrateCmd.CombinedOutput()
		if err == nil {
			migrateErr = nil
			break
		}
		migrateErr = fmt.Errorf("%w: %s", err, output)
		time.Sleep(500 * time.Millisecond)
	}
	if migrateErr != nil {
		fmt.Println("failed to apply migrations:", migrateErr)
		_ = container.Terminate(ctx)
		os.Exit(1)
	}

	return dsn, func() {
		_ = container.Terminate(ctx)
	}
}
