-- +goose Up
-- ESSP Phase 8: Outbox environment scoping
-- Adds environment_id to outbox_events so dispatched webhook events can be
-- matched against endpoint subscriptions for the correct environment.

ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS environment_id UUID REFERENCES environments(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_outbox_events_env ON outbox_events(environment_id, processed_at);

-- +goose Down
DROP INDEX IF EXISTS idx_outbox_events_env;
ALTER TABLE outbox_events DROP COLUMN IF EXISTS environment_id;
