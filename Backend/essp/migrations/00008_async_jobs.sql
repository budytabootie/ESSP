-- +goose Up
-- ESSP Phase 6: Async Processing / Worker
-- Adds async jobs table for background job processing

-- Async jobs table for background job queue
CREATE TABLE async_jobs (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type                    VARCHAR(100) NOT NULL,
    payload                 JSONB NOT NULL DEFAULT '{}',
    priority                INTEGER NOT NULL DEFAULT 0,
    retries                 INTEGER NOT NULL DEFAULT 0,
    max_retries             INTEGER NOT NULL DEFAULT 5,
    scheduled_at            TIMESTAMPTZ,
    status                  VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed')),
    worker_id               VARCHAR(100),
    error                   TEXT,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at            TIMESTAMPTZ
);

CREATE INDEX idx_async_jobs_status ON async_jobs(status, scheduled_at);
CREATE INDEX idx_async_jobs_worker ON async_jobs(worker_id, status);
CREATE INDEX idx_async_jobs_type ON async_jobs(type, status);
CREATE INDEX idx_async_jobs_priority ON async_jobs(priority DESC, scheduled_at ASC NULLS FIRST, created_at ASC);

-- Trigger for updated_at
CREATE TRIGGER update_async_jobs_updated_at BEFORE UPDATE ON async_jobs FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Add async configuration to configs (if needed, this is handled in config.yaml)

-- +goose Down
DROP TRIGGER IF EXISTS update_async_jobs_updated_at ON async_jobs;
DROP TABLE IF EXISTS async_jobs;