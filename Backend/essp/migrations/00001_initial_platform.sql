-- +goose Up
-- ESSP Phase 1: Platform Foundation
-- Creates core platform tables: tenants, environments, api_keys, modules, providers, provider_configurations

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================
-- 1. TENANTS
-- ============================================================
CREATE TABLE tenants (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    slug            VARCHAR(100) NOT NULL UNIQUE,
    status          VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'disabled')),
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tenants_slug ON tenants(slug);
CREATE INDEX idx_tenants_status ON tenants(status);

-- ============================================================
-- 2. ENVIRONMENTS
-- ============================================================
CREATE TABLE environments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name                VARCHAR(50) NOT NULL CHECK (name IN ('development', 'testing', 'demo', 'sandbox', 'production')),
    slug                VARCHAR(50) NOT NULL,
    status              VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    execution_mode      VARCHAR(20) NOT NULL DEFAULT 'simulation' CHECK (execution_mode IN ('simulation', 'provider_sandbox', 'live')),
    settings            JSONB NOT NULL DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, slug)
);

CREATE INDEX idx_environments_tenant ON environments(tenant_id);
CREATE INDEX idx_environments_slug ON environments(tenant_id, slug);

-- ============================================================
-- 3. TENANT API KEYS
-- ============================================================
CREATE TABLE tenant_api_keys (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id  UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    key_prefix      VARCHAR(20) NOT NULL,
    key_hash        TEXT NOT NULL,
    scopes          JSONB NOT NULL DEFAULT '[]',
    status          VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'revoked', 'expired')),
    expires_at      TIMESTAMPTZ,
    last_used_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tenant_api_keys_tenant ON tenant_api_keys(tenant_id);
CREATE INDEX idx_tenant_api_keys_env ON tenant_api_keys(environment_id);
CREATE INDEX idx_tenant_api_keys_prefix ON tenant_api_keys(key_prefix);
CREATE INDEX idx_tenant_api_keys_status ON tenant_api_keys(status);

-- ============================================================
-- 4. MODULES
-- ============================================================
CREATE TABLE modules (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code        VARCHAR(50) NOT NULL UNIQUE,
    name        VARCHAR(100) NOT NULL,
    description TEXT,
    status      VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Insert core modules
INSERT INTO modules (code, name, description) VALUES
    ('payment', 'Payment', 'Payment authorization, capture, void, refund'),
    ('shipping', 'Shipping', 'Rate quotes, shipment creation, tracking'),
    ('tax', 'Tax', 'Tax calculation and tax rules'),
    ('customs', 'Customs', 'Customs assessment and declaration simulation'),
    ('compliance', 'Food Compliance', 'Food import requirements and compliance validation');

-- ============================================================
-- 5. PROVIDERS
-- ============================================================
CREATE TABLE providers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    module_id       UUID NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    code            VARCHAR(50) NOT NULL,
    name            VARCHAR(100) NOT NULL,
    adapter_type    VARCHAR(50) NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    capabilities    JSONB NOT NULL DEFAULT '{}',
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (module_id, code)
);

CREATE INDEX idx_providers_module ON providers(module_id);
CREATE INDEX idx_providers_status ON providers(status);

-- Insert mock providers for each module
INSERT INTO providers (module_id, code, name, adapter_type, capabilities) VALUES
    -- Payment providers
    ((SELECT id FROM modules WHERE code = 'payment'), 'mock', 'Mock Payment', 'mock_payment', '{"authorize": true, "capture": true, "void": true, "refund": true, "webhooks": true}'),
    -- Shipping providers
    ((SELECT id FROM modules WHERE code = 'shipping'), 'mock', 'Mock Shipping', 'mock_shipping', '{"quotes": true, "shipments": true, "tracking": true, "webhooks": true}'),
    -- Tax providers
    ((SELECT id FROM modules WHERE code = 'tax'), 'internal', 'ESSP Tax Simulator', 'essp_tax', '{"calculate": true, "rulesets": true}'),
    -- Customs providers
    ((SELECT id FROM modules WHERE code = 'customs'), 'internal', 'ESSP Customs Simulator', 'essp_customs', '{"assessments": true, "declarations": true, "webhooks": true}'),
    -- Compliance providers
    ((SELECT id FROM modules WHERE code = 'compliance'), 'internal', 'ESSP Compliance Simulator', 'essp_compliance', '{"validations": true, "notifications": true, "webhooks": true}');

