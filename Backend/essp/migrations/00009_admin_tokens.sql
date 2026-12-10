-- +goose Up
-- Add token columns to admins table for session management

ALTER TABLE admins ADD COLUMN IF NOT EXISTS token TEXT UNIQUE;
ALTER TABLE admins ADD COLUMN IF NOT EXISTS token_expires_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_admins_token ON admins(token);
CREATE INDEX IF NOT EXISTS idx_admins_token_expires ON admins(token_expires_at);

-- +goose Down
DROP INDEX IF EXISTS idx_admins_token_expires;
DROP INDEX IF EXISTS idx_admins_token;
ALTER TABLE admins DROP COLUMN IF EXISTS token_expires_at;
ALTER TABLE admins DROP COLUMN IF EXISTS token;