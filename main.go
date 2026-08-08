// @title Notification Preferences Service
// @description Manages notification preferences for users across channels and types
// @version 1.0
// @BasePath /
// @securityDefinitions.apikey x-api-key
// @in header
// @name x-api-key
package main

import (
	"fmt"
	"log"
	"os"

	_ "notification-preferences-service/docs"

	"notification-preferences-service/internal/app"
	"notification-preferences-service/internal/db"
)

func requireEnv(keys ...string) error {
	var missing []string
	for _, key := range keys {
		if os.Getenv(key) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %v", missing)
	}
	return nil
}

func run() error {
	if err := requireEnv("DATABASE_URL", "API_KEY"); err != nil {
		return err
	}

	conn, err := db.Connect(os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() { _ = conn.Close() }()

	router, err := app.NewRouter(conn, os.Getenv("API_KEY"))
	if err != nil {
		return fmt.Errorf("build router: %w", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	return router.Run(":" + port)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
