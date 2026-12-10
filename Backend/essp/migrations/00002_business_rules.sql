-- +goose Up
-- ESSP Phase 2: Business Rules
-- Creates ruleset and domain-specific rule tables for tax, customs, compliance

-- ============================================================
-- 1. RULESETS
-- ============================================================
CREATE TABLE rulesets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code            VARCHAR(50) NOT NULL UNIQUE,
    name            VARCHAR(255) NOT NULL,
    domain          VARCHAR(50) NOT NULL CHECK (domain IN ('tax', 'customs', 'compliance')),
    jurisdiction    VARCHAR(100) NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_rulesets_domain ON rulesets(domain);
CREATE INDEX idx_rulesets_jurisdiction ON rulesets(jurisdiction);

-- ============================================================
-- 2. RULESET VERSIONS
-- ============================================================
CREATE TABLE ruleset_versions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ruleset_id          UUID NOT NULL REFERENCES rulesets(id) ON DELETE CASCADE,
    version             VARCHAR(50) NOT NULL,
    effective_from      TIMESTAMPTZ NOT NULL,
    effective_until     TIMESTAMPTZ,
    rules               JSONB NOT NULL DEFAULT '{}',
    source_reference    TEXT,
    status              VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'retired')),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (ruleset_id, version)
);

CREATE INDEX idx_ruleset_versions_ruleset ON ruleset_versions(ruleset_id);
CREATE INDEX idx_ruleset_versions_effective ON ruleset_versions(effective_from, effective_until);
CREATE INDEX idx_ruleset_versions_status ON ruleset_versions(status);

-- ============================================================
-- 3. TAX RULES
-- ============================================================
CREATE TABLE tax_rules (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ruleset_version_id  UUID NOT NULL REFERENCES ruleset_versions(id) ON DELETE CASCADE,
    country_code        CHAR(2) NOT NULL,
    tax_category        VARCHAR(50) NOT NULL,
    rate                NUMERIC(10,6) NOT NULL,  -- e.g., 0.10 for 10%
    min_amount_minor    BIGINT,
    max_amount_minor    BIGINT,
    is_default          BOOLEAN NOT NULL DEFAULT false,
    metadata            JSONB NOT NULL DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (ruleset_version_id, country_code, tax_category)
);

CREATE INDEX idx_tax_rules_version ON tax_rules(ruleset_version_id);
CREATE INDEX idx_tax_rules_country ON tax_rules(country_code);

-- ============================================================
-- 4. CUSTOMS RULES
-- ============================================================
CREATE TABLE customs_rules (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ruleset_version_id  UUID NOT NULL REFERENCES ruleset_versions(id) ON DELETE CASCADE,
    hs_code_prefix      VARCHAR(10) NOT NULL,  -- e.g., '0101' for live horses
    country_origin      CHAR(2),
    country_dest        CHAR(2) NOT NULL,
    duty_rate           NUMERIC(10,6) NOT NULL DEFAULT 0,  -- e.g., 0.05 for 5%
    tax_rate            NUMERIC(10,6) NOT NULL DEFAULT 0,  -- e.g., 0.10 for 10%
    handling_fee_minor  BIGINT NOT NULL DEFAULT 0,
    unit                VARCHAR(20),  -- 'kg', 'piece', 'liter'
    metadata            JSONB NOT NULL DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (ruleset_version_id, hs_code_prefix, country_origin, country_dest)
);

CREATE INDEX idx_customs_rules_version ON customs_rules(ruleset_version_id);
CREATE INDEX idx_customs_rules_hs_code ON customs_rules(hs_code_prefix);
CREATE INDEX idx_customs_rules_countries ON customs_rules(country_origin, country_dest);

-- ============================================================
-- 5. COMPLIANCE RULES
-- ============================================================
CREATE TABLE compliance_rules (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ruleset_version_id      UUID NOT NULL REFERENCES ruleset_versions(id) ON DELETE CASCADE,
    product_category        VARCHAR(100) NOT NULL,
    country_origin          CHAR(2),
    country_dest            CHAR(2) NOT NULL,
    required_documents      JSONB NOT NULL DEFAULT '[]',  -- array of document names
    restricted_ingredients  JSONB NOT NULL DEFAULT '[]',  -- array of restricted ingredients
    allergen_disclosure     BOOLEAN NOT NULL DEFAULT false,
    risk_level              VARCHAR(20) NOT NULL DEFAULT 'low' CHECK (risk_level IN ('low', 'medium', 'high', 'critical')),
    metadata                JSONB NOT NULL DEFAULT '{}',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (ruleset_version_id, product_category, country_origin, country_dest)
);

CREATE INDEX idx_compliance_rules_version ON compliance_rules(ruleset_version_id);
CREATE INDEX idx_compliance_rules_category ON compliance_rules(product_category);

-- ============================================================
-- 6. ADMIN SESSIONS (for token-based auth)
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

-- +goose Down
DROP TABLE IF EXISTS compliance_rules;
DROP TABLE IF EXISTS customs_rules;
DROP TABLE IF EXISTS tax_rules;
DROP TABLE IF EXISTS ruleset_versions;
DROP TABLE IF EXISTS rulesets;
DROP TABLE IF EXISTS admin_sessions;