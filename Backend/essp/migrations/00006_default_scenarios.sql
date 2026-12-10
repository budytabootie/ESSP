-- +goose Up
-- Add default scenarios for currency, notification, and identity modules

-- Get module IDs
-- Note: Using DO block for conditional inserts

-- +goose StatementBegin
DO $$
DECLARE
    currency_module_id UUID;
    notification_module_id UUID;
    identity_module_id UUID;
    currency_scenario_id UUID;
    notification_scenario_id UUID;
    identity_scenario_id UUID;
    currency_version_id UUID;
    notification_version_id UUID;
    identity_version_id UUID;
BEGIN
    -- Get module IDs
    SELECT id INTO currency_module_id FROM modules WHERE code = 'currency';
    SELECT id INTO notification_module_id FROM modules WHERE code = 'notification';
    SELECT id INTO identity_module_id FROM modules WHERE code = 'identity';

    -- Create currency standard scenario
    IF currency_module_id IS NOT NULL THEN
        INSERT INTO scenarios (tenant_id, module_id, code, name, description, scope, status)
        VALUES (NULL, currency_module_id, 'currency.standard', 'Currency Standard', 'Standard currency conversion simulation', 'system', 'active')
        ON CONFLICT (tenant_id, module_id, code) DO UPDATE SET name = EXCLUDED.name
        RETURNING id INTO currency_scenario_id;

        -- If conflict occurred, get existing ID
        IF currency_scenario_id IS NULL THEN
            SELECT id INTO currency_scenario_id FROM scenarios WHERE tenant_id IS NULL AND module_id = currency_module_id AND code = 'currency.standard';
        END IF;

        -- Create published version
        IF currency_scenario_id IS NOT NULL THEN
            INSERT INTO scenario_versions (scenario_id, version, status, definition, published_at)
            VALUES (currency_scenario_id, 1, 'published', '{"rate_source": "simulated", "fee_rate": 0.005}', NOW())
            ON CONFLICT (scenario_id, version) DO NOTHING;
        END IF;
    END IF;

    -- Create notification standard scenario
    IF notification_module_id IS NOT NULL THEN
        INSERT INTO scenarios (tenant_id, module_id, code, name, description, scope, status)
        VALUES (NULL, notification_module_id, 'notification.standard', 'Notification Standard', 'Standard notification delivery simulation', 'system', 'active')
        ON CONFLICT (tenant_id, module_id, code) DO UPDATE SET name = EXCLUDED.name
        RETURNING id INTO notification_scenario_id;

        -- If conflict occurred, get existing ID
        IF notification_scenario_id IS NULL THEN
            SELECT id INTO notification_scenario_id FROM scenarios WHERE tenant_id IS NULL AND module_id = notification_module_id AND code = 'notification.standard';
        END IF;

        -- Create published version
        IF notification_scenario_id IS NOT NULL THEN
            INSERT INTO scenario_versions (scenario_id, version, status, definition, published_at)
            VALUES (notification_scenario_id, 1, 'published', '{"delivery": "sent", "failure_rate": 0.0}', NOW())
            ON CONFLICT (scenario_id, version) DO NOTHING;
        END IF;
    END IF;

    -- Create identity standard scenario
    IF identity_module_id IS NOT NULL THEN
        INSERT INTO scenarios (tenant_id, module_id, code, name, description, scope, status)
        VALUES (NULL, identity_module_id, 'identity.standard', 'Identity Standard', 'Standard identity verification simulation', 'system', 'active')
        ON CONFLICT (tenant_id, module_id, code) DO UPDATE SET name = EXCLUDED.name
        RETURNING id INTO identity_scenario_id;

        -- If conflict occurred, get existing ID
        IF identity_scenario_id IS NULL THEN
            SELECT id INTO identity_scenario_id FROM scenarios WHERE tenant_id IS NULL AND module_id = identity_module_id AND code = 'identity.standard';
        END IF;

        -- Create published version
        IF identity_scenario_id IS NOT NULL THEN
            INSERT INTO scenario_versions (scenario_id, version, status, definition, published_at)
            VALUES (identity_scenario_id, 1, 'published', '{"verification": "approved", "score": 0.95, "checks": ["document", "biometric", "database", "kyc"]}', NOW())
            ON CONFLICT (scenario_id, version) DO NOTHING;
        END IF;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DELETE FROM scenario_versions WHERE scenario_id IN (SELECT id FROM scenarios WHERE code IN ('currency.standard', 'notification.standard', 'identity.standard'));
DELETE FROM scenarios WHERE code IN ('currency.standard', 'notification.standard', 'identity.standard');