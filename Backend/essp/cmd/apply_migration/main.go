package main

import (
	"context"
	"fmt"
	"log"

	"github.com/essp/essp/internal/infrastructure/config"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
)

func main() {
	cfg, err := config.Load("configs")
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	appLog := logger.New(&cfg.Logging)

	ctx := context.Background()
	db, err := database.NewPool(ctx, &cfg.Database, appLog)
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}
	defer db.Close()

	// Read and execute migration
	migrationSQL := `
		ALTER TABLE admins ADD COLUMN IF NOT EXISTS token TEXT UNIQUE;
		ALTER TABLE admins ADD COLUMN IF NOT EXISTS token_expires_at TIMESTAMPTZ;
		CREATE INDEX IF NOT EXISTS idx_admins_token ON admins(token);
		CREATE INDEX IF NOT EXISTS idx_admins_token_expires ON admins(token_expires_at);
	`

	_, err = db.Exec(ctx, migrationSQL)
	if err != nil {
		log.Fatal("failed to apply migration:", err)
	}

	fmt.Println("Migration applied successfully!")
}