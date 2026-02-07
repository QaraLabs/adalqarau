-- +goose Up
-- +goose StatementBegin

-- Historical data collection is complete (13.6M contracts collected).
-- Remove parallel worker entries as they are no longer needed.

DELETE FROM cron_info WHERE entity_type IN (
    'contract_worker_1',
    'contract_worker_2',
    'contract_worker_3',
    'contract_worker_4',
    'contract_worker_5'
);

-- Disable parallel workers config (single worker is now sufficient)
UPDATE service_config SET value = 'false' WHERE key = 'parallel_workers_enabled';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Re-enable parallel workers config
UPDATE service_config SET value = 'true' WHERE key = 'parallel_workers_enabled';

-- Note: Worker positions would need to be re-initialized manually if needed

-- +goose StatementEnd
