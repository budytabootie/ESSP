-- +goose Up
-- Fix currency_simulations unique constraint to not include expires_at
-- This allows upsert to update existing simulation for same currency pair with different expiry

-- Drop the old unique constraint
ALTER TABLE currency_simulations DROP CONSTRAINT IF EXISTS currency_simulations_tenant_id_environment_id_from_currency_to_currency_expires_at_key;

-- Add new unique constraint without expires_at
ALTER TABLE currency_simulations ADD CONSTRAINT currency_simulations_unique_pair
    UNIQUE (tenant_id, environment_id, from_currency, to_currency);

-- +goose Down
ALTER TABLE currency_simulations DROP CONSTRAINT IF EXISTS currency_simulations_unique_pair;
ALTER TABLE currency_simulations ADD CONSTRAINT currency_simulations_tenant_id_environment_id_from_currency_to_currency_expires_at_key
    UNIQUE (tenant_id, environment_id, from_currency, to_currency, expires_at);