-- ============================================================
-- 6. PROVIDER CONFIGURATIONS
-- ============================================================
CREATE TABLE provider_configurations (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id          UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    provider_id             UUID NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
    status                  VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    configuration           JSONB NOT NULL DEFAULT '{}',
    secret_reference        TEXT,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, environment_id, provider_id)
);

CREATE INDEX idx_provider_configs_tenant ON provider_configurations(tenant_id);
CREATE INDEX idx_provider_configs_env ON provider_configurations(environment_id);
CREATE INDEX idx_provider_configs_provider ON provider_configurations(provider_id);

-- ============================================================
-- 7. TRANSACTIONS
-- ============================================================
CREATE TABLE transactions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id          UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    module_id               UUID NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    provider_id             UUID NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
    provider_config_id      UUID NOT NULL REFERENCES provider_configurations(id) ON DELETE CASCADE,
    transaction_reference   VARCHAR(255) NOT NULL,
    provider_reference      VARCHAR(255),
    status                  VARCHAR(50) NOT NULL DEFAULT 'created',
    amount_minor            BIGINT,
    currency                CHAR(3),
    metadata                JSONB NOT NULL DEFAULT '{}',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, transaction_reference)
);

CREATE INDEX idx_transactions_tenant ON transactions(tenant_id);
CREATE INDEX idx_transactions_env ON transactions(environment_id);
CREATE INDEX idx_transactions_ref ON transactions(tenant_id, transaction_reference);
CREATE INDEX idx_transactions_status ON transactions(status);

-- ============================================================
-- 8. TRANSACTION EVENTS
-- ============================================================
CREATE TABLE transaction_events (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id      UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    transaction_id      UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    event_type          VARCHAR(100) NOT NULL,
    previous_status     VARCHAR(50),
    new_status          VARCHAR(50),
    payload             JSONB NOT NULL DEFAULT '{}',
    occurred_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_transaction_events_txn ON transaction_events(transaction_id);
CREATE INDEX idx_transaction_events_tenant ON transaction_events(tenant_id);

-- ============================================================
-- 9. PAYMENT TRANSACTIONS
-- ============================================================
CREATE TABLE payment_transactions (
    transaction_id            UUID PRIMARY KEY REFERENCES transactions(id) ON DELETE CASCADE,
    authorization_reference   VARCHAR(255),
    captured_amount_minor     BIGINT NOT NULL DEFAULT 0,
    refunded_amount_minor     BIGINT NOT NULL DEFAULT 0,
    payment_method_type       VARCHAR(50),
    payment_details           JSONB NOT NULL DEFAULT '{}',
    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 10. SHIPPING SHIPMENTS
-- ============================================================
CREATE TABLE shipping_shipments (
    transaction_id        UUID PRIMARY KEY REFERENCES transactions(id) ON DELETE CASCADE,
    shipment_reference    VARCHAR(255) NOT NULL,
    tracking_number       VARCHAR(255),
    service_code          VARCHAR(100),
    origin_country        CHAR(2),
    destination_country   CHAR(2),
    shipment_details      JSONB NOT NULL DEFAULT '{}',
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 11. SCENARIOS
-- ============================================================
CREATE TABLE scenarios (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID REFERENCES tenants(id) ON DELETE CASCADE,
    module_id       UUID NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    provider_id     UUID REFERENCES providers(id) ON DELETE SET NULL,
    code            VARCHAR(100) NOT NULL,
    name            VARCHAR(255) NOT NULL,
    description     TEXT,
    scope           VARCHAR(20) NOT NULL DEFAULT 'tenant' CHECK (scope IN ('system', 'tenant')),
    status          VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled', 'archived')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, module_id, code)
);

CREATE INDEX idx_scenarios_tenant ON scenarios(tenant_id);
CREATE INDEX idx_scenarios_module ON scenarios(module_id);
CREATE INDEX idx_scenarios_scope ON scenarios(scope);

-- ============================================================
-- 12. SCENARIO VERSIONS
-- ============================================================
CREATE TABLE scenario_versions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scenario_id         UUID NOT NULL REFERENCES scenarios(id) ON DELETE CASCADE,
    version             INTEGER NOT NULL,
    status              VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'superseded', 'archived')),
    definition          JSONB NOT NULL DEFAULT '{}',
    created_by          UUID REFERENCES tenants(id) ON DELETE SET NULL,
    published_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (scenario_id, version)
);

