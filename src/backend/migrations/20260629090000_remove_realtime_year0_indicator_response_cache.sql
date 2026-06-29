-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '5min';

DROP TABLE IF EXISTS indicator_recompute_tasks;
DROP TABLE IF EXISTS analytics_refresh_log;

DELETE FROM service_config
WHERE key IN (
    'contract_sync_indicator_recompute_enabled',
    'contract_sync_analytics_refresh_enabled'
);

CREATE TABLE IF NOT EXISTS indicator_response_cache (
    cache_key TEXT PRIMARY KEY,
    indicator TEXT NOT NULL,
    endpoint TEXT NOT NULL,
    request_hash TEXT NOT NULL,
    request JSONB NOT NULL,
    response JSONB NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_indicator_response_cache_indicator
    ON indicator_response_cache (indicator);
CREATE INDEX IF NOT EXISTS idx_indicator_response_cache_expires_at
    ON indicator_response_cache (expires_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_indicator_response_cache_indicator_endpoint_request_hash
    ON indicator_response_cache (indicator, endpoint, request_hash);

DELETE FROM partnerships.partnership_intensity_years WHERE year = 0;
DELETE FROM partnerships.joint_bidders_2_years WHERE year = 0;
DELETE FROM partnerships.joint_bidders_3_years WHERE year = 0;
DELETE FROM analytics_indicators_by_year WHERE fin_year = 0;

-- +goose Down
DROP TABLE IF EXISTS indicator_response_cache;
