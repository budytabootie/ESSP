-- +goose Up
-- ESSP Phase 3: Currency Module
-- Adds currency module and mock provider

-- Add currency module
INSERT INTO modules (code, name, description) VALUES
    ('currency', 'Currency', 'Currency conversion and exchange-rate simulation')
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description;

-- Add mock currency provider
INSERT INTO providers (module_id, code, name, adapter_type, capabilities) VALUES
    ((SELECT id FROM modules WHERE code = 'currency'), 'mock_currency', 'Mock Currency', 'mock_currency', '{"convert": true, "rates": true, "simulate": true, "webhooks": true}')
ON CONFLICT (module_id, code) DO UPDATE SET
    name = EXCLUDED.name,
    adapter_type = EXCLUDED.adapter_type,
    capabilities = EXCLUDED.capabilities;

-- Currency exchange rates table for simulated rate storage
CREATE TABLE currency_rates (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id      UUID REFERENCES environments(id) ON DELETE CASCADE,
    from_currency       CHAR(3) NOT NULL,
    to_currency         CHAR(3) NOT NULL,
    rate                NUMERIC(20,10) NOT NULL,
    source              VARCHAR(50) NOT NULL DEFAULT 'simulated',
    valid_from          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    valid_until         TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, environment_id, from_currency, to_currency, valid_from)
);

CREATE INDEX idx_currency_rates_tenant ON currency_rates(tenant_id);
CREATE INDEX idx_currency_rates_env ON currency_rates(environment_id);
CREATE INDEX idx_currency_rates_currencies ON currency_rates(from_currency, to_currency);
CREATE INDEX idx_currency_rates_validity ON currency_rates(valid_from, valid_until);

-- Currency simulations table for temporary rate overrides
CREATE TABLE currency_simulations (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id      UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    from_currency       CHAR(3) NOT NULL,
    to_currency         CHAR(3) NOT NULL,
    rate                NUMERIC(20,10) NOT NULL,
    expires_at          TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, environment_id, from_currency, to_currency, expires_at)
);

CREATE INDEX idx_currency_simulations_tenant ON currency_simulations(tenant_id);
CREATE INDEX idx_currency_simulations_env ON currency_simulations(environment_id);
CREATE INDEX idx_currency_simulations_expires ON currency_simulations(expires_at);
CREATE INDEX idx_currency_simulations_currencies ON currency_simulations(from_currency, to_currency);

-- +goose Down
DROP TABLE IF EXISTS currency_simulations;
DROP TABLE IF EXISTS currency_rates;

DELETE FROM providers WHERE module_id = (SELECT id FROM modules WHERE code = 'currency') AND code = 'mock_currency';
DELETE FROM modules WHERE code = 'currency';