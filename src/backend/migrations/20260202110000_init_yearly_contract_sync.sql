-- +goose Up
INSERT INTO cron_info (entity_type, last_sync_time) VALUES
('contract_2016', '2016-01-01'),
('contract_2017', '2017-01-01'),
('contract_2018', '2018-01-01'),
('contract_2019', '2019-01-01'),
('contract_2020', '2020-01-01'),
('contract_2021', '2021-01-01'),
('contract_2022', '2022-01-01'),
('contract_2023', '2023-01-01'),
('contract_2024', '2024-01-01'),
('contract_2025', '2025-01-01'),
('contract_2026', '2026-01-01')
ON CONFLICT (entity_type) DO NOTHING;

-- +goose Down
DELETE FROM cron_info WHERE entity_type LIKE 'contract_%' AND entity_type != 'contract';