CREATE INDEX idx_scenario_versions_scenario ON scenario_versions(scenario_id);
CREATE INDEX idx_scenario_versions_status ON scenario_versions(status);

-- ============================================================
-- 13. SCENARIO RULES
-- ============================================================
CREATE TABLE scenario_rules (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scenario_version_id     UUID NOT NULL REFERENCES scenario_versions(id) ON DELETE CASCADE,
    rule_type               VARCHAR(50) NOT NULL CHECK (rule_type IN ('condition', 'response', 'transition', 'fault', 'event')),
    sequence                INTEGER NOT NULL,
    condition               JSONB NOT NULL DEFAULT '{}',
    action                  JSONB NOT NULL DEFAULT '{}',
    status                  VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_scenario_rules_version ON scenario_rules(scenario_version_id, sequence);

-- ============================================================
-- 14. TENANT SCENARIO CONFIGS
-- ============================================================
CREATE TABLE tenant_scenario_configs (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id          UUID REFERENCES environments(id) ON DELETE CASCADE,
    scenario_id             UUID NOT NULL REFERENCES scenarios(id) ON DELETE CASCADE,
    enabled                 BOOLEAN NOT NULL DEFAULT true,
    version_selection_mode  VARCHAR(20) NOT NULL DEFAULT 'follow_default' CHECK (version_selection_mode IN ('follow_default', 'pinned')),
    pinned_version_id       UUID REFERENCES scenario_versions(id) ON DELETE SET NULL,
    override_config         JSONB NOT NULL DEFAULT '{}',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, scenario_id),
    UNIQUE (tenant_id, environment_id, scenario_id)
);

CREATE INDEX idx_tenant_scenario_configs_tenant ON tenant_scenario_configs(tenant_id);
CREATE INDEX idx_tenant_scenario_configs_env ON tenant_scenario_configs(environment_id);

-- ============================================================
-- 15. SCENARIO EXECUTIONS
-- ============================================================
CREATE TABLE scenario_executions (
    id                          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id                   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id              UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    scenario_id                 UUID NOT NULL REFERENCES scenarios(id) ON DELETE CASCADE,
    scenario_version_id         UUID NOT NULL REFERENCES scenario_versions(id) ON DELETE CASCADE,
    transaction_id              UUID REFERENCES transactions(id) ON DELETE SET NULL,
    request_id                  UUID,
    execution_source            VARCHAR(50) NOT NULL CHECK (execution_source IN ('request_override', 'tenant', 'environment', 'module')),
    override_snapshot           JSONB,
    resolved_config_snapshot    JSONB,
    input_snapshot              JSONB,
    result_snapshot             JSONB,
    status                      VARCHAR(20) NOT NULL DEFAULT 'success' CHECK (status IN ('success', 'failed')),
    started_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at                TIMESTAMPTZ
);

