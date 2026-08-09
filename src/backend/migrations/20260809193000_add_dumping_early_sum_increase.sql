-- +goose Up
UPDATE service_config
SET value = '20', updated_at = NOW()
WHERE key = 'dumping_percentage_threshold';

UPDATE indicator_weights
SET indicator_id = 'dumping_early_sum_increase', updated_at = NOW()
WHERE indicator_id = 'historical_issues';

-- +goose Down
UPDATE service_config
SET value = '30', updated_at = NOW()
WHERE key = 'dumping_percentage_threshold';

UPDATE indicator_weights
SET indicator_id = 'historical_issues', updated_at = NOW()
WHERE indicator_id = 'dumping_early_sum_increase';
