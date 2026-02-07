-- +goose Up
-- Add new business config values for indicator thresholds.
-- indicator_sum_threshold: Minimum contract sum for indicators (contract_diff, problematic, dumping, minimal_dumping).
-- anomalous_price_min_price: Minimum item price for anomalous prices indicator.

INSERT INTO service_config (key, value)
VALUES
    ('indicator_sum_threshold', '10000000'),
    ('anomalous_price_min_price', '100000')
ON CONFLICT (key) DO NOTHING;

-- +goose Down
DELETE FROM service_config WHERE key IN ('indicator_sum_threshold', 'anomalous_price_min_price');