CREATE INDEX idx_scenario_executions_tenant ON scenario_executions(tenant_id);
CREATE INDEX idx_scenario_executions_version ON scenario_executions(scenario_version_id);

-- ============================================================
-- 16. WEBHOOK ENDPOINTS
-- ============================================================
CREATE TABLE webhook_endpoints (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id      UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    name                VARCHAR(255) NOT NULL,
    url                 TEXT NOT NULL,
    secret_reference    TEXT,
    status              VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_webhook_endpoints_tenant ON webhook_endpoints(tenant_id);
CREATE INDEX idx_webhook_endpoints_env ON webhook_endpoints(environment_id);

-- ============================================================
-- 17. WEBHOOK SUBSCRIPTIONS
-- ============================================================
CREATE TABLE webhook_subscriptions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    endpoint_id         UUID NOT NULL REFERENCES webhook_endpoints(id) ON DELETE CASCADE,
    event_type          VARCHAR(100) NOT NULL,
    status              VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_webhook_subscriptions_endpoint ON webhook_subscriptions(endpoint_id);
CREATE INDEX idx_webhook_subscriptions_event ON webhook_subscriptions(event_type);

-- ============================================================
-- 18. WEBHOOK DELIVERIES
-- ============================================================
CREATE TABLE webhook_deliveries (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id      UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    endpoint_id         UUID NOT NULL REFERENCES webhook_endpoints(id) ON DELETE CASCADE,
    event_id            UUID NOT NULL,
    attempt_number      INTEGER NOT NULL DEFAULT 1,
    status              VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'delivered', 'failed')),
    response_status     INTEGER,
    response_body       JSONB,
    error_message       TEXT,
    scheduled_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    delivered_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_webhook_deliveries_status ON webhook_deliveries(status, scheduled_at);
CREATE INDEX idx_webhook_deliveries_endpoint ON webhook_deliveries(endpoint_id);

-- ============================================================
-- 19. OUTBOX EVENTS
-- ============================================================
CREATE TABLE outbox_events (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    event_type          VARCHAR(100) NOT NULL,
    payload             JSONB NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at        TIMESTAMPTZ
);

CREATE INDEX idx_outbox_events_tenant ON outbox_events(tenant_id, processed_at);

-- ============================================================
-- 20. IDEMPOTENCY RECORDS
-- ============================================================
CREATE TABLE idempotency_records (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id      UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    idempotency_key     VARCHAR(255) NOT NULL,
    endpoint            VARCHAR(255) NOT NULL,
    request_hash        TEXT NOT NULL,
    response_status     INTEGER,
    response_body       JSONB,
    resource_id         UUID,
    status              VARCHAR(20) NOT NULL DEFAULT 'processing' CHECK (status IN ('processing', 'completed', 'failed')),
    expires_at          TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, environment_id, endpoint, idempotency_key)
);

CREATE INDEX idx_idempotency_records_expires ON idempotency_records(expires_at);

-- ============================================================
-- 21. AUDIT LOGS
-- ============================================================
CREATE TABLE audit_logs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID REFERENCES tenants(id) ON DELETE SET NULL,
    actor_type          VARCHAR(50) NOT NULL CHECK (actor_type IN ('user', 'api_key', 'system')),
    actor_id            UUID,
    action              VARCHAR(100) NOT NULL,
    resource_type       VARCHAR(100) NOT NULL,
    resource_id         UUID,
    changes             JSONB,
    ip_address          INET,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_logs_tenant ON audit_logs(tenant_id, created_at);

-- ============================================================
-- 22. ADMINS
-- ============================================================
CREATE TABLE admins (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username            VARCHAR(100) NOT NULL UNIQUE,
    email               VARCHAR(255) NOT NULL UNIQUE,
    password_hash       TEXT NOT NULL,
    role                VARCHAR(50) NOT NULL DEFAULT 'admin' CHECK (role IN ('super_admin', 'admin', 'support')),
    status              VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_login_at       TIMESTAMPTZ
);

