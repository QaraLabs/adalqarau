-- +goose Up
SET LOCAL statement_timeout = '45min';

CREATE MATERIALIZED VIEW analytics_company_regional_signals AS
SELECT DISTINCT role.bin, 'contract_sum_increase'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM indicators.contract_sum_increase s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'partnership_intensity'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM partnerships.partnership_intensity_years s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'accelerated_payments'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM indicators.accelerated_payments s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'super_dumping'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM indicators.super_dumping s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'minimal_dumping'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM indicators.minimal_dumping s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'joint_bidders_pairs'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM partnerships.joint_bidders_2_active s

CROSS JOIN LATERAL unnest(ARRAY[s.participant_bin_1,s.participant_bin_2]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'joint_bidders_triples'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM partnerships.joint_bidders_3_active s

CROSS JOIN LATERAL unnest(ARRAY[s.participant_bin_1,s.participant_bin_2,s.participant_bin_3]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'anomalous_prices'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM indicators.anomalous_prices s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'contract_fragmentation'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM indicators.contract_fragmentation s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'seasonal_year_end_spike'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM indicators.seasonal_year_end_spike s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'duplicate_plan_costs'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM indicators.duplicate_plan_costs s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'unit_quantity_anomalies'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM indicators.unit_quantity_anomalies s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'direct_award_concentration'::text AS indicator, s.id AS signal_id, s.fin_year AS year, c.region_id AS region_id
FROM indicators.direct_award_concentration s
JOIN contracts c ON c.id = ANY(s.contract_ids)
CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'repeated_need'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM indicators.repeated_need s
LEFT JOIN contracts c ON c.id = ANY(s.contract_ids) AND c.id = c.root_id AND c.parent_id = 0
CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,c.customer_bin,c.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'multi_supplier_fragmentation'::text AS indicator, s.id AS signal_id, s.year AS year, s.region_id AS region_id
FROM indicators.multi_supplier_fragmentation s
LEFT JOIN contracts c ON c.id = ANY(s.contract_ids) AND c.id = c.root_id AND c.parent_id = 0
CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,c.customer_bin,c.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'payment_without_act'::text AS indicator, s.id AS signal_id, s.fin_year AS year, s.region_id AS region_id
FROM indicators.payment_without_act s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'shared_supplier_contacts'::text AS indicator, s.id AS signal_id, d.year AS year, d.region_id AS region_id
FROM indicators.shared_supplier_contacts s
JOIN indicators.shared_supplier_contact_dimensions d ON d.signal_id = s.id
CROSS JOIN LATERAL unnest(ARRAY[s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> ''
UNION ALL
SELECT DISTINCT role.bin, 'anomalous_prepayment'::text AS indicator, s.id AS signal_id, s.fin_year AS year, s.region_id AS region_id
FROM indicators.anomalous_prepayment s

CROSS JOIN LATERAL unnest(ARRAY[s.customer_bin,s.supplier_bin]) role(bin)
WHERE NOT s.hidden AND role.bin IS NOT NULL AND role.bin <> '';
CREATE UNIQUE INDEX analytics_company_regional_signals_key ON analytics_company_regional_signals (bin, indicator, signal_id, year, region_id);
CREATE INDEX analytics_company_regional_signals_scope ON analytics_company_regional_signals (region_id, bin);
CREATE MATERIALIZED VIEW analytics_company_regional_risk AS
SELECT role.bin, c.fin_year AS year, c.region_id,
    SUM(s.score)::bigint AS score_sum, COUNT(*)::bigint AS score_count, MAX(s.score)::int AS score_max,
    COUNT(DISTINCT s.contract_id)::int AS contracts_count,
    COUNT(*) FILTER (WHERE s.score >= 66)::int AS high_count,
    COUNT(*) FILTER (WHERE s.score >= 31 AND s.score < 66)::int AS medium_count,
    COUNT(*) FILTER (WHERE s.score < 31)::int AS low_count
FROM suspicious_contract_scores s JOIN contracts c ON c.id = s.contract_id
CROSS JOIN LATERAL (SELECT DISTINCT bin FROM unnest(ARRAY[c.customer_bin,c.supplier_bin]) r(bin) WHERE bin <> '') role
GROUP BY role.bin,c.fin_year,c.region_id;
CREATE UNIQUE INDEX analytics_company_regional_risk_key ON analytics_company_regional_risk (bin, year, region_id);
CREATE INDEX analytics_company_regional_risk_scope ON analytics_company_regional_risk (region_id, bin);
CREATE MATERIALIZED VIEW analytics_company_regional_risk_history AS
SELECT role.bin, c.fin_year AS year, c.region_id, DATE_TRUNC('month',s.calculated_at)::date AS period,
    SUM(s.score)::bigint AS score_sum, COUNT(*)::bigint AS score_count, MAX(s.score)::int AS score_max,
    COUNT(DISTINCT s.contract_id)::int AS contracts_count,
    COUNT(*) FILTER (WHERE s.score >= 66)::int AS high_count,
    COUNT(*) FILTER (WHERE s.score >= 31 AND s.score < 66)::int AS medium_count,
    COUNT(*) FILTER (WHERE s.score < 31)::int AS low_count
FROM suspicious_contract_score_history s JOIN contracts c ON c.id = s.contract_id
CROSS JOIN LATERAL (SELECT DISTINCT bin FROM unnest(ARRAY[c.customer_bin,c.supplier_bin]) r(bin) WHERE bin <> '') role
GROUP BY role.bin,c.fin_year,c.region_id, DATE_TRUNC('month',s.calculated_at);
CREATE UNIQUE INDEX analytics_company_regional_risk_history_key ON analytics_company_regional_risk_history (bin, year, region_id, period);
CREATE INDEX analytics_company_regional_risk_history_scope ON analytics_company_regional_risk_history (region_id, bin);

-- Earlier documents may contain evidence outside their recorded scope.
UPDATE company_reports SET is_deleted = true WHERE NOT is_deleted;

-- +goose Down
DROP MATERIALIZED VIEW IF EXISTS analytics_company_regional_risk_history;
DROP MATERIALIZED VIEW IF EXISTS analytics_company_regional_risk;
DROP MATERIALIZED VIEW IF EXISTS analytics_company_regional_signals;
