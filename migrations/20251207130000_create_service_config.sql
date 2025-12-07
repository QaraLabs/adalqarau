-- +goose Up
CREATE TABLE IF NOT EXISTS service_config (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    value_type TEXT NOT NULL DEFAULT 'string', -- string, int, float, bool
    description TEXT DEFAULT '',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert default business parameters
INSERT INTO service_config (key, value, value_type, description) VALUES
    ('contract_sum_threshold', '10000000', 'float', 'Minimum contract sum threshold for analysis'),
    ('contract_diff_percentage_threshold', '15', 'float', 'Percentage threshold for contract difference detection'),
    ('dumping_percentage_threshold', '30', 'float', 'Percentage threshold for dumping detection'),
    ('minimal_dumping_percentage_threshold', '5', 'float', 'Minimal percentage threshold for dumping detection'),
    ('fetch_contracts_batch_size', '30', 'int', 'Batch size for fetching contracts from API'),
    ('save_contracts_batch_size', '30', 'int', 'Batch size for saving contracts to database')
ON CONFLICT (key) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS service_config;
