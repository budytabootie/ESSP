-- +goose Up
-- ESSP Phase 4: Notification Module
-- Adds notification module and mock provider

-- Add notification module
INSERT INTO modules (code, name, description) VALUES
    ('notification', 'Notification', 'Email, SMS, push, and webhook notification simulation')
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description;

-- Add mock notification provider
INSERT INTO providers (module_id, code, name, adapter_type, capabilities) VALUES
    ((SELECT id FROM modules WHERE code = 'notification'), 'mock_notification', 'Mock Notification', 'mock_notification', '{"send": true, "templates": true, "status": true, "webhooks": true, "channels": ["email", "sms", "push", "webhook"]}')
ON CONFLICT (module_id, code) DO UPDATE SET
    name = EXCLUDED.name,
    adapter_type = EXCLUDED.adapter_type,
    capabilities = EXCLUDED.capabilities;

-- Notification templates table
CREATE TABLE notification_templates (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id      UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    template_id         VARCHAR(100) NOT NULL,
    name                VARCHAR(255) NOT NULL,
    channel             VARCHAR(20) NOT NULL CHECK (channel IN ('email', 'sms', 'push', 'webhook')),
    subject             TEXT,
    body                TEXT NOT NULL,
    variables           JSONB NOT NULL DEFAULT '[]',
    metadata            JSONB NOT NULL DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, environment_id, template_id)
);

CREATE INDEX idx_notification_templates_tenant ON notification_templates(tenant_id);
CREATE INDEX idx_notification_templates_env ON notification_templates(environment_id);
CREATE INDEX idx_notification_templates_channel ON notification_templates(channel);

-- Notifications table for tracking sent notifications
CREATE TABLE notifications (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    environment_id      UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    module_id           UUID NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    provider_id         UUID NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
    notification_id     VARCHAR(100) NOT NULL,
    channel             VARCHAR(20) NOT NULL CHECK (channel IN ('email', 'sms', 'push', 'webhook')),
    recipient           TEXT NOT NULL,
    subject             TEXT,
    body                TEXT NOT NULL,
    template_id         VARCHAR(100),
    template_data       JSONB NOT NULL DEFAULT '{}',
    status              VARCHAR(20) NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'sent', 'delivered', 'failed', 'bounced')),
    provider_ref        VARCHAR(255),
    provider_status     VARCHAR(100),
    error_message       TEXT,
    metadata            JSONB NOT NULL DEFAULT '{}',
    sent_at             TIMESTAMPTZ,
    delivered_at        TIMESTAMPTZ,
    failed_at           TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_notifications_tenant ON notifications(tenant_id);
CREATE INDEX idx_notifications_env ON notifications(environment_id);
CREATE INDEX idx_notifications_status ON notifications(status);
CREATE INDEX idx_notifications_channel ON notifications(channel);
CREATE INDEX idx_notifications_recipient ON notifications(recipient);
CREATE INDEX idx_notifications_created ON notifications(created_at);
CREATE INDEX idx_notifications_notification_id ON notifications(tenant_id, notification_id);

-- Trigger for updated_at
CREATE TRIGGER update_notification_templates_updated_at BEFORE UPDATE ON notification_templates FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_notifications_updated_at BEFORE UPDATE ON notifications FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose Down
DROP TRIGGER IF EXISTS update_notifications_updated_at ON notifications;
DROP TRIGGER IF EXISTS update_notification_templates_updated_at ON notification_templates;
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS notification_templates;

DELETE FROM providers WHERE module_id = (SELECT id FROM modules WHERE code = 'notification') AND code = 'mock_notification';
DELETE FROM modules WHERE code = 'notification';