CREATE INDEX idx_admins_username ON admins(username);
CREATE INDEX idx_admins_email ON admins(email);

-- ============================================================
-- 23. ADMIN SESSIONS
-- ============================================================
CREATE TABLE admin_sessions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id            UUID NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
    token               TEXT NOT NULL UNIQUE,
    expires_at          TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_admin_sessions_token ON admin_sessions(token);
CREATE INDEX idx_admin_sessions_admin ON admin_sessions(admin_id);
CREATE INDEX idx_admin_sessions_expires ON admin_sessions(expires_at);

-- ============================================================
-- 24. UPDATED_AT TRIGGER FUNCTION
-- ============================================================
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER LANGUAGE plpgsql AS $func$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$func$;
-- +goose StatementEnd

-- Apply updated_at triggers
CREATE TRIGGER update_tenants_updated_at BEFORE UPDATE ON tenants FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_environments_updated_at BEFORE UPDATE ON environments FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_providers_updated_at BEFORE UPDATE ON providers FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_provider_configs_updated_at BEFORE UPDATE ON provider_configurations FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_admins_updated_at BEFORE UPDATE ON admins FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ============================================================
-- 8. ROW LEVEL SECURITY (RLS) SETUP - Optional, for defense-in-depth
-- ============================================================
-- Enable RLS on tenant-scoped tables
ALTER TABLE environments ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_api_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE provider_configurations ENABLE ROW LEVEL SECURITY;

-- Policies will be created when application sets tenant context
-- Example policy (requires SET LOCAL app.current_tenant_id = '...'):
-- CREATE POLICY tenant_isolation ON environments USING (tenant_id = current_setting('app.current_tenant_id')::uuid);

-- +goose Down
-- Drop triggers
DROP TRIGGER IF EXISTS update_tenants_updated_at ON tenants;
DROP TRIGGER IF EXISTS update_environments_updated_at ON environments;
DROP TRIGGER IF EXISTS update_providers_updated_at ON providers;
DROP TRIGGER IF EXISTS update_provider_configs_updated_at ON provider_configurations;
DROP TRIGGER IF EXISTS update_admins_updated_at ON admins;

-- +goose StatementBegin
DROP FUNCTION IF EXISTS update_updated_at_column();
-- +goose StatementEnd

-- Drop tables (reverse order due to FK)
DROP TABLE IF EXISTS admin_sessions;
DROP TABLE IF EXISTS admins;
DROP TRIGGER IF EXISTS update_provider_configs_updated_at ON provider_configurations;

-- +goose StatementBegin
DROP FUNCTION IF EXISTS update_updated_at_column();
-- +goose StatementEnd

-- Drop tables (reverse order due to FK)
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS idempotency_records;
DROP TABLE IF EXISTS outbox_events;
DROP TABLE IF EXISTS webhook_deliveries;
DROP TABLE IF EXISTS webhook_subscriptions;
DROP TABLE IF EXISTS webhook_endpoints;
DROP TABLE IF EXISTS scenario_executions;
DROP TABLE IF EXISTS tenant_scenario_configs;
DROP TABLE IF EXISTS scenario_rules;
DROP TABLE IF EXISTS scenario_versions;
DROP TABLE IF EXISTS scenarios;
DROP TABLE IF EXISTS shipping_shipments;
DROP TABLE IF EXISTS payment_transactions;
DROP TABLE IF EXISTS transaction_events;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS provider_configurations;
DROP TABLE IF EXISTS providers;
DROP TABLE IF EXISTS modules;
DROP TABLE IF EXISTS tenant_api_keys;
DROP TABLE IF EXISTS environments;
DROP TABLE IF EXISTS tenants;

-- Drop extension
DROP EXTENSION IF EXISTS "pgcrypto";