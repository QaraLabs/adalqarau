-- +goose Up
DELETE FROM indicator_access_flags
WHERE indicator IN (
    'seasonal_year_end_spike',
    'duplicate_plan_costs',
    'unit_quantity_anomalies'
);

-- +goose Down
INSERT INTO indicator_access_flags
    (indicator, enabled, allowed_role_ids, description, updated_at)
VALUES
    ('seasonal_year_end_spike', true, '{2}', 'Seasonal year-end payment spike', NOW()),
    ('duplicate_plan_costs', true, '{2}', 'Duplicate plan costs', NOW()),
    ('unit_quantity_anomalies', true, '{2}', 'Unit quantity anomalies', NOW())
ON CONFLICT (indicator) DO UPDATE SET
    enabled = EXCLUDED.enabled,
    allowed_role_ids = EXCLUDED.allowed_role_ids,
    description = EXCLUDED.description,
    updated_at = EXCLUDED.updated_at;
