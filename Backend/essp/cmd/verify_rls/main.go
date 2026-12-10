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

	// Check RLS policies
	rows, err := db.Query(ctx, `
		SELECT schemaname, tablename, policyname, cmd, qual, with_check
		FROM pg_policies
		WHERE schemaname = 'public'
		ORDER BY tablename, policyname
	`)
	if err != nil {
		log.Fatal("failed to query policies:", err)
	}
	defer rows.Close()

	fmt.Println("=== RLS Policies ===")
	for rows.Next() {
		var schema, table, policy, cmd string
		var qual, withCheck *string
		if err := rows.Scan(&schema, &table, &policy, &cmd, &qual, &withCheck); err != nil {
			log.Fatal("failed to scan:", err)
		}
		q := ""
		if qual != nil {
			q = *qual
		}
		wc := ""
		if withCheck != nil {
			wc = *withCheck
		}
		fmt.Printf("Table: %s | Policy: %s | Cmd: %s | Qual: %s | WithCheck: %s\n", table, policy, cmd, q, wc)
	}

	// Check if RLS is enabled
	rows2, err := db.Query(ctx, `
		SELECT relname, relrowsecurity
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public'
		AND c.relrowsecurity = true
		ORDER BY relname
	`)
	if err != nil {
		log.Fatal("failed to query RLS status:", err)
	}
	defer rows2.Close()

	fmt.Println("\n=== Tables with RLS Enabled ===")
	for rows2.Next() {
		var table string
		var enabled bool
		if err := rows2.Scan(&table, &enabled); err != nil {
			log.Fatal("failed to scan:", err)
		}
		fmt.Printf("%s: RLS=%v\n", table, enabled)
	}
}