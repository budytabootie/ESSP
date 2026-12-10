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

	// Enable RLS on all tables
	tables := []string{
		"environments", "tenant_api_keys", "provider_configurations",
		"scenarios", "scenario_versions", "scenario_rules", "tenant_scenario_configs", "scenario_executions",
		"transactions", "payment_transactions", "shipping_shipments", "transaction_events",
		"webhook_endpoints", "webhook_subscriptions", "webhook_deliveries",
		"idempotency_records", "audit_logs", "outbox_events",
		"rulesets", "ruleset_versions", "tax_rules", "customs_rules", "compliance_rules",
		"notification_templates", "notifications",
	}

	for _, table := range tables {
		_, err := db.Exec(ctx, fmt.Sprintf("ALTER TABLE %s ENABLE ROW LEVEL SECURITY", table))
		if err != nil {
			log.Printf("Warning: failed to enable RLS on %s: %v", table, err)
		} else {
			fmt.Printf("Enabled RLS on %s\n", table)
		}
	}

	// Create functions
	functions := []string{
		`CREATE OR REPLACE FUNCTION current_tenant_id() RETURNS UUID AS $$
		BEGIN
		    RETURN NULLIF(current_setting('app.current_tenant_id', true), '')::UUID;
		EXCEPTION WHEN OTHERS THEN
		    RETURN NULL;
		END;
		$$ LANGUAGE plpgsql SECURITY DEFINER;`,

		`CREATE OR REPLACE FUNCTION current_environment_id() RETURNS UUID AS $$
		BEGIN
		    RETURN NULLIF(current_setting('app.current_environment_id', true), '')::UUID;
		EXCEPTION WHEN OTHERS THEN
		    RETURN NULL;
		END;
		$$ LANGUAGE plpgsql SECURITY DEFINER;`,
	}

	for _, fn := range functions {
		_, err := db.Exec(ctx, fn)
		if err != nil {
			log.Fatal("failed to create function:", err)
		}
	}
	fmt.Println("Functions created successfully")

	// Platform policies
	policies := []struct {
		name  string
		table string
		sql   string
	}{
		{"tenant_environments", "environments", `CREATE POLICY tenant_environments ON environments USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_api_keys", "tenant_api_keys", `CREATE POLICY tenant_api_keys ON tenant_api_keys USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_provider_configs", "provider_configurations", `CREATE POLICY tenant_provider_configs ON provider_configurations USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_scenarios", "scenarios", `CREATE POLICY tenant_scenarios ON scenarios USING (tenant_id IS NULL OR tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_scenario_versions", "scenario_versions", `CREATE POLICY tenant_scenario_versions ON scenario_versions USING (scenario_id IN (SELECT id FROM scenarios WHERE tenant_id IS NULL OR tenant_id = current_tenant_id())) WITH CHECK (scenario_id IN (SELECT id FROM scenarios WHERE tenant_id = current_tenant_id()));`},
		{"tenant_scenario_rules", "scenario_rules", `CREATE POLICY tenant_scenario_rules ON scenario_rules USING (scenario_version_id IN (SELECT id FROM scenario_versions WHERE scenario_id IN (SELECT id FROM scenarios WHERE tenant_id IS NULL OR tenant_id = current_tenant_id())));`},
		{"tenant_scenario_configs", "tenant_scenario_configs", `CREATE POLICY tenant_scenario_configs ON tenant_scenario_configs USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_scenario_executions", "scenario_executions", `CREATE POLICY tenant_scenario_executions ON scenario_executions USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_transactions", "transactions", `CREATE POLICY tenant_transactions ON transactions USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_payment_transactions", "payment_transactions", `CREATE POLICY tenant_payment_transactions ON payment_transactions USING (transaction_id IN (SELECT id FROM transactions WHERE tenant_id = current_tenant_id()));`},
		{"tenant_shipping_shipments", "shipping_shipments", `CREATE POLICY tenant_shipping_shipments ON shipping_shipments USING (transaction_id IN (SELECT id FROM transactions WHERE tenant_id = current_tenant_id()));`},
		{"tenant_transaction_events", "transaction_events", `CREATE POLICY tenant_transaction_events ON transaction_events USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_webhook_endpoints", "webhook_endpoints", `CREATE POLICY tenant_webhook_endpoints ON webhook_endpoints USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_webhook_subscriptions", "webhook_subscriptions", `CREATE POLICY tenant_webhook_subscriptions ON webhook_subscriptions USING (endpoint_id IN (SELECT id FROM webhook_endpoints WHERE tenant_id = current_tenant_id())) WITH CHECK (endpoint_id IN (SELECT id FROM webhook_endpoints WHERE tenant_id = current_tenant_id()));`},
		{"tenant_webhook_deliveries", "webhook_deliveries", `CREATE POLICY tenant_webhook_deliveries ON webhook_deliveries USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_idempotency_records", "idempotency_records", `CREATE POLICY tenant_idempotency_records ON idempotency_records USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_audit_logs", "audit_logs", `CREATE POLICY tenant_audit_logs ON audit_logs USING (tenant_id IS NULL OR tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_outbox_events", "outbox_events", `CREATE POLICY tenant_outbox_events ON outbox_events USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_rulesets", "rulesets", `CREATE POLICY tenant_rulesets ON rulesets USING (true) WITH CHECK (false);`},
		{"tenant_ruleset_versions", "ruleset_versions", `CREATE POLICY tenant_ruleset_versions ON ruleset_versions USING (true) WITH CHECK (false);`},
		{"tenant_tax_rules", "tax_rules", `CREATE POLICY tenant_tax_rules ON tax_rules USING (true) WITH CHECK (false);`},
		{"tenant_customs_rules", "customs_rules", `CREATE POLICY tenant_customs_rules ON customs_rules USING (true) WITH CHECK (false);`},
		{"tenant_compliance_rules", "compliance_rules", `CREATE POLICY tenant_compliance_rules ON compliance_rules USING (true) WITH CHECK (false);`},
		{"tenant_notification_templates", "notification_templates", `CREATE POLICY tenant_notification_templates ON notification_templates USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
		{"tenant_notifications", "notifications", `CREATE POLICY tenant_notifications ON notifications USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());`},
	}

	for _, p := range policies {
		// Drop if exists first
		_, _ = db.Exec(ctx, fmt.Sprintf("DROP POLICY IF EXISTS %s ON %s", p.name, p.table))
		_, err := db.Exec(ctx, p.sql)
		if err != nil {
			log.Printf("Warning: failed to create policy %s on %s: %v", p.name, p.table, err)
		} else {
			fmt.Printf("Created policy: %s on %s\n", p.name, p.table)
		}
	}

	fmt.Println("\n=== All RLS policies applied ===")

	// Verify
	rows, err := db.Query(ctx, `
		SELECT tablename, policyname FROM pg_policies WHERE schemaname = 'public' ORDER BY tablename, policyname
	`)
	if err != nil {
		log.Fatal("failed to query policies:", err)
	}
	defer rows.Close()

	fmt.Println("\n=== Final Policies ===")
	for rows.Next() {
		var table, policy string
		if err := rows.Scan(&table, &policy); err != nil {
			log.Fatal("failed to scan:", err)
		}
		fmt.Printf("  %s: %s\n", table, policy)
	}
}