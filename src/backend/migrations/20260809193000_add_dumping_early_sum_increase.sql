-- +goose Up
UPDATE service_config
SET value = '20', updated_at = NOW()
WHERE key = 'dumping_percentage_threshold';

INSERT INTO indicator_weights (
    indicator_id,
    base_weight,
    learned_weight,
    previous_learned_weight,
    feedback_count,
    precision,
    phase,
    updated_at
)
SELECT
    'dumping_early_sum_increase',
    base_weight,
    learned_weight,
    previous_learned_weight,
    feedback_count,
    precision,
    phase,
    NOW()
FROM indicator_weights
WHERE indicator_id = 'historical_issues'
ON CONFLICT (indicator_id) DO NOTHING;

DELETE FROM indicator_weights
WHERE indicator_id = 'historical_issues';

-- +goose Down
UPDATE service_config
SET value = '30', updated_at = NOW()
WHERE key = 'dumping_percentage_threshold';

INSERT INTO indicator_weights (
    indicator_id,
    base_weight,
    learned_weight,
    previous_learned_weight,
    feedback_count,
    precision,
    phase,
    updated_at
)
SELECT
    'historical_issues',
    base_weight,
    learned_weight,
    previous_learned_weight,
    feedback_count,
    precision,
    phase,
    NOW()
FROM indicator_weights
WHERE indicator_id = 'dumping_early_sum_increase'
ON CONFLICT (indicator_id) DO NOTHING;

DELETE FROM indicator_weights
WHERE indicator_id = 'dumping_early_sum_increase';
