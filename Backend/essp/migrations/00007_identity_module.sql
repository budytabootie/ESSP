-- +goose Up
-- ESSP Phase 5: Identity Module
-- Adds identity module and mock provider

-- Add identity module
INSERT INTO modules (code, name, description) VALUES
    ('identity', 'Identity', 'Identity verification and related provider simulation')
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description;

-- Add mock identity provider
INSERT INTO providers (module_id, code, name, adapter_type, capabilities) VALUES
    ((SELECT id FROM modules WHERE code = 'identity'), 'mock_identity', 'Mock Identity', 'mock_identity', '{"verify": true, "kyc": true, "document": true, "biometric": true, "webhooks": true}')
ON CONFLICT (module_id, code) DO UPDATE SET
    name = EXCLUDED.name,
    adapter_type = EXCLUDED.adapter_type,
    capabilities = EXCLUDED.capabilities;

-- Identity verifications table for tracking verification records
CREATE TABLE identity_verifications (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id          UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    module_id               UUID NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    provider_id             UUID NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
    verification_id         VARCHAR(100) NOT NULL,
    identity_type           VARCHAR(20) NOT NULL CHECK (identity_type IN ('kyc', 'document', 'biometric')),
    subject_type            VARCHAR(20) NOT NULL CHECK (subject_type IN ('individual', 'business')),
    subject_data            JSONB NOT NULL DEFAULT '{}',
    documents               JSONB NOT NULL DEFAULT '[]',
    biometrics              JSONB NOT NULL DEFAULT '[]',
    status                  VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'manual_review')),
    provider_ref            VARCHAR(255),
    score                   NUMERIC(5,4),
    checks                  JSONB NOT NULL DEFAULT '[]',
    error_message           TEXT,
    metadata                JSONB NOT NULL DEFAULT '{}',
    completed_at            TIMESTAMPTZ,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, environment_id, verification_id)
);

CREATE INDEX idx_identity_verifications_tenant ON identity_verifications(tenant_id);
CREATE INDEX idx_identity_verifications_env ON identity_verifications(environment_id);
CREATE INDEX idx_identity_verifications_status ON identity_verifications(status);
CREATE INDEX idx_identity_verifications_identity_type ON identity_verifications(identity_type);
CREATE INDEX idx_identity_verifications_subject_type ON identity_verifications(subject_type);
CREATE INDEX idx_identity_verifications_created ON identity_verifications(created_at);
CREATE INDEX idx_identity_verifications_verification_id ON identity_verifications(tenant_id, verification_id);

-- Trigger for updated_at
CREATE TRIGGER update_identity_verifications_updated_at BEFORE UPDATE ON identity_verifications FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose Down
DROP TRIGGER IF EXISTS update_identity_verifications_updated_at ON identity_verifications;
DROP TABLE IF EXISTS identity_verifications;

DELETE FROM providers WHERE module_id = (SELECT id FROM modules WHERE code = 'identity') AND code = 'mock_identity';
DELETE FROM modules WHERE code = 'identity';