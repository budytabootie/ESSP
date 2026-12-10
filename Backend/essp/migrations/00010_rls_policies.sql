-- +goose Up
-- ESSP Phase 7: Row-Level Security Policies
-- Adds actual RLS policies for tenant isolation (defense-in-depth)

-- Create function to get current tenant ID from session variable
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION current_tenant_id() RETURNS UUID AS $$
BEGIN
    RETURN NULLIF(current_setting('app.current_tenant_id', true), '')::UUID;
EXCEPTION WHEN OTHERS THEN
    RETURN NULL;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION current_environment_id() RETURNS UUID AS $$
BEGIN
    RETURN NULLIF(current_setting('app.current_environment_id', true), '')::UUID;
EXCEPTION WHEN OTHERS THEN
    RETURN NULL;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;
-- +goose StatementEnd

-- ============================================================
-- RLS Policies for Platform Tables
-- ============================================================

-- environments: tenant can only see their own environments
CREATE POLICY tenant_environments ON environments
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- tenant_api_keys: tenant can only see their own API keys
CREATE POLICY tenant_api_keys ON tenant_api_keys
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- provider_configurations: tenant can only see their own provider configs
CREATE POLICY tenant_provider_configs ON provider_configurations
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- ============================================================
-- RLS Policies for Simulation Tables
-- ============================================================

