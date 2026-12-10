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

	// Test creating a policy directly
	_, err = db.Exec(ctx, `
		CREATE OR REPLACE FUNCTION current_tenant_id() RETURNS UUID AS $$
		BEGIN
		    RETURN NULLIF(current_setting('app.current_tenant_id', true), '')::UUID;
		EXCEPTION WHEN OTHERS THEN
		    RETURN NULL;
		END;
		$$ LANGUAGE plpgsql SECURITY DEFINER;
	`)
	if err != nil {
		log.Fatal("failed to create function:", err)
	}
	fmt.Println("Function created successfully")

	_, err = db.Exec(ctx, `
		CREATE POLICY tenant_environments ON environments
		    USING (tenant_id = current_tenant_id())
		    WITH CHECK (tenant_id = current_tenant_id());
	`)
	if err != nil {
		log.Fatal("failed to create policy:", err)
	}
	fmt.Println("Policy created successfully")

	// Verify
	rows, err := db.Query(ctx, `
		SELECT policyname FROM pg_policies WHERE tablename = 'environments'
	`)
	if err != nil {
		log.Fatal("failed to query policies:", err)
	}
	defer rows.Close()

	fmt.Println("Policies on environments:")
	for rows.Next() {
		var policy string
		if err := rows.Scan(&policy); err != nil {
			log.Fatal("failed to scan:", err)
		}
		fmt.Printf("  - %s\n", policy)
	}
}