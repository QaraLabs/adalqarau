-- +goose Up
INSERT INTO service_config (key, value, value_type, description) VALUES
    ('contract_fragmentation_min_sum', '0', 'float', 'Minimum contract sum for contract fragmentation indicator'),
    ('contract_fragmentation_max_sum', '3000000', 'float', 'Maximum contract sum for contract fragmentation indicator'),
    ('contract_fragmentation_month_range', '3', 'int', 'Month range (months per group) for contract fragmentation indicator')
ON CONFLICT (key) DO NOTHING;

-- +goose Down
DELETE FROM service_config
WHERE key IN (
    'contract_fragmentation_min_sum',
    'contract_fragmentation_max_sum',
    'contract_fragmentation_month_range'
);