-- scenarios: tenant can see global (NULL tenant_id) + their own
CREATE POLICY tenant_scenarios ON scenarios
    USING (tenant_id IS NULL OR tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- scenario_versions: tenant can see versions of accessible scenarios
CREATE POLICY tenant_scenario_versions ON scenario_versions
    USING (
        scenario_id IN (
            SELECT id FROM scenarios WHERE tenant_id IS NULL OR tenant_id = current_tenant_id()
        )
    )
    WITH CHECK (
        scenario_id IN (
            SELECT id FROM scenarios WHERE tenant_id = current_tenant_id()
        )
    );

-- scenario_rules: tenant can see rules of accessible scenario versions
CREATE POLICY tenant_scenario_rules ON scenario_rules
    USING (
        scenario_version_id IN (
            SELECT id FROM scenario_versions WHERE scenario_id IN (
                SELECT id FROM scenarios WHERE tenant_id IS NULL OR tenant_id = current_tenant_id()
            )
        )
    );

-- tenant_scenario_configs: tenant can only see their own configs
CREATE POLICY tenant_scenario_configs ON tenant_scenario_configs
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- scenario_executions: tenant can only see their own executions
CREATE POLICY tenant_scenario_executions ON scenario_executions
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- ============================================================
-- RLS Policies for Transaction Tables
-- ============================================================

-- transactions: tenant can only see their own transactions
CREATE POLICY tenant_transactions ON transactions
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- payment_transactions: tenant can only see their own payment transactions
CREATE POLICY tenant_payment_transactions ON payment_transactions
    USING (
        transaction_id IN (
            SELECT id FROM transactions WHERE tenant_id = current_tenant_id()
        )
    );

-- shipping_shipments: tenant can only see their own shipments
CREATE POLICY tenant_shipping_shipments ON shipping_shipments
    USING (
        transaction_id IN (
            SELECT id FROM transactions WHERE tenant_id = current_tenant_id()
        )
    );

-- transaction_events: tenant can only see events of their transactions
CREATE POLICY tenant_transaction_events ON transaction_events
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- ============================================================
-- RLS Policies for Webhook Tables
-- ============================================================

-- webhook_endpoints: tenant can only see their own endpoints
CREATE POLICY tenant_webhook_endpoints ON webhook_endpoints
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- webhook_subscriptions: tenant can only see subscriptions for their endpoints
CREATE POLICY tenant_webhook_subscriptions ON webhook_subscriptions
    USING (
        endpoint_id IN (
            SELECT id FROM webhook_endpoints WHERE tenant_id = current_tenant_id()
        )
    )
    WITH CHECK (
        endpoint_id IN (
            SELECT id FROM webhook_endpoints WHERE tenant_id = current_tenant_id()
        )
    );

-- webhook_deliveries: tenant can only see their own deliveries
CREATE POLICY tenant_webhook_deliveries ON webhook_deliveries
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- ============================================================
-- RLS Policies for Operations Tables
-- ============================================================

-- idempotency_records: tenant can only see their own records
CREATE POLICY tenant_idempotency_records ON idempotency_records
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- audit_logs: tenant can only see their own audit logs
CREATE POLICY tenant_audit_logs ON audit_logs
    USING (tenant_id IS NULL OR tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- outbox_events: tenant can only see their own outbox events
CREATE POLICY tenant_outbox_events ON outbox_events
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- ============================================================
-- RLS Policies for Business Rules Tables
-- ============================================================

-- rulesets: global read access, admin write
CREATE POLICY tenant_rulesets ON rulesets
    USING (true)  -- All tenants can read rulesets
    WITH CHECK (false);  -- Only admins can modify (via service role)

-- ruleset_versions: global read access
CREATE POLICY tenant_ruleset_versions ON ruleset_versions
    USING (true)
    WITH CHECK (false);

-- tax_rules: global read access
CREATE POLICY tenant_tax_rules ON tax_rules
    USING (true)
    WITH CHECK (false);

-- customs_rules: global read access
CREATE POLICY tenant_customs_rules ON customs_rules
    USING (true)
    WITH CHECK (false);

-- compliance_rules: global read access
CREATE POLICY tenant_compliance_rules ON compliance_rules
    USING (true)
    WITH CHECK (false);

-- notification_templates: tenant can only see their own templates
CREATE POLICY tenant_notification_templates ON notification_templates
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- notifications: tenant can only see their own notifications
CREATE POLICY tenant_notifications ON notifications
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

-- ============================================================
-- RLS Policies for Admin Tables
-- ============================================================

-- admins: no tenant isolation (global admin table)
-- Admin access is controlled by application layer, not RLS
-- We don't enable RLS on admins table to allow admin operations

-- admin_sessions: no tenant isolation (global admin table)
-- Admin access is controlled by application layer

-- async_jobs: no tenant isolation (system-wide job queue)
-- Worker processes run with elevated privileges

-- +goose Down
-- Drop RLS policies (in reverse order)

-- Business Rules
DROP POLICY IF EXISTS tenant_notifications ON notifications;
DROP POLICY IF EXISTS tenant_notification_templates ON notification_templates;
DROP POLICY IF EXISTS tenant_compliance_rules ON compliance_rules;
DROP POLICY IF EXISTS tenant_customs_rules ON customs_rules;
DROP POLICY IF EXISTS tenant_tax_rules ON tax_rules;
DROP POLICY IF EXISTS tenant_ruleset_versions ON ruleset_versions;
DROP POLICY IF EXISTS tenant_rulesets ON rulesets;

-- Operations
DROP POLICY IF EXISTS tenant_outbox_events ON outbox_events;
DROP POLICY IF EXISTS tenant_audit_logs ON audit_logs;
DROP POLICY IF EXISTS tenant_idempotency_records ON idempotency_records;

-- Webhooks
DROP POLICY IF EXISTS tenant_webhook_deliveries ON webhook_deliveries;
DROP POLICY IF EXISTS tenant_webhook_subscriptions ON webhook_subscriptions;
DROP POLICY IF EXISTS tenant_webhook_endpoints ON webhook_endpoints;

-- Transactions
DROP POLICY IF EXISTS tenant_transaction_events ON transaction_events;
DROP POLICY IF EXISTS tenant_shipping_shipments ON shipping_shipments;
DROP POLICY IF EXISTS tenant_payment_transactions ON payment_transactions;
DROP POLICY IF EXISTS tenant_transactions ON transactions;

-- Simulation
DROP POLICY IF EXISTS tenant_scenario_executions ON scenario_executions;
DROP POLICY IF EXISTS tenant_scenario_configs ON tenant_scenario_configs;
DROP POLICY IF EXISTS tenant_scenario_rules ON scenario_rules;
DROP POLICY IF EXISTS tenant_scenario_versions ON scenario_versions;
DROP POLICY IF EXISTS tenant_scenarios ON scenarios;

-- Platform
DROP POLICY IF EXISTS tenant_provider_configs ON provider_configurations;
DROP POLICY IF EXISTS tenant_api_keys ON tenant_api_keys;
DROP POLICY IF EXISTS tenant_environments ON environments;

-- Functions
DROP FUNCTION IF EXISTS current_environment_id();
DROP FUNCTION IF EXISTS current_tenant_id();