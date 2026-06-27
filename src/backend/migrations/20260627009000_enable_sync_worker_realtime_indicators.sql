-- +goose Up
INSERT INTO service_config (key, value, value_type, description)
VALUES
    ('contract_sync_indicator_recompute_enabled', 'true', 'bool', 'Enable indicator recompute tasks in the sync worker'),
    ('contract_sync_analytics_refresh_enabled', 'true', 'bool', 'Enable analytics aggregate refreshes in the sync worker')
ON CONFLICT (key) DO UPDATE
SET value = EXCLUDED.value,
    value_type = EXCLUDED.value_type,
    description = EXCLUDED.description,
    updated_at = NOW();

-- +goose Down
UPDATE service_config
SET value = 'false',
    updated_at = NOW()
WHERE key IN (
    'contract_sync_indicator_recompute_enabled',
    'contract_sync_analytics_refresh_enabled'
);
