package main

import (
	"context"
	"fmt"
	"log"

	"github.com/essp/essp/internal/infrastructure/config"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"golang.org/x/crypto/bcrypt"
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

	// Generate new hash for "admin123"
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), 12)
	if err != nil {
		log.Fatal("failed to hash password:", err)
	}

	// Update admin password
	result, err := db.Exec(ctx, `
		UPDATE admins SET password_hash = $1 WHERE email = 'admin@essp.local'
	`, string(hash))
	if err != nil {
		log.Fatal("failed to update password:", err)
	}

	rowsAffected := result.RowsAffected()
	fmt.Printf("Updated %d admin record(s)\n", rowsAffected)

	// Verify the hash works
	var storedHash string
	err = db.QueryRow(ctx, `SELECT password_hash FROM admins WHERE email = 'admin@essp.local'`).Scan(&storedHash)
	if err != nil {
		log.Fatal("failed to verify:", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte("admin123"))
	if err != nil {
		log.Fatal("password verification failed:", err)
	}

	fmt.Println("Admin password reset successfully! Password: admin123")
}