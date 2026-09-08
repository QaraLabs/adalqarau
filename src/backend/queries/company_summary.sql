-- name: ListCompanyStandaloneYearlyCounts :many
-- Read the published company projection instead of expanding nationwide
-- contract evidence on each company request. Contacts remain an all-years signal.
SELECT indicator,
    CASE WHEN indicator = 'shared_supplier_contacts' THEN 0 ELSE year END::int AS year,
    COUNT(DISTINCT signal_id)::int AS count
FROM analytics_company_regional_signals
WHERE bin = sqlc.arg(bin)::text
    AND indicator IN (
        'seasonal_year_end_spike', 'duplicate_plan_costs', 'unit_quantity_anomalies',
        'direct_award_concentration', 'repeated_need', 'multi_supplier_fragmentation',
        'payment_without_act', 'shared_supplier_contacts', 'anomalous_prepayment'
    )
GROUP BY indicator, CASE WHEN indicator = 'shared_supplier_contacts' THEN 0 ELSE year END;
