-- +goose Up

INSERT INTO service_config (key, value, value_type, description) VALUES
    ('frequent_cobidders_threshold', '70', 'float', 'Percentage threshold for frequent co-bidders detection'),
    ('customer_supplier_pairs_threshold', '0.7', 'float', 'Percentage threshold (0-1) for customer-supplier pairs visibility'),
    ('customer_supplier_pairs_min_count', '5', 'int', 'Minimum contract count for customer-supplier pairs visibility'),
    ('problematic_contracts_payment_days', '5', 'int', 'Maximum days between contract creation and first payment for problematic contracts'),
    ('frequent_cobidders_years_lookback', '2', 'int', 'Number of years to look back for frequent co-bidders analysis')
ON CONFLICT (key) DO NOTHING;

-- +goose Down

DELETE FROM service_config WHERE key IN (
    'frequent_cobidders_threshold',
    'customer_supplier_pairs_threshold',
    'customer_supplier_pairs_min_count',
    'problematic_contracts_payment_days',
    'frequent_cobidders_years_lookback'
);
