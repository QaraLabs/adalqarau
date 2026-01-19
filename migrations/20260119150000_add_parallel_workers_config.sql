-- +goose Up
-- +goose StatementBegin

-- Enable parallel workers config
INSERT INTO service_config (key, value, value_type, description) VALUES
('parallel_workers_enabled', 'true', 'bool', 'Enable parallel contract sync workers')
ON CONFLICT (key) DO UPDATE SET value = 'true';

-- Initialize worker starting points in cron_info
INSERT INTO cron_info (entity_type, last_processed_id) VALUES
('contract_worker_1', 24000000),
('contract_worker_2', 20000000),
('contract_worker_3', 16000000),
('contract_worker_4', 8000000),
('contract_worker_5', 4000000)
ON CONFLICT (entity_type) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DELETE FROM service_config WHERE key = 'parallel_workers_enabled';

DELETE FROM cron_info WHERE entity_type IN (
    'contract_worker_1',
    'contract_worker_2',
    'contract_worker_3',
    'contract_worker_4',
    'contract_worker_5'
);

-- +goose StatementEnd
