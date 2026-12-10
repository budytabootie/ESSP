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

	// Check admin password hash
	var email, passwordHash string
	err = db.QueryRow(ctx, `SELECT email, password_hash FROM admins WHERE email = 'admin@essp.local'`).Scan(&email, &passwordHash)
	if err != nil {
		log.Fatal("failed to query:", err)
	}

	fmt.Printf("Email: %s\n", email)
	fmt.Printf("Hash: %s\n", passwordHash)

	// Verify the hash
	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte("admin123"))
	if err != nil {
		fmt.Println("Password verification FAILED:", err)
	} else {
		fmt.Println("Password verification SUCCESS")
	}
}