-- +goose Up

INSERT INTO service_config (key, value, value_type, description) VALUES
    ('anomalous_price_percentage_threshold', '15', 'float', 'Percentage threshold for anomalous price detection (deviation from median)')
ON CONFLICT (key) DO NOTHING;

-- +goose Down

DELETE FROM service_config WHERE key = 'anomalous_price_percentage_threshold';
