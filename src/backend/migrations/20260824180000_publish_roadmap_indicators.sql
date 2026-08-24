-- +goose Up
DELETE FROM indicator_access_flags
WHERE indicator IN (
    'seasonal_year_end_spike',
    'duplicate_plan_costs',
    'unit_quantity_anomalies',
    'direct_award_concentration',
    'repeated_need',
    'multi_supplier_fragmentation',
    'payment_without_act',
    'shared_supplier_contacts',
    'anomalous_prepayment'
);

-- +goose Down
INSERT INTO indicator_access_flags
    (indicator, enabled, allowed_role_ids, description, updated_at)
VALUES
    ('seasonal_year_end_spike', true, '{2}', 'Seasonal year-end payment spike', NOW()),
    ('duplicate_plan_costs', true, '{2}', 'Duplicate plan costs', NOW()),
    ('unit_quantity_anomalies', true, '{2}', 'Unit quantity anomalies', NOW()),
    ('direct_award_concentration', true, '{2}', 'Direct award concentration', NOW()),
    ('repeated_need', true, '{2}', 'Repeated need', NOW()),
    ('multi_supplier_fragmentation', true, '{2}', 'Multi-supplier fragmentation', NOW()),
    ('payment_without_act', true, '{2}', 'Payment without act', NOW()),
    ('shared_supplier_contacts', true, '{2}', 'Shared supplier contacts', NOW()),
    ('anomalous_prepayment', true, '{2}', 'Anomalous prepayment', NOW())
ON CONFLICT (indicator) DO UPDATE SET
    enabled = EXCLUDED.enabled,
    allowed_role_ids = EXCLUDED.allowed_role_ids,
    description = EXCLUDED.description,
    updated_at = EXCLUDED.updated_at;
