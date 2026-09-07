-- name: GetCompanyIndicatorSuperDumpingAppearances :many
SELECT
	dc.id,
	COALESCE(dc.dumping_percentage, 0)::double precision AS dumping_percentage,
	COALESCE(dc.total_planned_sum, 0)::double precision AS total_planned_sum,
	COALESCE(dc.total_contract_sum, 0)::double precision AS total_contract_sum,
	dc.fakt_trade_name,
	dc.customer_bin,
	dc.supplier_bin,
	dc.year,
	COALESCE(c.crdate::text, '') AS created_at
FROM indicators.super_dumping dc
LEFT JOIN contracts c ON dc.id = c.id
WHERE dc.hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR dc.region_id = ANY(sqlc.arg(region_ids)::int[]))
	AND (dc.customer_bin = sqlc.arg(bin)::text OR dc.supplier_bin = sqlc.arg(bin)::text)
	AND (sqlc.arg(year)::int = 0 OR dc.year = sqlc.arg(year)::int)
ORDER BY dc.year DESC, dc.id
LIMIT NULLIF(sqlc.arg(limit_count)::bigint, 0)
OFFSET sqlc.arg(offset_count)::bigint;

-- name: GetCompanyIndicatorMinimalDumpingAppearances :many
SELECT
	mdc.id,
	COALESCE(mdc.dumping_percentage, 0)::double precision AS dumping_percentage,
	COALESCE(mdc.total_planned_sum, 0)::double precision AS total_planned_sum,
	COALESCE(mdc.total_contract_sum, 0)::double precision AS total_contract_sum,
	mdc.fakt_trade_name,
	mdc.customer_bin,
	mdc.supplier_bin,
	mdc.year,
	COALESCE(c.crdate::text, '') AS created_at
FROM indicators.minimal_dumping mdc
LEFT JOIN contracts c ON mdc.id = c.id
WHERE mdc.hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR mdc.region_id = ANY(sqlc.arg(region_ids)::int[]))
	AND (mdc.customer_bin = sqlc.arg(bin)::text OR mdc.supplier_bin = sqlc.arg(bin)::text)
	AND (sqlc.arg(year)::int = 0 OR mdc.year = sqlc.arg(year)::int)
ORDER BY mdc.year DESC, mdc.id
LIMIT NULLIF(sqlc.arg(limit_count)::bigint, 0)
OFFSET sqlc.arg(offset_count)::bigint;

-- name: GetCompanyIndicatorContractDiffAppearances :many
SELECT
	cd.id,
	COALESCE(cd.contract_sum_diff_percent, 0)::double precision AS contract_sum_diff_percent,
	cd.contract_count,
	cd.fakt_trade_name,
	cd.customer_bin,
	cd.supplier_bin,
	cd.year,
	COALESCE(c.crdate::text, '') AS created_at
FROM indicators.contract_sum_increase cd
LEFT JOIN contracts c ON cd.id = c.id
WHERE cd.hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR cd.region_id = ANY(sqlc.arg(region_ids)::int[]))
	AND (cd.customer_bin = sqlc.arg(bin)::text OR cd.supplier_bin = sqlc.arg(bin)::text)
	AND (sqlc.arg(year)::int = 0 OR cd.year = sqlc.arg(year)::int)
ORDER BY cd.year DESC, cd.id
LIMIT NULLIF(sqlc.arg(limit_count)::bigint, 0)
OFFSET sqlc.arg(offset_count)::bigint;

-- name: GetCompanyIndicatorContractFragmentationAppearances :many
SELECT
	cf.id,
	cf.ref_enstru_code,
	cf.fakt_trade_name,
	cf.month_start,
	cf.month_end,
	cf.total_sum::double precision AS total_sum,
	cf.avg_month_sum::double precision AS avg_month_sum,
	cf.months_count,
	cf.contract_count,
	cf.customer_bin,
	cf.supplier_bin,
	cf.year,
	COALESCE(cf.calculated_at::text, '') AS calculated_at
FROM indicators.contract_fragmentation cf
WHERE cf.hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR cf.region_id = ANY(sqlc.arg(region_ids)::int[]))
	AND (cf.customer_bin = sqlc.arg(bin)::text OR cf.supplier_bin = sqlc.arg(bin)::text)
	AND (sqlc.arg(year)::int = 0 OR cf.year = sqlc.arg(year)::int)
ORDER BY cf.year DESC, cf.id
LIMIT NULLIF(sqlc.arg(limit_count)::bigint, 0)
OFFSET sqlc.arg(offset_count)::bigint;

-- name: GetCompanyIndicatorPartnershipIntensityAppearances :many
SELECT
	csp.id,
	COALESCE(csp.count, 0)::int AS count,
	COALESCE(csp.customer_percentage, 0)::double precision AS customer_percentage,
	COALESCE(csp.supplier_percentage, 0)::double precision AS supplier_percentage,
	csp.customer_bin,
	csp.supplier_bin,
	csp.year,
	''::text AS created_at
FROM partnerships.partnership_intensity_years csp
WHERE csp.hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR csp.region_id = ANY(sqlc.arg(region_ids)::int[]))
	AND (csp.customer_bin = sqlc.arg(bin)::text OR csp.supplier_bin = sqlc.arg(bin)::text)
	AND csp.year > 0
	AND (sqlc.arg(year)::int = 0 OR csp.year = sqlc.arg(year)::int)
ORDER BY csp.year DESC, csp.id
LIMIT NULLIF(sqlc.arg(limit_count)::bigint, 0)
OFFSET sqlc.arg(offset_count)::bigint;

-- name: GetCompanyIndicatorAcceleratedPaymentsAppearances :many
SELECT
	pc.id,
	pc.contract_number_sys,
	COALESCE(pc.crdate::text, '') AS crdate,
	COALESCE(pc.pay_date::text, '') AS pay_date,
	COALESCE(pc.pay_sum, 0)::double precision AS pay_sum,
	COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types,
	pc.fakt_trade_name,
	pc.customer_bin,
	pc.supplier_bin,
	pc.year,
	''::text AS created_at
FROM indicators.accelerated_payments pc
WHERE pc.hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR pc.region_id = ANY(sqlc.arg(region_ids)::int[]))
	AND (pc.customer_bin = sqlc.arg(bin)::text OR pc.supplier_bin = sqlc.arg(bin)::text)
	AND (sqlc.arg(year)::int = 0 OR pc.year = sqlc.arg(year)::int)
ORDER BY pc.year DESC, pc.id
LIMIT NULLIF(sqlc.arg(limit_count)::bigint, 0)
OFFSET sqlc.arg(offset_count)::bigint;

-- name: GetCompanyIndicatorJointBidderPairsAppearances :many
SELECT
	fc.id,
	fc.participant_bin_1,
	fc.participant_bin_2,
	fc.joint_tender_count,
	fc.participant_1_total,
	fc.participant_2_total,
	fc.participant_1_percentage::double precision AS participant_1_percentage,
	fc.participant_2_percentage::double precision AS participant_2_percentage,
	fc.max_percentage::double precision AS max_percentage,
	fc.year,
	COALESCE(fc.created_at::text, '') AS created_at
FROM partnerships.joint_bidders_2_active fc
WHERE fc.hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR fc.region_id = ANY(sqlc.arg(region_ids)::int[]))
	AND (fc.participant_bin_1 = sqlc.arg(bin)::text OR fc.participant_bin_2 = sqlc.arg(bin)::text)
	AND fc.year > 0
	AND (sqlc.arg(year)::int = 0 OR fc.year = sqlc.arg(year)::int)
ORDER BY fc.year DESC, fc.id
LIMIT NULLIF(sqlc.arg(limit_count)::bigint, 0)
OFFSET sqlc.arg(offset_count)::bigint;

-- name: GetCompanyIndicatorJointBidderTriplesAppearances :many
SELECT
	fc.id,
	fc.participant_bin_1,
	fc.participant_bin_2,
	fc.participant_bin_3,
	fc.joint_tender_count,
	fc.participant_1_total,
	fc.participant_2_total,
	fc.participant_3_total,
	fc.participant_1_percentage::double precision AS participant_1_percentage,
	fc.participant_2_percentage::double precision AS participant_2_percentage,
	fc.participant_3_percentage::double precision AS participant_3_percentage,
	fc.max_percentage::double precision AS max_percentage,
	fc.year,
	COALESCE(fc.created_at::text, '') AS created_at
FROM partnerships.joint_bidders_3_active fc
WHERE fc.hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR fc.region_id = ANY(sqlc.arg(region_ids)::int[]))
	AND (
		fc.participant_bin_1 = sqlc.arg(bin)::text
		OR fc.participant_bin_2 = sqlc.arg(bin)::text
		OR fc.participant_bin_3 = sqlc.arg(bin)::text
	)
	AND fc.year > 0
	AND (sqlc.arg(year)::int = 0 OR fc.year = sqlc.arg(year)::int)
ORDER BY fc.year DESC, fc.id
LIMIT NULLIF(sqlc.arg(limit_count)::bigint, 0)
OFFSET sqlc.arg(offset_count)::bigint;

-- name: GetCompanyIndicatorAnomalousPricesAppearances :many
SELECT
	ap.id,
	ap.contract_id,
	ap.ref_enstru_code,
	ap.actual_price::double precision AS actual_price,
	ap.enstru_deviation_pct,
	ap.goszakup_deviation_pct,
	ap.customer_bin,
	ap.supplier_bin,
	ap.year,
	''::text AS created_at
FROM indicators.anomalous_prices ap
WHERE ap.hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR ap.region_id = ANY(sqlc.arg(region_ids)::int[]))
	AND (ap.customer_bin = sqlc.arg(bin)::text OR ap.supplier_bin = sqlc.arg(bin)::text)
	AND (sqlc.arg(year)::int = 0 OR ap.year = sqlc.arg(year)::int)
ORDER BY ap.year DESC, ap.id
LIMIT NULLIF(sqlc.arg(limit_count)::bigint, 0)
OFFSET sqlc.arg(offset_count)::bigint;

-- name: GetCompanyIndicatorAggregateCounts :one
SELECT
	contract_sum_increase,
	partnership_intensity,
	accelerated_payments,
	super_dumping,
	minimal_dumping,
	joint_bidders,
	joint_bidders_pairs,
	joint_bidders_triples,
	anomalous_prices,
	contract_fragmentation,
	seasonal_year_end_spike,
	duplicate_plan_costs,
	unit_quantity_anomalies,
	direct_award_concentration,
	repeated_need,
	multi_supplier_fragmentation,
	payment_without_act,
	shared_supplier_contacts,
	anomalous_prepayment,
	total_count
FROM analytics_company_indicator_counts
WHERE bin = sqlc.arg(bin)::text;

-- name: ListCompanyIndicatorYearlyCounts :many
SELECT
	year,
	contract_sum_increase,
	partnership_intensity,
	accelerated_payments,
	super_dumping,
	minimal_dumping,
	joint_bidders,
	joint_bidders_pairs,
	joint_bidders_triples,
	anomalous_prices,
	contract_fragmentation,
	total_count
FROM analytics_company_indicator_yearly_counts
WHERE bin = sqlc.arg(bin)::text
ORDER BY year DESC;

-- name: ListCompanyFilterYears :many
SELECT DISTINCT year
FROM analytics_company_indicator_yearly_counts
ORDER BY year DESC;

-- name: GetLastCompanyIndicatorsUpdatedAt :one
SELECT updated_at
FROM analytics_company_indicator_counts
WHERE updated_at IS NOT NULL
ORDER BY updated_at DESC
LIMIT 1;

-- name: GetDailyCompanyReport :one
SELECT bucket, object_key, created_at, expires_at
FROM company_reports
WHERE bin = sqlc.arg(bin)::text
	AND report_date = sqlc.arg(report_date)::date
	AND regions_scope = sqlc.arg(regions_scope)::text
	AND indicators_scope = sqlc.arg(indicators_scope)::text
	AND is_deleted = false
	AND expires_at > NOW()
LIMIT 1;


-- name: ListUserCompanyReports :many
SELECT id, bin, report_date, regions_scope, indicators_scope, bucket, object_key, created_at, expires_at
FROM company_reports
WHERE (created_by = sqlc.arg(created_by)::text
    OR EXISTS (
        SELECT 1 FROM company_report_requesters requester
        WHERE requester.report_id = company_reports.id
            AND requester.requested_by = sqlc.arg(created_by)::text
    ))
	AND is_deleted = false
ORDER BY created_at DESC;

-- name: AddCompanyReportRequester :execrows
INSERT INTO company_report_requesters (report_id, requested_by)
SELECT id, sqlc.arg(requested_by)::text
FROM company_reports
WHERE bucket = sqlc.arg(bucket)::text
    AND object_key = sqlc.arg(object_key)::text
    AND is_deleted = false
    AND expires_at > NOW()
ON CONFLICT (report_id, requested_by)
DO UPDATE SET requested_by = EXCLUDED.requested_by;

-- name: UpsertDailyCompanyReport :exec
INSERT INTO company_reports (
	bin,
	report_date,
	regions_scope,
	indicators_scope,
	bucket,
	object_key,
	is_deleted,
	created_by,
	created_at,
	updated_at,
	expires_at
)
VALUES (
	sqlc.arg(bin)::text,
	sqlc.arg(report_date)::date,
	sqlc.arg(regions_scope)::text,
	sqlc.arg(indicators_scope)::text,
	sqlc.arg(bucket)::text,
	sqlc.arg(object_key)::text,
	false,
	sqlc.arg(created_by)::text,
	NOW(),
	NOW(),
	NOW() + INTERVAL '24 hours'
)
ON CONFLICT (bin, report_date, regions_scope, indicators_scope)
DO UPDATE SET
	bucket = EXCLUDED.bucket,
	object_key = EXCLUDED.object_key,
	is_deleted = false,
	created_by = EXCLUDED.created_by,
	created_at = EXCLUDED.created_at,
	expires_at = EXCLUDED.expires_at,
	updated_at = NOW();


-- name: GetCachedCompanyRiskSummary :one
SELECT
	risk_score,
	suspicious_contracts_count,
	high_risk_contracts_count,
	medium_risk_contracts_count,
	low_risk_contracts_count
FROM mv_company_risk
WHERE company_bin = sqlc.arg(bin)::text;

-- name: ListCachedCompanyRiskTrend :many
SELECT period, risk_score, contracts_count
FROM mv_company_risk_trend
WHERE company_bin = sqlc.arg(bin)::text
ORDER BY period;

-- name: GetProjectedCompanyRiskSummary :one
SELECT
	risk_score,
	suspicious_contracts_count,
	high_risk_contracts_count,
	medium_risk_contracts_count,
	low_risk_contracts_count
FROM analytics_company_risk_yearly
WHERE bin = sqlc.arg(bin)::text
	AND year = sqlc.arg(year)::int;

-- name: ListProjectedCompanyRiskTrend :many
SELECT
	TO_CHAR(period, 'YYYY-MM') AS period,
	risk_score,
	contracts_count
FROM analytics_company_risk_monthly
WHERE bin = sqlc.arg(bin)::text
	AND year = sqlc.arg(year)::int
	AND period >= DATE_TRUNC('month', NOW()) - sqlc.arg(risk_trend_window)::text::interval
ORDER BY period;

-- name: SearchCompaniesByExactBin :many
WITH scoped_counts AS (
    SELECT bin, contract_sum_increase, partnership_intensity, accelerated_payments, super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs, joint_bidders_triples, anomalous_prices, contract_fragmentation, seasonal_year_end_spike, duplicate_plan_costs, unit_quantity_anomalies, direct_award_concentration, repeated_need, multi_supplier_fragmentation, payment_without_act, shared_supplier_contacts, anomalous_prepayment, total_count FROM analytics_company_indicator_counts WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin, COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_sum_increase')::int AS contract_sum_increase,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'partnership_intensity')::int AS partnership_intensity,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'accelerated_payments')::int AS accelerated_payments,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'super_dumping')::int AS super_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'minimal_dumping')::int AS minimal_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator IN ('joint_bidders_pairs','joint_bidders_triples'))::int AS joint_bidders,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_pairs')::int AS joint_bidders_pairs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_triples')::int AS joint_bidders_triples,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prices')::int AS anomalous_prices,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_fragmentation')::int AS contract_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'seasonal_year_end_spike')::int AS seasonal_year_end_spike,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'duplicate_plan_costs')::int AS duplicate_plan_costs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'unit_quantity_anomalies')::int AS unit_quantity_anomalies,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'direct_award_concentration')::int AS direct_award_concentration,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'repeated_need')::int AS repeated_need,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'multi_supplier_fragmentation')::int AS multi_supplier_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'payment_without_act')::int AS payment_without_act,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'shared_supplier_contacts')::int AS shared_supplier_contacts,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prepayment')::int AS anomalous_prepayment,
        COUNT(DISTINCT (indicator,signal_id))::int AS total_count
    FROM analytics_company_regional_signals WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), scoped_risk AS (
    SELECT company_bin, risk_score FROM mv_company_risk WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin AS company_bin, LEAST(100,GREATEST(0,ROUND(SUM(score_sum)::numeric / NULLIF(SUM(score_count),0) * 0.6 + MAX(score_max) * 0.4)))::int AS risk_score FROM analytics_company_regional_risk WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), matched_companies AS MATERIALIZED (
	SELECT
		c.bin,
		COALESCE(c.name_ru, '') AS name_ru,
		COALESCE(c.full_name_ru, '') AS full_name_ru,
		COALESCE(c.name_kk, '') AS name_kk,
		COALESCE(c.full_name_kk, '') AS full_name_kk,
		c.pid,
		COALESCE(cr.risk_score, 0)::int AS risk_score,
		CASE
			WHEN COALESCE(cr.risk_score, 0) >= sqlc.arg(high_risk_threshold)::int THEN sqlc.arg(high_risk_label)::text
			WHEN COALESCE(cr.risk_score, 0) >= sqlc.arg(medium_risk_threshold)::int THEN sqlc.arg(medium_risk_label)::text
			ELSE sqlc.arg(low_risk_label)::text
		END AS risk_level,
		COALESCE(ic.contract_sum_increase, 0)::int AS contract_sum_increase,
		COALESCE(ic.partnership_intensity, 0)::int AS partnership_intensity,
		COALESCE(ic.accelerated_payments, 0)::int AS accelerated_payments,
		COALESCE(ic.super_dumping, 0)::int AS super_dumping,
		COALESCE(ic.minimal_dumping, 0)::int AS minimal_dumping,
		COALESCE(ic.joint_bidders, 0)::int AS joint_bidders,
		COALESCE(ic.anomalous_prices, 0)::int AS anomalous_prices,
		COALESCE(ic.contract_fragmentation, 0)::int AS contract_fragmentation,
		COALESCE(ic.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
		COALESCE(ic.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
		COALESCE(ic.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
		COALESCE(ic.direct_award_concentration, 0)::int AS direct_award_concentration,
		COALESCE(ic.repeated_need, 0)::int AS repeated_need,
		COALESCE(ic.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
		COALESCE(ic.payment_without_act, 0)::int AS payment_without_act,
		COALESCE(ic.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
		COALESCE(ic.anomalous_prepayment, 0)::int AS anomalous_prepayment,
		(CASE WHEN sqlc.arg(exclude_contract_sum_increase)::bool THEN 0 ELSE COALESCE(ic.contract_sum_increase, 0) END + CASE WHEN sqlc.arg(exclude_partnership_intensity)::bool THEN 0 ELSE COALESCE(ic.partnership_intensity, 0) END + CASE WHEN sqlc.arg(exclude_accelerated_payments)::bool THEN 0 ELSE COALESCE(ic.accelerated_payments, 0) END + CASE WHEN sqlc.arg(exclude_super_dumping)::bool THEN 0 ELSE COALESCE(ic.super_dumping, 0) END + CASE WHEN sqlc.arg(exclude_minimal_dumping)::bool THEN 0 ELSE COALESCE(ic.minimal_dumping, 0) END + CASE WHEN sqlc.arg(exclude_joint_bidders)::bool THEN 0 ELSE COALESCE(ic.joint_bidders, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prices)::bool THEN 0 ELSE COALESCE(ic.anomalous_prices, 0) END + CASE WHEN sqlc.arg(exclude_contract_fragmentation)::bool THEN 0 ELSE COALESCE(ic.contract_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_seasonal_year_end_spike)::bool THEN 0 ELSE COALESCE(ic.seasonal_year_end_spike, 0) END + CASE WHEN sqlc.arg(exclude_duplicate_plan_costs)::bool THEN 0 ELSE COALESCE(ic.duplicate_plan_costs, 0) END + CASE WHEN sqlc.arg(exclude_unit_quantity_anomalies)::bool THEN 0 ELSE COALESCE(ic.unit_quantity_anomalies, 0) END + CASE WHEN sqlc.arg(exclude_direct_award_concentration)::bool THEN 0 ELSE COALESCE(ic.direct_award_concentration, 0) END + CASE WHEN sqlc.arg(exclude_repeated_need)::bool THEN 0 ELSE COALESCE(ic.repeated_need, 0) END + CASE WHEN sqlc.arg(exclude_multi_supplier_fragmentation)::bool THEN 0 ELSE COALESCE(ic.multi_supplier_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_payment_without_act)::bool THEN 0 ELSE COALESCE(ic.payment_without_act, 0) END + CASE WHEN sqlc.arg(exclude_shared_supplier_contacts)::bool THEN 0 ELSE COALESCE(ic.shared_supplier_contacts, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prepayment)::bool THEN 0 ELSE COALESCE(ic.anomalous_prepayment, 0) END)::int AS total_count
	FROM company c
	INNER JOIN scoped_counts ic ON ic.bin = c.bin
	LEFT JOIN scoped_risk cr ON cr.company_bin = ic.bin
	WHERE c.bin = sqlc.arg(bin)::text
), eligible AS MATERIALIZED (
	SELECT *
	FROM matched_companies
	WHERE total_count >= GREATEST(sqlc.arg(minimum_signal_count)::int, 1)
), total AS (
	SELECT COUNT(*)::int AS result_count
	FROM eligible
), page AS (
	SELECT *
	FROM eligible
	ORDER BY bin, pid
	LIMIT sqlc.arg(limit_count)::bigint
	OFFSET sqlc.arg(offset_count)::bigint
)
SELECT
	COALESCE(p.bin, '')::text AS bin,
	COALESCE(p.name_ru, '')::text AS name_ru,
	COALESCE(p.full_name_ru, '')::text AS full_name_ru,
	COALESCE(p.name_kk, '')::text AS name_kk,
	COALESCE(p.full_name_kk, '')::text AS full_name_kk,
	COALESCE(p.pid, 0)::bigint AS pid,
	COALESCE(p.risk_score, 0)::int AS risk_score,
	COALESCE(p.risk_level, sqlc.arg(low_risk_label)::text)::text AS risk_level,
	COALESCE(p.contract_sum_increase, 0)::int AS contract_sum_increase,
	COALESCE(p.partnership_intensity, 0)::int AS partnership_intensity,
	COALESCE(p.accelerated_payments, 0)::int AS accelerated_payments,
	COALESCE(p.super_dumping, 0)::int AS super_dumping,
	COALESCE(p.minimal_dumping, 0)::int AS minimal_dumping,
	COALESCE(p.joint_bidders, 0)::int AS joint_bidders,
	COALESCE(p.anomalous_prices, 0)::int AS anomalous_prices,
	COALESCE(p.contract_fragmentation, 0)::int AS contract_fragmentation,
	COALESCE(p.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
	COALESCE(p.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
	COALESCE(p.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
	COALESCE(p.direct_award_concentration, 0)::int AS direct_award_concentration,
	COALESCE(p.repeated_need, 0)::int AS repeated_need,
	COALESCE(p.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
	COALESCE(p.payment_without_act, 0)::int AS payment_without_act,
	COALESCE(p.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
	COALESCE(p.anomalous_prepayment, 0)::int AS anomalous_prepayment,
	COALESCE(p.total_count, 0)::int AS total_count,
	t.result_count,
	CASE WHEN p.bin IS NULL THEN FALSE ELSE TRUE END::boolean AS has_row
FROM total t
LEFT JOIN page p ON TRUE
ORDER BY p.bin, p.pid;

-- name: SearchCompaniesByBinPrefix :many
WITH scoped_counts AS (
    SELECT bin, contract_sum_increase, partnership_intensity, accelerated_payments, super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs, joint_bidders_triples, anomalous_prices, contract_fragmentation, seasonal_year_end_spike, duplicate_plan_costs, unit_quantity_anomalies, direct_award_concentration, repeated_need, multi_supplier_fragmentation, payment_without_act, shared_supplier_contacts, anomalous_prepayment, total_count FROM analytics_company_indicator_counts WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin, COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_sum_increase')::int AS contract_sum_increase,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'partnership_intensity')::int AS partnership_intensity,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'accelerated_payments')::int AS accelerated_payments,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'super_dumping')::int AS super_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'minimal_dumping')::int AS minimal_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator IN ('joint_bidders_pairs','joint_bidders_triples'))::int AS joint_bidders,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_pairs')::int AS joint_bidders_pairs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_triples')::int AS joint_bidders_triples,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prices')::int AS anomalous_prices,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_fragmentation')::int AS contract_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'seasonal_year_end_spike')::int AS seasonal_year_end_spike,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'duplicate_plan_costs')::int AS duplicate_plan_costs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'unit_quantity_anomalies')::int AS unit_quantity_anomalies,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'direct_award_concentration')::int AS direct_award_concentration,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'repeated_need')::int AS repeated_need,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'multi_supplier_fragmentation')::int AS multi_supplier_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'payment_without_act')::int AS payment_without_act,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'shared_supplier_contacts')::int AS shared_supplier_contacts,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prepayment')::int AS anomalous_prepayment,
        COUNT(DISTINCT (indicator,signal_id))::int AS total_count
    FROM analytics_company_regional_signals WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), scoped_risk AS (
    SELECT company_bin, risk_score FROM mv_company_risk WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin AS company_bin, LEAST(100,GREATEST(0,ROUND(SUM(score_sum)::numeric / NULLIF(SUM(score_count),0) * 0.6 + MAX(score_max) * 0.4)))::int AS risk_score FROM analytics_company_regional_risk WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), matched_company_ids AS MATERIALIZED (
	SELECT
		c.bin,
		c.pid,
		COALESCE(c.name_ru, '') AS name_ru,
		COALESCE(c.full_name_ru, '') AS full_name_ru,
		COALESCE(c.name_kk, '') AS name_kk,
		COALESCE(c.full_name_kk, '') AS full_name_kk
	FROM company c
	WHERE c.bin LIKE sqlc.arg(bin_prefix)::text ESCAPE '\'
), matched_companies AS MATERIALIZED (
	SELECT
		c.bin, c.name_ru, c.full_name_ru, c.name_kk, c.full_name_kk, c.pid,
		COALESCE(cr.risk_score, 0)::int AS risk_score,
		CASE
			WHEN COALESCE(cr.risk_score, 0) >= sqlc.arg(high_risk_threshold)::int THEN sqlc.arg(high_risk_label)::text
			WHEN COALESCE(cr.risk_score, 0) >= sqlc.arg(medium_risk_threshold)::int THEN sqlc.arg(medium_risk_label)::text
			ELSE sqlc.arg(low_risk_label)::text
		END AS risk_level,
		COALESCE(ic.contract_sum_increase, 0)::int AS contract_sum_increase,
		COALESCE(ic.partnership_intensity, 0)::int AS partnership_intensity,
		COALESCE(ic.accelerated_payments, 0)::int AS accelerated_payments,
		COALESCE(ic.super_dumping, 0)::int AS super_dumping,
		COALESCE(ic.minimal_dumping, 0)::int AS minimal_dumping,
		COALESCE(ic.joint_bidders, 0)::int AS joint_bidders,
		COALESCE(ic.anomalous_prices, 0)::int AS anomalous_prices,
		COALESCE(ic.contract_fragmentation, 0)::int AS contract_fragmentation,
		COALESCE(ic.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
		COALESCE(ic.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
		COALESCE(ic.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
		COALESCE(ic.direct_award_concentration, 0)::int AS direct_award_concentration,
		COALESCE(ic.repeated_need, 0)::int AS repeated_need,
		COALESCE(ic.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
		COALESCE(ic.payment_without_act, 0)::int AS payment_without_act,
		COALESCE(ic.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
		COALESCE(ic.anomalous_prepayment, 0)::int AS anomalous_prepayment,
		(CASE WHEN sqlc.arg(exclude_contract_sum_increase)::bool THEN 0 ELSE COALESCE(ic.contract_sum_increase, 0) END + CASE WHEN sqlc.arg(exclude_partnership_intensity)::bool THEN 0 ELSE COALESCE(ic.partnership_intensity, 0) END + CASE WHEN sqlc.arg(exclude_accelerated_payments)::bool THEN 0 ELSE COALESCE(ic.accelerated_payments, 0) END + CASE WHEN sqlc.arg(exclude_super_dumping)::bool THEN 0 ELSE COALESCE(ic.super_dumping, 0) END + CASE WHEN sqlc.arg(exclude_minimal_dumping)::bool THEN 0 ELSE COALESCE(ic.minimal_dumping, 0) END + CASE WHEN sqlc.arg(exclude_joint_bidders)::bool THEN 0 ELSE COALESCE(ic.joint_bidders, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prices)::bool THEN 0 ELSE COALESCE(ic.anomalous_prices, 0) END + CASE WHEN sqlc.arg(exclude_contract_fragmentation)::bool THEN 0 ELSE COALESCE(ic.contract_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_seasonal_year_end_spike)::bool THEN 0 ELSE COALESCE(ic.seasonal_year_end_spike, 0) END + CASE WHEN sqlc.arg(exclude_duplicate_plan_costs)::bool THEN 0 ELSE COALESCE(ic.duplicate_plan_costs, 0) END + CASE WHEN sqlc.arg(exclude_unit_quantity_anomalies)::bool THEN 0 ELSE COALESCE(ic.unit_quantity_anomalies, 0) END + CASE WHEN sqlc.arg(exclude_direct_award_concentration)::bool THEN 0 ELSE COALESCE(ic.direct_award_concentration, 0) END + CASE WHEN sqlc.arg(exclude_repeated_need)::bool THEN 0 ELSE COALESCE(ic.repeated_need, 0) END + CASE WHEN sqlc.arg(exclude_multi_supplier_fragmentation)::bool THEN 0 ELSE COALESCE(ic.multi_supplier_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_payment_without_act)::bool THEN 0 ELSE COALESCE(ic.payment_without_act, 0) END + CASE WHEN sqlc.arg(exclude_shared_supplier_contacts)::bool THEN 0 ELSE COALESCE(ic.shared_supplier_contacts, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prepayment)::bool THEN 0 ELSE COALESCE(ic.anomalous_prepayment, 0) END)::int AS total_count
	FROM matched_company_ids c
	INNER JOIN scoped_counts ic ON ic.bin = c.bin
	LEFT JOIN scoped_risk cr ON cr.company_bin = c.bin
	WHERE (CASE WHEN sqlc.arg(exclude_contract_sum_increase)::bool THEN 0 ELSE COALESCE(ic.contract_sum_increase, 0) END + CASE WHEN sqlc.arg(exclude_partnership_intensity)::bool THEN 0 ELSE COALESCE(ic.partnership_intensity, 0) END + CASE WHEN sqlc.arg(exclude_accelerated_payments)::bool THEN 0 ELSE COALESCE(ic.accelerated_payments, 0) END + CASE WHEN sqlc.arg(exclude_super_dumping)::bool THEN 0 ELSE COALESCE(ic.super_dumping, 0) END + CASE WHEN sqlc.arg(exclude_minimal_dumping)::bool THEN 0 ELSE COALESCE(ic.minimal_dumping, 0) END + CASE WHEN sqlc.arg(exclude_joint_bidders)::bool THEN 0 ELSE COALESCE(ic.joint_bidders, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prices)::bool THEN 0 ELSE COALESCE(ic.anomalous_prices, 0) END + CASE WHEN sqlc.arg(exclude_contract_fragmentation)::bool THEN 0 ELSE COALESCE(ic.contract_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_seasonal_year_end_spike)::bool THEN 0 ELSE COALESCE(ic.seasonal_year_end_spike, 0) END + CASE WHEN sqlc.arg(exclude_duplicate_plan_costs)::bool THEN 0 ELSE COALESCE(ic.duplicate_plan_costs, 0) END + CASE WHEN sqlc.arg(exclude_unit_quantity_anomalies)::bool THEN 0 ELSE COALESCE(ic.unit_quantity_anomalies, 0) END + CASE WHEN sqlc.arg(exclude_direct_award_concentration)::bool THEN 0 ELSE COALESCE(ic.direct_award_concentration, 0) END + CASE WHEN sqlc.arg(exclude_repeated_need)::bool THEN 0 ELSE COALESCE(ic.repeated_need, 0) END + CASE WHEN sqlc.arg(exclude_multi_supplier_fragmentation)::bool THEN 0 ELSE COALESCE(ic.multi_supplier_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_payment_without_act)::bool THEN 0 ELSE COALESCE(ic.payment_without_act, 0) END + CASE WHEN sqlc.arg(exclude_shared_supplier_contacts)::bool THEN 0 ELSE COALESCE(ic.shared_supplier_contacts, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prepayment)::bool THEN 0 ELSE COALESCE(ic.anomalous_prepayment, 0) END) >= GREATEST(sqlc.arg(minimum_signal_count)::int, 1)
), total AS (
	SELECT COUNT(*)::int AS result_count
	FROM matched_companies
), page AS (
	SELECT *
	FROM matched_companies
	ORDER BY
		CASE WHEN sqlc.arg(sort_by)::int = 2 THEN risk_score ELSE total_count END DESC,
		CASE WHEN sqlc.arg(sort_by)::int = 2 THEN total_count ELSE risk_score END DESC,
		name_ru, bin, pid
	LIMIT sqlc.arg(limit_count)::bigint
	OFFSET sqlc.arg(offset_count)::bigint
)
SELECT
	COALESCE(p.bin, '')::text AS bin,
	COALESCE(p.name_ru, '')::text AS name_ru,
	COALESCE(p.full_name_ru, '')::text AS full_name_ru,
	COALESCE(p.name_kk, '')::text AS name_kk,
	COALESCE(p.full_name_kk, '')::text AS full_name_kk,
	COALESCE(p.pid, 0)::bigint AS pid,
	COALESCE(p.risk_score, 0)::int AS risk_score,
	COALESCE(p.risk_level, sqlc.arg(low_risk_label)::text)::text AS risk_level,
	COALESCE(p.contract_sum_increase, 0)::int AS contract_sum_increase,
	COALESCE(p.partnership_intensity, 0)::int AS partnership_intensity,
	COALESCE(p.accelerated_payments, 0)::int AS accelerated_payments,
	COALESCE(p.super_dumping, 0)::int AS super_dumping,
	COALESCE(p.minimal_dumping, 0)::int AS minimal_dumping,
	COALESCE(p.joint_bidders, 0)::int AS joint_bidders,
	COALESCE(p.anomalous_prices, 0)::int AS anomalous_prices,
	COALESCE(p.contract_fragmentation, 0)::int AS contract_fragmentation,
	COALESCE(p.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
	COALESCE(p.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
	COALESCE(p.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
	COALESCE(p.direct_award_concentration, 0)::int AS direct_award_concentration,
	COALESCE(p.repeated_need, 0)::int AS repeated_need,
	COALESCE(p.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
	COALESCE(p.payment_without_act, 0)::int AS payment_without_act,
	COALESCE(p.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
	COALESCE(p.anomalous_prepayment, 0)::int AS anomalous_prepayment,
	COALESCE(p.total_count, 0)::int AS total_count,
	t.result_count,
	CASE WHEN p.bin IS NULL THEN FALSE ELSE TRUE END::boolean AS has_row
FROM total t
LEFT JOIN page p ON TRUE
ORDER BY
	CASE WHEN sqlc.arg(sort_by)::int = 2 THEN p.risk_score ELSE p.total_count END DESC,
	CASE WHEN sqlc.arg(sort_by)::int = 2 THEN p.total_count ELSE p.risk_score END DESC,
	p.name_ru, p.bin, p.pid;

-- name: SearchCompaniesByName :many
WITH scoped_counts AS (
    SELECT bin, contract_sum_increase, partnership_intensity, accelerated_payments, super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs, joint_bidders_triples, anomalous_prices, contract_fragmentation, seasonal_year_end_spike, duplicate_plan_costs, unit_quantity_anomalies, direct_award_concentration, repeated_need, multi_supplier_fragmentation, payment_without_act, shared_supplier_contacts, anomalous_prepayment, total_count FROM analytics_company_indicator_counts WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin, COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_sum_increase')::int AS contract_sum_increase,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'partnership_intensity')::int AS partnership_intensity,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'accelerated_payments')::int AS accelerated_payments,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'super_dumping')::int AS super_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'minimal_dumping')::int AS minimal_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator IN ('joint_bidders_pairs','joint_bidders_triples'))::int AS joint_bidders,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_pairs')::int AS joint_bidders_pairs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_triples')::int AS joint_bidders_triples,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prices')::int AS anomalous_prices,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_fragmentation')::int AS contract_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'seasonal_year_end_spike')::int AS seasonal_year_end_spike,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'duplicate_plan_costs')::int AS duplicate_plan_costs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'unit_quantity_anomalies')::int AS unit_quantity_anomalies,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'direct_award_concentration')::int AS direct_award_concentration,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'repeated_need')::int AS repeated_need,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'multi_supplier_fragmentation')::int AS multi_supplier_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'payment_without_act')::int AS payment_without_act,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'shared_supplier_contacts')::int AS shared_supplier_contacts,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prepayment')::int AS anomalous_prepayment,
        COUNT(DISTINCT (indicator,signal_id))::int AS total_count
    FROM analytics_company_regional_signals WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), scoped_risk AS (
    SELECT company_bin, risk_score FROM mv_company_risk WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin AS company_bin, LEAST(100,GREATEST(0,ROUND(SUM(score_sum)::numeric / NULLIF(SUM(score_count),0) * 0.6 + MAX(score_max) * 0.4)))::int AS risk_score FROM analytics_company_regional_risk WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), matched_company_ids AS MATERIALIZED (
	SELECT
		c.bin,
		c.pid,
		COALESCE(c.name_ru, '') AS name_ru,
		COALESCE(c.full_name_ru, '') AS full_name_ru,
		COALESCE(c.name_kk, '') AS name_kk,
		COALESCE(c.full_name_kk, '') AS full_name_kk
	FROM company c
	WHERE (
		(sqlc.arg(use_literal_match)::bool AND (
			COALESCE(c.name_ru, '') ILIKE sqlc.arg(like_query)::text ESCAPE '\'
			OR COALESCE(c.full_name_ru, '') ILIKE sqlc.arg(like_query)::text ESCAPE '\'
			OR COALESCE(c.name_kk, '') ILIKE sqlc.arg(like_query)::text ESCAPE '\'
			OR COALESCE(c.full_name_kk, '') ILIKE sqlc.arg(like_query)::text ESCAPE '\'
		))
		OR (NOT sqlc.arg(use_literal_match)::bool AND (
			to_tsvector('russian', COALESCE(c.name_ru, '') || ' ' || COALESCE(c.full_name_ru, '')) @@
				plainto_tsquery('russian', sqlc.arg(query)::text)
			OR COALESCE(c.name_kk, '') ILIKE sqlc.arg(like_query)::text ESCAPE '\'
			OR COALESCE(c.full_name_kk, '') ILIKE sqlc.arg(like_query)::text ESCAPE '\'
		))
	)
), matched_companies AS MATERIALIZED (
	SELECT
		c.bin, c.name_ru, c.full_name_ru, c.name_kk, c.full_name_kk, c.pid,
		COALESCE(cr.risk_score, 0)::int AS risk_score,
		CASE
			WHEN COALESCE(cr.risk_score, 0) >= sqlc.arg(high_risk_threshold)::int THEN sqlc.arg(high_risk_label)::text
			WHEN COALESCE(cr.risk_score, 0) >= sqlc.arg(medium_risk_threshold)::int THEN sqlc.arg(medium_risk_label)::text
			ELSE sqlc.arg(low_risk_label)::text
		END AS risk_level,
		COALESCE(ic.contract_sum_increase, 0)::int AS contract_sum_increase,
		COALESCE(ic.partnership_intensity, 0)::int AS partnership_intensity,
		COALESCE(ic.accelerated_payments, 0)::int AS accelerated_payments,
		COALESCE(ic.super_dumping, 0)::int AS super_dumping,
		COALESCE(ic.minimal_dumping, 0)::int AS minimal_dumping,
		COALESCE(ic.joint_bidders, 0)::int AS joint_bidders,
		COALESCE(ic.anomalous_prices, 0)::int AS anomalous_prices,
		COALESCE(ic.contract_fragmentation, 0)::int AS contract_fragmentation,
		COALESCE(ic.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
		COALESCE(ic.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
		COALESCE(ic.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
		COALESCE(ic.direct_award_concentration, 0)::int AS direct_award_concentration,
		COALESCE(ic.repeated_need, 0)::int AS repeated_need,
		COALESCE(ic.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
		COALESCE(ic.payment_without_act, 0)::int AS payment_without_act,
		COALESCE(ic.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
		COALESCE(ic.anomalous_prepayment, 0)::int AS anomalous_prepayment,
		(CASE WHEN sqlc.arg(exclude_contract_sum_increase)::bool THEN 0 ELSE COALESCE(ic.contract_sum_increase, 0) END + CASE WHEN sqlc.arg(exclude_partnership_intensity)::bool THEN 0 ELSE COALESCE(ic.partnership_intensity, 0) END + CASE WHEN sqlc.arg(exclude_accelerated_payments)::bool THEN 0 ELSE COALESCE(ic.accelerated_payments, 0) END + CASE WHEN sqlc.arg(exclude_super_dumping)::bool THEN 0 ELSE COALESCE(ic.super_dumping, 0) END + CASE WHEN sqlc.arg(exclude_minimal_dumping)::bool THEN 0 ELSE COALESCE(ic.minimal_dumping, 0) END + CASE WHEN sqlc.arg(exclude_joint_bidders)::bool THEN 0 ELSE COALESCE(ic.joint_bidders, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prices)::bool THEN 0 ELSE COALESCE(ic.anomalous_prices, 0) END + CASE WHEN sqlc.arg(exclude_contract_fragmentation)::bool THEN 0 ELSE COALESCE(ic.contract_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_seasonal_year_end_spike)::bool THEN 0 ELSE COALESCE(ic.seasonal_year_end_spike, 0) END + CASE WHEN sqlc.arg(exclude_duplicate_plan_costs)::bool THEN 0 ELSE COALESCE(ic.duplicate_plan_costs, 0) END + CASE WHEN sqlc.arg(exclude_unit_quantity_anomalies)::bool THEN 0 ELSE COALESCE(ic.unit_quantity_anomalies, 0) END + CASE WHEN sqlc.arg(exclude_direct_award_concentration)::bool THEN 0 ELSE COALESCE(ic.direct_award_concentration, 0) END + CASE WHEN sqlc.arg(exclude_repeated_need)::bool THEN 0 ELSE COALESCE(ic.repeated_need, 0) END + CASE WHEN sqlc.arg(exclude_multi_supplier_fragmentation)::bool THEN 0 ELSE COALESCE(ic.multi_supplier_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_payment_without_act)::bool THEN 0 ELSE COALESCE(ic.payment_without_act, 0) END + CASE WHEN sqlc.arg(exclude_shared_supplier_contacts)::bool THEN 0 ELSE COALESCE(ic.shared_supplier_contacts, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prepayment)::bool THEN 0 ELSE COALESCE(ic.anomalous_prepayment, 0) END)::int AS total_count
	FROM matched_company_ids c
	INNER JOIN scoped_counts ic ON ic.bin = c.bin
	LEFT JOIN scoped_risk cr ON cr.company_bin = c.bin
	WHERE (CASE WHEN sqlc.arg(exclude_contract_sum_increase)::bool THEN 0 ELSE COALESCE(ic.contract_sum_increase, 0) END + CASE WHEN sqlc.arg(exclude_partnership_intensity)::bool THEN 0 ELSE COALESCE(ic.partnership_intensity, 0) END + CASE WHEN sqlc.arg(exclude_accelerated_payments)::bool THEN 0 ELSE COALESCE(ic.accelerated_payments, 0) END + CASE WHEN sqlc.arg(exclude_super_dumping)::bool THEN 0 ELSE COALESCE(ic.super_dumping, 0) END + CASE WHEN sqlc.arg(exclude_minimal_dumping)::bool THEN 0 ELSE COALESCE(ic.minimal_dumping, 0) END + CASE WHEN sqlc.arg(exclude_joint_bidders)::bool THEN 0 ELSE COALESCE(ic.joint_bidders, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prices)::bool THEN 0 ELSE COALESCE(ic.anomalous_prices, 0) END + CASE WHEN sqlc.arg(exclude_contract_fragmentation)::bool THEN 0 ELSE COALESCE(ic.contract_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_seasonal_year_end_spike)::bool THEN 0 ELSE COALESCE(ic.seasonal_year_end_spike, 0) END + CASE WHEN sqlc.arg(exclude_duplicate_plan_costs)::bool THEN 0 ELSE COALESCE(ic.duplicate_plan_costs, 0) END + CASE WHEN sqlc.arg(exclude_unit_quantity_anomalies)::bool THEN 0 ELSE COALESCE(ic.unit_quantity_anomalies, 0) END + CASE WHEN sqlc.arg(exclude_direct_award_concentration)::bool THEN 0 ELSE COALESCE(ic.direct_award_concentration, 0) END + CASE WHEN sqlc.arg(exclude_repeated_need)::bool THEN 0 ELSE COALESCE(ic.repeated_need, 0) END + CASE WHEN sqlc.arg(exclude_multi_supplier_fragmentation)::bool THEN 0 ELSE COALESCE(ic.multi_supplier_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_payment_without_act)::bool THEN 0 ELSE COALESCE(ic.payment_without_act, 0) END + CASE WHEN sqlc.arg(exclude_shared_supplier_contacts)::bool THEN 0 ELSE COALESCE(ic.shared_supplier_contacts, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prepayment)::bool THEN 0 ELSE COALESCE(ic.anomalous_prepayment, 0) END) >= GREATEST(sqlc.arg(minimum_signal_count)::int, 1)
), total AS (
	SELECT COUNT(*)::int AS result_count
	FROM matched_companies
), page AS (
	SELECT *
	FROM matched_companies
	ORDER BY
		CASE WHEN sqlc.arg(sort_by)::int = 2 THEN risk_score ELSE total_count END DESC,
		CASE WHEN sqlc.arg(sort_by)::int = 2 THEN total_count ELSE risk_score END DESC,
		name_ru, bin, pid
	LIMIT sqlc.arg(limit_count)::bigint
	OFFSET sqlc.arg(offset_count)::bigint
)
SELECT
	COALESCE(p.bin, '')::text AS bin,
	COALESCE(p.name_ru, '')::text AS name_ru,
	COALESCE(p.full_name_ru, '')::text AS full_name_ru,
	COALESCE(p.name_kk, '')::text AS name_kk,
	COALESCE(p.full_name_kk, '')::text AS full_name_kk,
	COALESCE(p.pid, 0)::bigint AS pid,
	COALESCE(p.risk_score, 0)::int AS risk_score,
	COALESCE(p.risk_level, sqlc.arg(low_risk_label)::text)::text AS risk_level,
	COALESCE(p.contract_sum_increase, 0)::int AS contract_sum_increase,
	COALESCE(p.partnership_intensity, 0)::int AS partnership_intensity,
	COALESCE(p.accelerated_payments, 0)::int AS accelerated_payments,
	COALESCE(p.super_dumping, 0)::int AS super_dumping,
	COALESCE(p.minimal_dumping, 0)::int AS minimal_dumping,
	COALESCE(p.joint_bidders, 0)::int AS joint_bidders,
	COALESCE(p.anomalous_prices, 0)::int AS anomalous_prices,
	COALESCE(p.contract_fragmentation, 0)::int AS contract_fragmentation,
	COALESCE(p.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
	COALESCE(p.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
	COALESCE(p.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
	COALESCE(p.direct_award_concentration, 0)::int AS direct_award_concentration,
	COALESCE(p.repeated_need, 0)::int AS repeated_need,
	COALESCE(p.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
	COALESCE(p.payment_without_act, 0)::int AS payment_without_act,
	COALESCE(p.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
	COALESCE(p.anomalous_prepayment, 0)::int AS anomalous_prepayment,
	COALESCE(p.total_count, 0)::int AS total_count,
	t.result_count,
	CASE WHEN p.bin IS NULL THEN FALSE ELSE TRUE END::boolean AS has_row
FROM total t
LEFT JOIN page p ON TRUE
ORDER BY
	CASE WHEN sqlc.arg(sort_by)::int = 2 THEN p.risk_score ELSE p.total_count END DESC,
	CASE WHEN sqlc.arg(sort_by)::int = 2 THEN p.total_count ELSE p.risk_score END DESC,
	p.name_ru, p.bin, p.pid;

-- name: ListTopCompaniesByCountNoExclusions :many
WITH scoped_counts AS (
    SELECT bin, contract_sum_increase, partnership_intensity, accelerated_payments, super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs, joint_bidders_triples, anomalous_prices, contract_fragmentation, seasonal_year_end_spike, duplicate_plan_costs, unit_quantity_anomalies, direct_award_concentration, repeated_need, multi_supplier_fragmentation, payment_without_act, shared_supplier_contacts, anomalous_prepayment, total_count FROM analytics_company_indicator_counts WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin, COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_sum_increase')::int AS contract_sum_increase,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'partnership_intensity')::int AS partnership_intensity,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'accelerated_payments')::int AS accelerated_payments,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'super_dumping')::int AS super_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'minimal_dumping')::int AS minimal_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator IN ('joint_bidders_pairs','joint_bidders_triples'))::int AS joint_bidders,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_pairs')::int AS joint_bidders_pairs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_triples')::int AS joint_bidders_triples,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prices')::int AS anomalous_prices,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_fragmentation')::int AS contract_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'seasonal_year_end_spike')::int AS seasonal_year_end_spike,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'duplicate_plan_costs')::int AS duplicate_plan_costs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'unit_quantity_anomalies')::int AS unit_quantity_anomalies,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'direct_award_concentration')::int AS direct_award_concentration,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'repeated_need')::int AS repeated_need,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'multi_supplier_fragmentation')::int AS multi_supplier_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'payment_without_act')::int AS payment_without_act,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'shared_supplier_contacts')::int AS shared_supplier_contacts,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prepayment')::int AS anomalous_prepayment,
        COUNT(DISTINCT (indicator,signal_id))::int AS total_count
    FROM analytics_company_regional_signals WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), scoped_risk AS (
    SELECT company_bin, risk_score FROM mv_company_risk WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin AS company_bin, LEAST(100,GREATEST(0,ROUND(SUM(score_sum)::numeric / NULLIF(SUM(score_count),0) * 0.6 + MAX(score_max) * 0.4)))::int AS risk_score FROM analytics_company_regional_risk WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), total AS MATERIALIZED (
	SELECT COUNT(*)::int AS cnt
	FROM scoped_counts ic
	INNER JOIN company c ON c.bin = ic.bin
	WHERE ic.total_count >= GREATEST(sqlc.arg(minimum_signal_count)::int, 1)
), page AS MATERIALIZED (
	SELECT
		ic.bin,
		COALESCE(c.name_ru, '') AS name_ru,
		COALESCE(c.full_name_ru, '') AS full_name_ru,
		COALESCE(c.name_kk, '') AS name_kk,
		COALESCE(c.full_name_kk, '') AS full_name_kk,
		c.pid,
		COALESCE(cr.risk_score, 0)::int AS risk_score,
		CASE
			WHEN COALESCE(cr.risk_score, 0) >= sqlc.arg(high_risk_threshold)::int THEN sqlc.arg(high_risk_label)::text
			WHEN COALESCE(cr.risk_score, 0) >= sqlc.arg(medium_risk_threshold)::int THEN sqlc.arg(medium_risk_label)::text
			ELSE sqlc.arg(low_risk_label)::text
		END AS risk_level,
		COALESCE(ic.contract_sum_increase, 0)::int AS contract_sum_increase,
		COALESCE(ic.partnership_intensity, 0)::int AS partnership_intensity,
		COALESCE(ic.accelerated_payments, 0)::int AS accelerated_payments,
		COALESCE(ic.super_dumping, 0)::int AS super_dumping,
		COALESCE(ic.minimal_dumping, 0)::int AS minimal_dumping,
		COALESCE(ic.joint_bidders, 0)::int AS joint_bidders,
		COALESCE(ic.anomalous_prices, 0)::int AS anomalous_prices,
		COALESCE(ic.contract_fragmentation, 0)::int AS contract_fragmentation,
		COALESCE(ic.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
		COALESCE(ic.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
		COALESCE(ic.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
		COALESCE(ic.direct_award_concentration, 0)::int AS direct_award_concentration,
		COALESCE(ic.repeated_need, 0)::int AS repeated_need,
		COALESCE(ic.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
		COALESCE(ic.payment_without_act, 0)::int AS payment_without_act,
		COALESCE(ic.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
		COALESCE(ic.anomalous_prepayment, 0)::int AS anomalous_prepayment,
		ic.total_count::int AS total_count
	FROM scoped_counts ic
	INNER JOIN company c ON c.bin = ic.bin
	LEFT JOIN scoped_risk cr ON cr.company_bin = ic.bin
	WHERE ic.total_count >= GREATEST(sqlc.arg(minimum_signal_count)::int, 1)
	ORDER BY ic.total_count DESC, COALESCE(cr.risk_score, 0) DESC, COALESCE(c.name_ru, ''), ic.bin, c.pid
	LIMIT sqlc.arg(limit_count)::bigint
	OFFSET sqlc.arg(offset_count)::bigint
)
SELECT
	COALESCE(p.bin, '')::text AS bin,
	COALESCE(p.name_ru, '')::text AS name_ru,
	COALESCE(p.full_name_ru, '')::text AS full_name_ru,
	COALESCE(p.name_kk, '')::text AS name_kk,
	COALESCE(p.full_name_kk, '')::text AS full_name_kk,
	COALESCE(p.pid, 0)::bigint AS pid,
	COALESCE(p.risk_score, 0)::int AS risk_score,
	COALESCE(p.risk_level, sqlc.arg(low_risk_label)::text)::text AS risk_level,
	COALESCE(p.contract_sum_increase, 0)::int AS contract_sum_increase,
	COALESCE(p.partnership_intensity, 0)::int AS partnership_intensity,
	COALESCE(p.accelerated_payments, 0)::int AS accelerated_payments,
	COALESCE(p.super_dumping, 0)::int AS super_dumping,
	COALESCE(p.minimal_dumping, 0)::int AS minimal_dumping,
	COALESCE(p.joint_bidders, 0)::int AS joint_bidders,
	COALESCE(p.anomalous_prices, 0)::int AS anomalous_prices,
	COALESCE(p.contract_fragmentation, 0)::int AS contract_fragmentation,
	COALESCE(p.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
	COALESCE(p.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
	COALESCE(p.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
	COALESCE(p.direct_award_concentration, 0)::int AS direct_award_concentration,
	COALESCE(p.repeated_need, 0)::int AS repeated_need,
	COALESCE(p.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
	COALESCE(p.payment_without_act, 0)::int AS payment_without_act,
	COALESCE(p.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
	COALESCE(p.anomalous_prepayment, 0)::int AS anomalous_prepayment,
	COALESCE(p.total_count, 0)::int AS total_count,
	t.cnt AS result_count,
	(p.bin IS NOT NULL)::boolean AS has_row
FROM total t
LEFT JOIN page p ON TRUE
ORDER BY p.total_count DESC, p.risk_score DESC, p.name_ru, p.bin, p.pid;

-- name: ListTopCompaniesByCountWithoutContractSumIncrease :many
WITH scoped_counts AS (
    SELECT bin, contract_sum_increase, partnership_intensity, accelerated_payments, super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs, joint_bidders_triples, anomalous_prices, contract_fragmentation, seasonal_year_end_spike, duplicate_plan_costs, unit_quantity_anomalies, direct_award_concentration, repeated_need, multi_supplier_fragmentation, payment_without_act, shared_supplier_contacts, anomalous_prepayment, total_count FROM analytics_company_indicator_counts WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin, COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_sum_increase')::int AS contract_sum_increase,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'partnership_intensity')::int AS partnership_intensity,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'accelerated_payments')::int AS accelerated_payments,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'super_dumping')::int AS super_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'minimal_dumping')::int AS minimal_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator IN ('joint_bidders_pairs','joint_bidders_triples'))::int AS joint_bidders,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_pairs')::int AS joint_bidders_pairs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_triples')::int AS joint_bidders_triples,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prices')::int AS anomalous_prices,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_fragmentation')::int AS contract_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'seasonal_year_end_spike')::int AS seasonal_year_end_spike,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'duplicate_plan_costs')::int AS duplicate_plan_costs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'unit_quantity_anomalies')::int AS unit_quantity_anomalies,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'direct_award_concentration')::int AS direct_award_concentration,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'repeated_need')::int AS repeated_need,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'multi_supplier_fragmentation')::int AS multi_supplier_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'payment_without_act')::int AS payment_without_act,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'shared_supplier_contacts')::int AS shared_supplier_contacts,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prepayment')::int AS anomalous_prepayment,
        COUNT(DISTINCT (indicator,signal_id))::int AS total_count
    FROM analytics_company_regional_signals WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), scoped_risk AS (
    SELECT company_bin, risk_score FROM mv_company_risk WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin AS company_bin, LEAST(100,GREATEST(0,ROUND(SUM(score_sum)::numeric / NULLIF(SUM(score_count),0) * 0.6 + MAX(score_max) * 0.4)))::int AS risk_score FROM analytics_company_regional_risk WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), total AS MATERIALIZED (
	SELECT COUNT(*)::int AS cnt
	FROM scoped_counts ic
	INNER JOIN company c ON c.bin = ic.bin
	WHERE (
		COALESCE(ic.partnership_intensity, 0)
		+ COALESCE(ic.accelerated_payments, 0)
		+ COALESCE(ic.super_dumping, 0)
		+ COALESCE(ic.minimal_dumping, 0)
		+ COALESCE(ic.joint_bidders, 0)
		+ COALESCE(ic.anomalous_prices, 0)
		+ COALESCE(ic.contract_fragmentation, 0)
	) >= GREATEST(sqlc.arg(minimum_signal_count)::int, 1)
), page AS MATERIALIZED (
	SELECT
		ic.bin,
		COALESCE(c.name_ru, '') AS name_ru,
		COALESCE(c.full_name_ru, '') AS full_name_ru,
		COALESCE(c.name_kk, '') AS name_kk,
		COALESCE(c.full_name_kk, '') AS full_name_kk,
		c.pid,
		COALESCE(cr.risk_score, 0)::int AS risk_score,
		CASE
			WHEN COALESCE(cr.risk_score, 0) >= sqlc.arg(high_risk_threshold)::int THEN sqlc.arg(high_risk_label)::text
			WHEN COALESCE(cr.risk_score, 0) >= sqlc.arg(medium_risk_threshold)::int THEN sqlc.arg(medium_risk_label)::text
			ELSE sqlc.arg(low_risk_label)::text
		END AS risk_level,
		COALESCE(ic.contract_sum_increase, 0)::int AS contract_sum_increase,
		COALESCE(ic.partnership_intensity, 0)::int AS partnership_intensity,
		COALESCE(ic.accelerated_payments, 0)::int AS accelerated_payments,
		COALESCE(ic.super_dumping, 0)::int AS super_dumping,
		COALESCE(ic.minimal_dumping, 0)::int AS minimal_dumping,
		COALESCE(ic.joint_bidders, 0)::int AS joint_bidders,
		COALESCE(ic.anomalous_prices, 0)::int AS anomalous_prices,
		COALESCE(ic.contract_fragmentation, 0)::int AS contract_fragmentation,
		COALESCE(ic.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
		COALESCE(ic.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
		COALESCE(ic.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
		COALESCE(ic.direct_award_concentration, 0)::int AS direct_award_concentration,
		COALESCE(ic.repeated_need, 0)::int AS repeated_need,
		COALESCE(ic.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
		COALESCE(ic.payment_without_act, 0)::int AS payment_without_act,
		COALESCE(ic.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
		COALESCE(ic.anomalous_prepayment, 0)::int AS anomalous_prepayment,
		(
			COALESCE(ic.partnership_intensity, 0)
			+ COALESCE(ic.accelerated_payments, 0)
			+ COALESCE(ic.super_dumping, 0)
			+ COALESCE(ic.minimal_dumping, 0)
			+ COALESCE(ic.joint_bidders, 0)
			+ COALESCE(ic.anomalous_prices, 0)
			+ COALESCE(ic.contract_fragmentation, 0)
			+ COALESCE(ic.seasonal_year_end_spike, 0)
			+ COALESCE(ic.duplicate_plan_costs, 0)
			+ COALESCE(ic.unit_quantity_anomalies, 0)
			+ COALESCE(ic.direct_award_concentration, 0)
			+ COALESCE(ic.repeated_need, 0)
			+ COALESCE(ic.multi_supplier_fragmentation, 0)
			+ COALESCE(ic.payment_without_act, 0)
			+ COALESCE(ic.shared_supplier_contacts, 0)
			+ COALESCE(ic.anomalous_prepayment, 0)
		)::int AS total_count
	FROM scoped_counts ic
	INNER JOIN company c ON c.bin = ic.bin
	LEFT JOIN scoped_risk cr ON cr.company_bin = ic.bin
	WHERE (
		COALESCE(ic.partnership_intensity, 0)
		+ COALESCE(ic.accelerated_payments, 0)
		+ COALESCE(ic.super_dumping, 0)
		+ COALESCE(ic.minimal_dumping, 0)
		+ COALESCE(ic.joint_bidders, 0)
		+ COALESCE(ic.anomalous_prices, 0)
		+ COALESCE(ic.contract_fragmentation, 0)
		+ COALESCE(ic.seasonal_year_end_spike, 0)
		+ COALESCE(ic.duplicate_plan_costs, 0)
		+ COALESCE(ic.unit_quantity_anomalies, 0)
			+ COALESCE(ic.direct_award_concentration, 0)
			+ COALESCE(ic.repeated_need, 0)
			+ COALESCE(ic.multi_supplier_fragmentation, 0)
			+ COALESCE(ic.payment_without_act, 0)
			+ COALESCE(ic.shared_supplier_contacts, 0)
			+ COALESCE(ic.anomalous_prepayment, 0)
	) >= GREATEST(sqlc.arg(minimum_signal_count)::int, 1)
	ORDER BY total_count DESC, COALESCE(cr.risk_score, 0) DESC, COALESCE(c.name_ru, ''), ic.bin, c.pid
	LIMIT sqlc.arg(limit_count)::bigint
	OFFSET sqlc.arg(offset_count)::bigint
)
SELECT
	COALESCE(p.bin, '')::text AS bin,
	COALESCE(p.name_ru, '')::text AS name_ru,
	COALESCE(p.full_name_ru, '')::text AS full_name_ru,
	COALESCE(p.name_kk, '')::text AS name_kk,
	COALESCE(p.full_name_kk, '')::text AS full_name_kk,
	COALESCE(p.pid, 0)::bigint AS pid,
	COALESCE(p.risk_score, 0)::int AS risk_score,
	COALESCE(p.risk_level, sqlc.arg(low_risk_label)::text)::text AS risk_level,
	COALESCE(p.contract_sum_increase, 0)::int AS contract_sum_increase,
	COALESCE(p.partnership_intensity, 0)::int AS partnership_intensity,
	COALESCE(p.accelerated_payments, 0)::int AS accelerated_payments,
	COALESCE(p.super_dumping, 0)::int AS super_dumping,
	COALESCE(p.minimal_dumping, 0)::int AS minimal_dumping,
	COALESCE(p.joint_bidders, 0)::int AS joint_bidders,
	COALESCE(p.anomalous_prices, 0)::int AS anomalous_prices,
	COALESCE(p.contract_fragmentation, 0)::int AS contract_fragmentation,
	COALESCE(p.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
	COALESCE(p.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
	COALESCE(p.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
	COALESCE(p.direct_award_concentration, 0)::int AS direct_award_concentration,
	COALESCE(p.repeated_need, 0)::int AS repeated_need,
	COALESCE(p.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
	COALESCE(p.payment_without_act, 0)::int AS payment_without_act,
	COALESCE(p.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
	COALESCE(p.anomalous_prepayment, 0)::int AS anomalous_prepayment,
	COALESCE(p.total_count, 0)::int AS total_count,
	t.cnt AS result_count,
	(p.bin IS NOT NULL)::boolean AS has_row
FROM total t
LEFT JOIN page p ON TRUE
ORDER BY p.total_count DESC, p.risk_score DESC, p.name_ru, p.bin, p.pid;

-- name: ListTopCompaniesByCount :many
WITH scoped_counts AS (
    SELECT bin, contract_sum_increase, partnership_intensity, accelerated_payments, super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs, joint_bidders_triples, anomalous_prices, contract_fragmentation, seasonal_year_end_spike, duplicate_plan_costs, unit_quantity_anomalies, direct_award_concentration, repeated_need, multi_supplier_fragmentation, payment_without_act, shared_supplier_contacts, anomalous_prepayment, total_count FROM analytics_company_indicator_counts WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin, COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_sum_increase')::int AS contract_sum_increase,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'partnership_intensity')::int AS partnership_intensity,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'accelerated_payments')::int AS accelerated_payments,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'super_dumping')::int AS super_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'minimal_dumping')::int AS minimal_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator IN ('joint_bidders_pairs','joint_bidders_triples'))::int AS joint_bidders,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_pairs')::int AS joint_bidders_pairs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_triples')::int AS joint_bidders_triples,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prices')::int AS anomalous_prices,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_fragmentation')::int AS contract_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'seasonal_year_end_spike')::int AS seasonal_year_end_spike,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'duplicate_plan_costs')::int AS duplicate_plan_costs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'unit_quantity_anomalies')::int AS unit_quantity_anomalies,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'direct_award_concentration')::int AS direct_award_concentration,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'repeated_need')::int AS repeated_need,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'multi_supplier_fragmentation')::int AS multi_supplier_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'payment_without_act')::int AS payment_without_act,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'shared_supplier_contacts')::int AS shared_supplier_contacts,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prepayment')::int AS anomalous_prepayment,
        COUNT(DISTINCT (indicator,signal_id))::int AS total_count
    FROM analytics_company_regional_signals WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), scoped_risk AS (
    SELECT company_bin, risk_score FROM mv_company_risk WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin AS company_bin, LEAST(100,GREATEST(0,ROUND(SUM(score_sum)::numeric / NULLIF(SUM(score_count),0) * 0.6 + MAX(score_max) * 0.4)))::int AS risk_score FROM analytics_company_regional_risk WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), eligible_bins AS MATERIALIZED (
	SELECT
		ic.bin,
		COALESCE(cr.risk_score, 0)::int AS risk_score,
		COALESCE(ic.contract_sum_increase, 0)::int AS contract_sum_increase,
		COALESCE(ic.partnership_intensity, 0)::int AS partnership_intensity,
		COALESCE(ic.accelerated_payments, 0)::int AS accelerated_payments,
		COALESCE(ic.super_dumping, 0)::int AS super_dumping,
		COALESCE(ic.minimal_dumping, 0)::int AS minimal_dumping,
		COALESCE(ic.joint_bidders, 0)::int AS joint_bidders,
		COALESCE(ic.anomalous_prices, 0)::int AS anomalous_prices,
		COALESCE(ic.contract_fragmentation, 0)::int AS contract_fragmentation,
		COALESCE(ic.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
		COALESCE(ic.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
		COALESCE(ic.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
		COALESCE(ic.direct_award_concentration, 0)::int AS direct_award_concentration,
		COALESCE(ic.repeated_need, 0)::int AS repeated_need,
		COALESCE(ic.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
		COALESCE(ic.payment_without_act, 0)::int AS payment_without_act,
		COALESCE(ic.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
		COALESCE(ic.anomalous_prepayment, 0)::int AS anomalous_prepayment,
		(CASE WHEN sqlc.arg(exclude_contract_sum_increase)::bool THEN 0 ELSE COALESCE(ic.contract_sum_increase, 0) END + CASE WHEN sqlc.arg(exclude_partnership_intensity)::bool THEN 0 ELSE COALESCE(ic.partnership_intensity, 0) END + CASE WHEN sqlc.arg(exclude_accelerated_payments)::bool THEN 0 ELSE COALESCE(ic.accelerated_payments, 0) END + CASE WHEN sqlc.arg(exclude_super_dumping)::bool THEN 0 ELSE COALESCE(ic.super_dumping, 0) END + CASE WHEN sqlc.arg(exclude_minimal_dumping)::bool THEN 0 ELSE COALESCE(ic.minimal_dumping, 0) END + CASE WHEN sqlc.arg(exclude_joint_bidders)::bool THEN 0 ELSE COALESCE(ic.joint_bidders, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prices)::bool THEN 0 ELSE COALESCE(ic.anomalous_prices, 0) END + CASE WHEN sqlc.arg(exclude_contract_fragmentation)::bool THEN 0 ELSE COALESCE(ic.contract_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_seasonal_year_end_spike)::bool THEN 0 ELSE COALESCE(ic.seasonal_year_end_spike, 0) END + CASE WHEN sqlc.arg(exclude_duplicate_plan_costs)::bool THEN 0 ELSE COALESCE(ic.duplicate_plan_costs, 0) END + CASE WHEN sqlc.arg(exclude_unit_quantity_anomalies)::bool THEN 0 ELSE COALESCE(ic.unit_quantity_anomalies, 0) END + CASE WHEN sqlc.arg(exclude_direct_award_concentration)::bool THEN 0 ELSE COALESCE(ic.direct_award_concentration, 0) END + CASE WHEN sqlc.arg(exclude_repeated_need)::bool THEN 0 ELSE COALESCE(ic.repeated_need, 0) END + CASE WHEN sqlc.arg(exclude_multi_supplier_fragmentation)::bool THEN 0 ELSE COALESCE(ic.multi_supplier_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_payment_without_act)::bool THEN 0 ELSE COALESCE(ic.payment_without_act, 0) END + CASE WHEN sqlc.arg(exclude_shared_supplier_contacts)::bool THEN 0 ELSE COALESCE(ic.shared_supplier_contacts, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prepayment)::bool THEN 0 ELSE COALESCE(ic.anomalous_prepayment, 0) END)::int AS total_count
	FROM scoped_counts ic
	LEFT JOIN scoped_risk cr ON cr.company_bin = ic.bin
	WHERE (CASE WHEN sqlc.arg(exclude_contract_sum_increase)::bool THEN 0 ELSE COALESCE(ic.contract_sum_increase, 0) END + CASE WHEN sqlc.arg(exclude_partnership_intensity)::bool THEN 0 ELSE COALESCE(ic.partnership_intensity, 0) END + CASE WHEN sqlc.arg(exclude_accelerated_payments)::bool THEN 0 ELSE COALESCE(ic.accelerated_payments, 0) END + CASE WHEN sqlc.arg(exclude_super_dumping)::bool THEN 0 ELSE COALESCE(ic.super_dumping, 0) END + CASE WHEN sqlc.arg(exclude_minimal_dumping)::bool THEN 0 ELSE COALESCE(ic.minimal_dumping, 0) END + CASE WHEN sqlc.arg(exclude_joint_bidders)::bool THEN 0 ELSE COALESCE(ic.joint_bidders, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prices)::bool THEN 0 ELSE COALESCE(ic.anomalous_prices, 0) END + CASE WHEN sqlc.arg(exclude_contract_fragmentation)::bool THEN 0 ELSE COALESCE(ic.contract_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_seasonal_year_end_spike)::bool THEN 0 ELSE COALESCE(ic.seasonal_year_end_spike, 0) END + CASE WHEN sqlc.arg(exclude_duplicate_plan_costs)::bool THEN 0 ELSE COALESCE(ic.duplicate_plan_costs, 0) END + CASE WHEN sqlc.arg(exclude_unit_quantity_anomalies)::bool THEN 0 ELSE COALESCE(ic.unit_quantity_anomalies, 0) END + CASE WHEN sqlc.arg(exclude_direct_award_concentration)::bool THEN 0 ELSE COALESCE(ic.direct_award_concentration, 0) END + CASE WHEN sqlc.arg(exclude_repeated_need)::bool THEN 0 ELSE COALESCE(ic.repeated_need, 0) END + CASE WHEN sqlc.arg(exclude_multi_supplier_fragmentation)::bool THEN 0 ELSE COALESCE(ic.multi_supplier_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_payment_without_act)::bool THEN 0 ELSE COALESCE(ic.payment_without_act, 0) END + CASE WHEN sqlc.arg(exclude_shared_supplier_contacts)::bool THEN 0 ELSE COALESCE(ic.shared_supplier_contacts, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prepayment)::bool THEN 0 ELSE COALESCE(ic.anomalous_prepayment, 0) END) >= GREATEST(sqlc.arg(minimum_signal_count)::int, 1)
), eligible_ids AS MATERIALIZED (
	SELECT bins.*, c.pid, COALESCE(c.name_ru, '') AS name_ru
	FROM eligible_bins bins
	INNER JOIN company c ON c.bin = bins.bin
), total AS (
	SELECT COUNT(*)::int AS cnt
	FROM eligible_ids
), page AS (
	SELECT *
	FROM eligible_ids
	ORDER BY total_count DESC, risk_score DESC, name_ru, bin, pid
	LIMIT sqlc.arg(limit_count)::bigint
	OFFSET sqlc.arg(offset_count)::bigint
)
SELECT
	COALESCE(p.bin, '')::text AS bin,
	COALESCE(company_page.name_ru, '')::text AS name_ru,
	COALESCE(company_page.full_name_ru, '')::text AS full_name_ru,
	COALESCE(company_page.name_kk, '')::text AS name_kk,
	COALESCE(company_page.full_name_kk, '')::text AS full_name_kk,
	COALESCE(p.pid, 0)::bigint AS pid,
	COALESCE(p.risk_score, 0)::int AS risk_score,
	CASE
		WHEN COALESCE(p.risk_score, 0) >= sqlc.arg(high_risk_threshold)::int THEN sqlc.arg(high_risk_label)::text
		WHEN COALESCE(p.risk_score, 0) >= sqlc.arg(medium_risk_threshold)::int THEN sqlc.arg(medium_risk_label)::text
		ELSE sqlc.arg(low_risk_label)::text
	END AS risk_level,
	COALESCE(p.contract_sum_increase, 0)::int AS contract_sum_increase,
	COALESCE(p.partnership_intensity, 0)::int AS partnership_intensity,
	COALESCE(p.accelerated_payments, 0)::int AS accelerated_payments,
	COALESCE(p.super_dumping, 0)::int AS super_dumping,
	COALESCE(p.minimal_dumping, 0)::int AS minimal_dumping,
	COALESCE(p.joint_bidders, 0)::int AS joint_bidders,
	COALESCE(p.anomalous_prices, 0)::int AS anomalous_prices,
	COALESCE(p.contract_fragmentation, 0)::int AS contract_fragmentation,
	COALESCE(p.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
	COALESCE(p.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
	COALESCE(p.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
	COALESCE(p.direct_award_concentration, 0)::int AS direct_award_concentration,
	COALESCE(p.repeated_need, 0)::int AS repeated_need,
	COALESCE(p.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
	COALESCE(p.payment_without_act, 0)::int AS payment_without_act,
	COALESCE(p.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
	COALESCE(p.anomalous_prepayment, 0)::int AS anomalous_prepayment,
	COALESCE(p.total_count, 0)::int AS total_count,
	t.cnt AS result_count,
	CASE WHEN p.bin IS NULL THEN FALSE ELSE TRUE END::boolean AS has_row
FROM total t
LEFT JOIN page p ON TRUE
LEFT JOIN company company_page ON company_page.pid = p.pid
ORDER BY p.total_count DESC, p.risk_score DESC, p.name_ru, p.bin, p.pid;

-- name: ListTopCompaniesByRisk :many
WITH scoped_counts AS (
    SELECT bin, contract_sum_increase, partnership_intensity, accelerated_payments, super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs, joint_bidders_triples, anomalous_prices, contract_fragmentation, seasonal_year_end_spike, duplicate_plan_costs, unit_quantity_anomalies, direct_award_concentration, repeated_need, multi_supplier_fragmentation, payment_without_act, shared_supplier_contacts, anomalous_prepayment, total_count FROM analytics_company_indicator_counts WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin, COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_sum_increase')::int AS contract_sum_increase,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'partnership_intensity')::int AS partnership_intensity,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'accelerated_payments')::int AS accelerated_payments,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'super_dumping')::int AS super_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'minimal_dumping')::int AS minimal_dumping,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator IN ('joint_bidders_pairs','joint_bidders_triples'))::int AS joint_bidders,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_pairs')::int AS joint_bidders_pairs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'joint_bidders_triples')::int AS joint_bidders_triples,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prices')::int AS anomalous_prices,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'contract_fragmentation')::int AS contract_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'seasonal_year_end_spike')::int AS seasonal_year_end_spike,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'duplicate_plan_costs')::int AS duplicate_plan_costs,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'unit_quantity_anomalies')::int AS unit_quantity_anomalies,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'direct_award_concentration')::int AS direct_award_concentration,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'repeated_need')::int AS repeated_need,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'multi_supplier_fragmentation')::int AS multi_supplier_fragmentation,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'payment_without_act')::int AS payment_without_act,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'shared_supplier_contacts')::int AS shared_supplier_contacts,
        COUNT(DISTINCT (indicator,signal_id)) FILTER (WHERE indicator = 'anomalous_prepayment')::int AS anomalous_prepayment,
        COUNT(DISTINCT (indicator,signal_id))::int AS total_count
    FROM analytics_company_regional_signals WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), scoped_risk AS (
    SELECT company_bin, risk_score FROM mv_company_risk WHERE sqlc.arg(has_all_regions)::bool
    UNION ALL
    SELECT bin AS company_bin, LEAST(100,GREATEST(0,ROUND(SUM(score_sum)::numeric / NULLIF(SUM(score_count),0) * 0.6 + MAX(score_max) * 0.4)))::int AS risk_score FROM analytics_company_regional_risk WHERE region_id = ANY(sqlc.arg(region_ids)::int[]) AND NOT sqlc.arg(has_all_regions)::bool GROUP BY bin
), eligible_bins AS NOT MATERIALIZED (
	SELECT
		ic.bin,
		COALESCE(ic.contract_sum_increase, 0)::int AS contract_sum_increase,
		COALESCE(ic.partnership_intensity, 0)::int AS partnership_intensity,
		COALESCE(ic.accelerated_payments, 0)::int AS accelerated_payments,
		COALESCE(ic.super_dumping, 0)::int AS super_dumping,
		COALESCE(ic.minimal_dumping, 0)::int AS minimal_dumping,
		COALESCE(ic.joint_bidders, 0)::int AS joint_bidders,
		COALESCE(ic.anomalous_prices, 0)::int AS anomalous_prices,
		COALESCE(ic.contract_fragmentation, 0)::int AS contract_fragmentation,
		COALESCE(ic.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
		COALESCE(ic.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
		COALESCE(ic.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
		COALESCE(ic.direct_award_concentration, 0)::int AS direct_award_concentration,
		COALESCE(ic.repeated_need, 0)::int AS repeated_need,
		COALESCE(ic.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
		COALESCE(ic.payment_without_act, 0)::int AS payment_without_act,
		COALESCE(ic.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
		COALESCE(ic.anomalous_prepayment, 0)::int AS anomalous_prepayment,
		(CASE WHEN sqlc.arg(exclude_contract_sum_increase)::bool THEN 0 ELSE COALESCE(ic.contract_sum_increase, 0) END + CASE WHEN sqlc.arg(exclude_partnership_intensity)::bool THEN 0 ELSE COALESCE(ic.partnership_intensity, 0) END + CASE WHEN sqlc.arg(exclude_accelerated_payments)::bool THEN 0 ELSE COALESCE(ic.accelerated_payments, 0) END + CASE WHEN sqlc.arg(exclude_super_dumping)::bool THEN 0 ELSE COALESCE(ic.super_dumping, 0) END + CASE WHEN sqlc.arg(exclude_minimal_dumping)::bool THEN 0 ELSE COALESCE(ic.minimal_dumping, 0) END + CASE WHEN sqlc.arg(exclude_joint_bidders)::bool THEN 0 ELSE COALESCE(ic.joint_bidders, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prices)::bool THEN 0 ELSE COALESCE(ic.anomalous_prices, 0) END + CASE WHEN sqlc.arg(exclude_contract_fragmentation)::bool THEN 0 ELSE COALESCE(ic.contract_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_seasonal_year_end_spike)::bool THEN 0 ELSE COALESCE(ic.seasonal_year_end_spike, 0) END + CASE WHEN sqlc.arg(exclude_duplicate_plan_costs)::bool THEN 0 ELSE COALESCE(ic.duplicate_plan_costs, 0) END + CASE WHEN sqlc.arg(exclude_unit_quantity_anomalies)::bool THEN 0 ELSE COALESCE(ic.unit_quantity_anomalies, 0) END + CASE WHEN sqlc.arg(exclude_direct_award_concentration)::bool THEN 0 ELSE COALESCE(ic.direct_award_concentration, 0) END + CASE WHEN sqlc.arg(exclude_repeated_need)::bool THEN 0 ELSE COALESCE(ic.repeated_need, 0) END + CASE WHEN sqlc.arg(exclude_multi_supplier_fragmentation)::bool THEN 0 ELSE COALESCE(ic.multi_supplier_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_payment_without_act)::bool THEN 0 ELSE COALESCE(ic.payment_without_act, 0) END + CASE WHEN sqlc.arg(exclude_shared_supplier_contacts)::bool THEN 0 ELSE COALESCE(ic.shared_supplier_contacts, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prepayment)::bool THEN 0 ELSE COALESCE(ic.anomalous_prepayment, 0) END)::int AS total_count
	FROM scoped_counts ic
	WHERE (CASE WHEN sqlc.arg(exclude_contract_sum_increase)::bool THEN 0 ELSE COALESCE(ic.contract_sum_increase, 0) END + CASE WHEN sqlc.arg(exclude_partnership_intensity)::bool THEN 0 ELSE COALESCE(ic.partnership_intensity, 0) END + CASE WHEN sqlc.arg(exclude_accelerated_payments)::bool THEN 0 ELSE COALESCE(ic.accelerated_payments, 0) END + CASE WHEN sqlc.arg(exclude_super_dumping)::bool THEN 0 ELSE COALESCE(ic.super_dumping, 0) END + CASE WHEN sqlc.arg(exclude_minimal_dumping)::bool THEN 0 ELSE COALESCE(ic.minimal_dumping, 0) END + CASE WHEN sqlc.arg(exclude_joint_bidders)::bool THEN 0 ELSE COALESCE(ic.joint_bidders, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prices)::bool THEN 0 ELSE COALESCE(ic.anomalous_prices, 0) END + CASE WHEN sqlc.arg(exclude_contract_fragmentation)::bool THEN 0 ELSE COALESCE(ic.contract_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_seasonal_year_end_spike)::bool THEN 0 ELSE COALESCE(ic.seasonal_year_end_spike, 0) END + CASE WHEN sqlc.arg(exclude_duplicate_plan_costs)::bool THEN 0 ELSE COALESCE(ic.duplicate_plan_costs, 0) END + CASE WHEN sqlc.arg(exclude_unit_quantity_anomalies)::bool THEN 0 ELSE COALESCE(ic.unit_quantity_anomalies, 0) END + CASE WHEN sqlc.arg(exclude_direct_award_concentration)::bool THEN 0 ELSE COALESCE(ic.direct_award_concentration, 0) END + CASE WHEN sqlc.arg(exclude_repeated_need)::bool THEN 0 ELSE COALESCE(ic.repeated_need, 0) END + CASE WHEN sqlc.arg(exclude_multi_supplier_fragmentation)::bool THEN 0 ELSE COALESCE(ic.multi_supplier_fragmentation, 0) END + CASE WHEN sqlc.arg(exclude_payment_without_act)::bool THEN 0 ELSE COALESCE(ic.payment_without_act, 0) END + CASE WHEN sqlc.arg(exclude_shared_supplier_contacts)::bool THEN 0 ELSE COALESCE(ic.shared_supplier_contacts, 0) END + CASE WHEN sqlc.arg(exclude_anomalous_prepayment)::bool THEN 0 ELSE COALESCE(ic.anomalous_prepayment, 0) END) >= GREATEST(sqlc.arg(minimum_signal_count)::int, 1)
), total AS MATERIALIZED (
	SELECT
		COUNT(*)::int AS cnt,
		COUNT(*) FILTER (WHERE COALESCE(cr.risk_score, 0) > 0)::bigint AS positive_count
	FROM eligible_bins bins
	INNER JOIN company c ON c.bin = bins.bin
	LEFT JOIN scoped_risk cr ON cr.company_bin = bins.bin
), positive_page AS MATERIALIZED (
	SELECT
		bins.*,
		cr.risk_score::int AS risk_score,
		c.pid,
		COALESCE(c.name_ru, '') AS name_ru,
		COALESCE(c.full_name_ru, '') AS full_name_ru,
		COALESCE(c.name_kk, '') AS name_kk,
		COALESCE(c.full_name_kk, '') AS full_name_kk
	FROM scoped_risk cr
	INNER JOIN eligible_bins bins ON bins.bin = cr.company_bin
	INNER JOIN company c ON c.bin = bins.bin
	WHERE cr.risk_score > 0
	ORDER BY cr.risk_score DESC, bins.total_count DESC, COALESCE(c.name_ru, ''), bins.bin, c.pid
	LIMIT GREATEST(
		LEAST(
			sqlc.arg(limit_count)::bigint,
			(SELECT positive_count FROM total) - sqlc.arg(offset_count)::bigint
		),
		0
	)
	OFFSET LEAST(sqlc.arg(offset_count)::bigint, (SELECT positive_count FROM total))
), zero_page AS MATERIALIZED (
	SELECT
		bins.*,
		COALESCE(cr.risk_score, 0)::int AS risk_score,
		c.pid,
		COALESCE(c.name_ru, '') AS name_ru,
		COALESCE(c.full_name_ru, '') AS full_name_ru,
		COALESCE(c.name_kk, '') AS name_kk,
		COALESCE(c.full_name_kk, '') AS full_name_kk
	FROM eligible_bins bins
	INNER JOIN company c ON c.bin = bins.bin
	LEFT JOIN scoped_risk cr ON cr.company_bin = bins.bin
	WHERE COALESCE(cr.risk_score, 0) <= 0
	ORDER BY bins.total_count DESC, COALESCE(c.name_ru, ''), bins.bin, c.pid
	LIMIT GREATEST(sqlc.arg(limit_count)::bigint - (SELECT COUNT(*) FROM positive_page), 0)
	OFFSET GREATEST(
		sqlc.arg(offset_count)::bigint - (SELECT positive_count FROM total),
		0
	)
), page AS MATERIALIZED (
	SELECT * FROM positive_page
	UNION ALL
	SELECT * FROM zero_page
)
SELECT
	COALESCE(p.bin, '')::text AS bin,
	COALESCE(p.name_ru, '')::text AS name_ru,
	COALESCE(p.full_name_ru, '')::text AS full_name_ru,
	COALESCE(p.name_kk, '')::text AS name_kk,
	COALESCE(p.full_name_kk, '')::text AS full_name_kk,
	COALESCE(p.pid, 0)::bigint AS pid,
	COALESCE(p.risk_score, 0)::int AS risk_score,
	CASE
		WHEN COALESCE(p.risk_score, 0) >= sqlc.arg(high_risk_threshold)::int THEN sqlc.arg(high_risk_label)::text
		WHEN COALESCE(p.risk_score, 0) >= sqlc.arg(medium_risk_threshold)::int THEN sqlc.arg(medium_risk_label)::text
		ELSE sqlc.arg(low_risk_label)::text
	END AS risk_level,
	COALESCE(p.contract_sum_increase, 0)::int AS contract_sum_increase,
	COALESCE(p.partnership_intensity, 0)::int AS partnership_intensity,
	COALESCE(p.accelerated_payments, 0)::int AS accelerated_payments,
	COALESCE(p.super_dumping, 0)::int AS super_dumping,
	COALESCE(p.minimal_dumping, 0)::int AS minimal_dumping,
	COALESCE(p.joint_bidders, 0)::int AS joint_bidders,
	COALESCE(p.anomalous_prices, 0)::int AS anomalous_prices,
	COALESCE(p.contract_fragmentation, 0)::int AS contract_fragmentation,
	COALESCE(p.seasonal_year_end_spike, 0)::int AS seasonal_year_end_spike,
	COALESCE(p.duplicate_plan_costs, 0)::int AS duplicate_plan_costs,
	COALESCE(p.unit_quantity_anomalies, 0)::int AS unit_quantity_anomalies,
	COALESCE(p.direct_award_concentration, 0)::int AS direct_award_concentration,
	COALESCE(p.repeated_need, 0)::int AS repeated_need,
	COALESCE(p.multi_supplier_fragmentation, 0)::int AS multi_supplier_fragmentation,
	COALESCE(p.payment_without_act, 0)::int AS payment_without_act,
	COALESCE(p.shared_supplier_contacts, 0)::int AS shared_supplier_contacts,
	COALESCE(p.anomalous_prepayment, 0)::int AS anomalous_prepayment,
	COALESCE(p.total_count, 0)::int AS total_count,
	t.cnt AS result_count,
	(p.bin IS NOT NULL)::boolean AS has_row
FROM total t
LEFT JOIN page p ON TRUE
ORDER BY p.risk_score DESC, p.total_count DESC, p.name_ru, p.bin, p.pid;

-- name: ListActiveStandaloneIndicatorCounts :many
SELECT active_indicators.indicator, active_indicators.year, COUNT(*)::int AS count
FROM (
    SELECT sqlc.arg('seasonal_indicator')::text AS indicator, seasonal.year
    FROM indicators.seasonal_year_end_spike seasonal
    WHERE seasonal.hidden = false
        AND (seasonal.customer_bin = sqlc.arg('bin') OR seasonal.supplier_bin = sqlc.arg('bin'))
    UNION ALL
    SELECT sqlc.arg('duplicate_indicator')::text, duplicate.year
    FROM indicators.duplicate_plan_costs duplicate
    WHERE duplicate.hidden = false
        AND (duplicate.customer_bin = sqlc.arg('bin') OR duplicate.supplier_bin = sqlc.arg('bin'))
    UNION ALL
    SELECT sqlc.arg('unit_quantity_indicator')::text, unit_quantity.year
    FROM indicators.unit_quantity_anomalies unit_quantity
    WHERE unit_quantity.hidden = false
        AND (unit_quantity.customer_bin = sqlc.arg('bin') OR unit_quantity.supplier_bin = sqlc.arg('bin'))
	UNION ALL SELECT 'direct_award_concentration', fin_year
	FROM indicators.direct_award_concentration WHERE hidden = false
		AND (customer_bin = sqlc.arg('bin') OR supplier_bin = sqlc.arg('bin'))
	UNION ALL SELECT 'repeated_need', year FROM indicators.repeated_need
	WHERE hidden = false AND (customer_bin = sqlc.arg('bin') OR EXISTS (
		SELECT 1 FROM unnest(contract_ids) contract_id JOIN contracts contract
			ON contract.id = contract_id AND contract.id = contract.root_id AND contract.parent_id = 0
		WHERE contract.customer_bin = sqlc.arg('bin') OR contract.supplier_bin = sqlc.arg('bin')
	))
	UNION ALL SELECT 'multi_supplier_fragmentation', year FROM indicators.multi_supplier_fragmentation
	WHERE hidden = false AND (customer_bin = sqlc.arg('bin') OR EXISTS (
		SELECT 1 FROM unnest(contract_ids) contract_id JOIN contracts contract
			ON contract.id = contract_id AND contract.id = contract.root_id AND contract.parent_id = 0
		WHERE contract.customer_bin = sqlc.arg('bin') OR contract.supplier_bin = sqlc.arg('bin')
	))
	UNION ALL SELECT 'payment_without_act', fin_year FROM indicators.payment_without_act
	WHERE hidden = false AND (customer_bin = sqlc.arg('bin') OR supplier_bin = sqlc.arg('bin'))
	UNION ALL SELECT 'shared_supplier_contacts', 0 FROM indicators.shared_supplier_contacts
	WHERE hidden = false AND supplier_bin = sqlc.arg('bin')
	UNION ALL SELECT 'anomalous_prepayment', fin_year FROM indicators.anomalous_prepayment
	WHERE hidden = false AND (customer_bin = sqlc.arg('bin') OR supplier_bin = sqlc.arg('bin'))
) active_indicators
WHERE active_indicators.indicator = ANY(sqlc.arg('accessible_indicators')::text[])
GROUP BY active_indicators.indicator, active_indicators.year;

-- name: ListRoadmapCompanyAppearances :many
WITH rows AS (
	SELECT 'direct_award_concentration'::text indicator, id, customer_bin, supplier_bin, NULL::text participant_bin,
		fin_year AS year, calculated_at FROM indicators.direct_award_concentration WHERE hidden = false
	UNION ALL SELECT 'repeated_need', source.id, source.customer_bin,
		CASE WHEN participant.bin <> source.customer_bin THEN participant.bin ELSE '' END,
		participant.bin, source.year, source.calculated_at
	FROM indicators.repeated_need source
	CROSS JOIN LATERAL (
		SELECT DISTINCT bin FROM (
			SELECT source.customer_bin AS bin
			UNION ALL SELECT contract.customer_bin FROM unnest(source.contract_ids) contract_id
			JOIN contracts contract ON contract.id = contract_id AND contract.id = contract.root_id AND contract.parent_id = 0
			UNION ALL SELECT contract.supplier_bin FROM unnest(source.contract_ids) contract_id
			JOIN contracts contract ON contract.id = contract_id AND contract.id = contract.root_id AND contract.parent_id = 0
		) participants WHERE bin <> ''
	) participant WHERE source.hidden = false
	UNION ALL SELECT 'multi_supplier_fragmentation', source.id, source.customer_bin,
		CASE WHEN participant.bin <> source.customer_bin THEN participant.bin ELSE '' END,
		participant.bin, source.year, source.calculated_at
	FROM indicators.multi_supplier_fragmentation source
	CROSS JOIN LATERAL (
		SELECT DISTINCT bin FROM (
			SELECT source.customer_bin AS bin
			UNION ALL SELECT contract.customer_bin FROM unnest(source.contract_ids) contract_id
			JOIN contracts contract ON contract.id = contract_id AND contract.id = contract.root_id AND contract.parent_id = 0
			UNION ALL SELECT contract.supplier_bin FROM unnest(source.contract_ids) contract_id
			JOIN contracts contract ON contract.id = contract_id AND contract.id = contract.root_id AND contract.parent_id = 0
		) participants WHERE bin <> ''
	) participant WHERE source.hidden = false
	UNION ALL SELECT 'payment_without_act', id, customer_bin, supplier_bin, NULL::text, fin_year, calculated_at
	FROM indicators.payment_without_act WHERE hidden = false
	UNION ALL SELECT 'shared_supplier_contacts', id, ''::text, supplier_bin, NULL::text, 0::int, calculated_at
	FROM indicators.shared_supplier_contacts WHERE hidden = false
	UNION ALL SELECT 'anomalous_prepayment', id, customer_bin, supplier_bin, NULL::text, fin_year, calculated_at
	FROM indicators.anomalous_prepayment WHERE hidden = false
)
SELECT id, customer_bin, supplier_bin, year, calculated_at::text AS calculated_at
FROM rows
WHERE (sqlc.arg(has_all_regions)::bool OR EXISTS (SELECT 1 FROM analytics_company_regional_signals scope WHERE scope.bin = sqlc.arg(bin)::text AND scope.indicator = rows.indicator AND scope.signal_id = rows.id AND (sqlc.arg(year)::int = 0 OR scope.year = sqlc.arg(year)::int) AND scope.region_id = ANY(sqlc.arg(region_ids)::int[])))
	AND indicator = sqlc.arg(indicator)::text
	AND (customer_bin = sqlc.arg(bin)::text OR supplier_bin = sqlc.arg(bin)::text
		OR participant_bin = sqlc.arg(bin)::text)
	AND (sqlc.arg(year)::int = 0 OR year = sqlc.arg(year)::int OR year = 0)
ORDER BY year DESC, id
LIMIT NULLIF(sqlc.arg(limit_count)::bigint, 0) OFFSET sqlc.arg(offset_count)::bigint;

-- name: ListSeasonalYearEndSpikeAppearances :many
SELECT id, customer_bin, supplier_bin, year, calculated_at::text AS calculated_at
FROM indicators.seasonal_year_end_spike
WHERE hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR region_id = ANY(sqlc.arg(region_ids)::int[]))
    AND (customer_bin = sqlc.arg('bin') OR supplier_bin = sqlc.arg('bin'))
    AND (sqlc.arg('year')::int = 0 OR year = sqlc.arg('year'))
ORDER BY year DESC, id ASC
LIMIT NULLIF(sqlc.arg('limit_count')::bigint, 0)
OFFSET sqlc.arg('offset_count')::bigint;

-- name: ListDuplicatePlanCostsAppearances :many
SELECT id, customer_bin, supplier_bin, year, calculated_at::text AS calculated_at
FROM indicators.duplicate_plan_costs
WHERE hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR region_id = ANY(sqlc.arg(region_ids)::int[]))
    AND (customer_bin = sqlc.arg('bin') OR supplier_bin = sqlc.arg('bin'))
    AND (sqlc.arg('year')::int = 0 OR year = sqlc.arg('year'))
ORDER BY year DESC, id ASC
LIMIT NULLIF(sqlc.arg('limit_count')::bigint, 0)
OFFSET sqlc.arg('offset_count')::bigint;

-- name: ListUnitQuantityAnomalyAppearances :many
SELECT id, customer_bin, supplier_bin, year, calculated_at::text AS calculated_at
FROM indicators.unit_quantity_anomalies
WHERE hidden = false
	AND (sqlc.arg(has_all_regions)::bool OR region_id = ANY(sqlc.arg(region_ids)::int[]))
    AND (customer_bin = sqlc.arg('bin') OR supplier_bin = sqlc.arg('bin'))
    AND (sqlc.arg('year')::int = 0 OR year = sqlc.arg('year'))
ORDER BY year DESC, id ASC
LIMIT NULLIF(sqlc.arg('limit_count')::bigint, 0)
OFFSET sqlc.arg('offset_count')::bigint;

-- name: ListAccessibleAdminGatedIndicators :many
SELECT indicator
FROM indicator_access_flags
WHERE indicator = ANY(sqlc.arg('indicators')::text[])
    AND enabled
    AND (CARDINALITY(allowed_role_ids) = 0 OR allowed_role_ids && sqlc.arg('role_ids')::integer[]);

-- name: ListCompanyRiskMaterializedViewStatus :many
WITH required(view_name, index_name) AS (
	SELECT views.view_name, indexes.index_name
	FROM UNNEST(sqlc.arg('view_names')::text[]) WITH ORDINALITY AS views(view_name, position)
	INNER JOIN UNNEST(sqlc.arg('index_names')::text[]) WITH ORDINALITY AS indexes(index_name, position)
		USING (position)
)
SELECT
	required.view_name::text AS matviewname,
	required.index_name::text AS indexname,
	COALESCE(c.relkind = 'm', FALSE)::boolean AS is_materialized_view,
	COALESCE(c.relispopulated, FALSE)::boolean AS ispopulated,
	EXISTS (
		SELECT 1
		FROM pg_catalog.pg_index i
		INNER JOIN pg_catalog.pg_class idx ON idx.oid = i.indexrelid
		INNER JOIN pg_catalog.pg_namespace idx_namespace ON idx_namespace.oid = idx.relnamespace
		INNER JOIN pg_catalog.pg_am access_method ON access_method.oid = idx.relam
		WHERE i.indrelid = c.oid
			AND idx_namespace.nspname = sqlc.arg('schema_name')
			AND idx.relname = required.index_name
			AND idx.relkind = 'i'
			AND access_method.amname = 'btree'
			AND i.indisunique
			AND i.indisvalid
			AND i.indisready
			AND i.indpred IS NULL
			AND i.indexprs IS NULL
			AND i.indnkeyatts = CASE required.view_name
				WHEN 'mv_company_risk' THEN 1
				WHEN 'mv_company_risk_trend' THEN 2
				ELSE 0
			END
			AND i.indnatts = i.indnkeyatts
			AND NOT EXISTS (
				SELECT 1
				FROM UNNEST(CASE required.view_name
					WHEN 'mv_company_risk' THEN ARRAY['company_bin']::text[]
					WHEN 'mv_company_risk_trend' THEN ARRAY['company_bin', 'period']::text[]
					ELSE ARRAY[]::text[]
				END) WITH ORDINALITY AS expected_key(column_name, position)
				LEFT JOIN pg_catalog.pg_attribute key_attribute
					ON key_attribute.attrelid = i.indrelid
					AND key_attribute.attnum = i.indkey[expected_key.position::integer - 1]
					AND NOT key_attribute.attisdropped
				WHERE key_attribute.attname IS DISTINCT FROM expected_key.column_name
			)
	)::boolean AS has_exact_ready_unique_index
FROM required
LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = sqlc.arg('schema_name')
LEFT JOIN pg_catalog.pg_class c
	ON c.relnamespace = n.oid
	AND c.relname = required.view_name
ORDER BY required.view_name;

-- name: ListRegionalCompanyIndicatorCounts :many
SELECT indicator, COALESCE(year,-1)::int AS year, COUNT(DISTINCT signal_id)::int AS count
FROM analytics_company_regional_signals
WHERE bin = sqlc.arg(bin)::text AND region_id = ANY(sqlc.arg(region_ids)::int[])
GROUP BY GROUPING SETS ((indicator,year),(indicator));

-- name: GetRegionalCompanyRiskSummary :one
SELECT COALESCE(LEAST(100,GREATEST(0,ROUND(SUM(score_sum)::numeric / NULLIF(SUM(score_count),0)*0.6+MAX(score_max)*0.4))),0)::int AS risk_score,
 COALESCE(SUM(contracts_count),0)::int AS suspicious_contracts_count,
 COALESCE(SUM(high_count),0)::int AS high_risk_contracts_count,
 COALESCE(SUM(medium_count),0)::int AS medium_risk_contracts_count,
 COALESCE(SUM(low_count),0)::int AS low_risk_contracts_count
FROM analytics_company_regional_risk
WHERE bin = sqlc.arg(bin)::text AND (sqlc.arg(year)::int = 0 OR year = sqlc.arg(year)::int)
 AND region_id = ANY(sqlc.arg(region_ids)::int[]);

-- name: ListRegionalCompanyRiskTrend :many
SELECT TO_CHAR(period,'YYYY-MM')::text AS period,
 COALESCE(LEAST(100,GREATEST(0,ROUND(SUM(score_sum)::numeric / NULLIF(SUM(score_count),0)*0.6+MAX(score_max)*0.4))),0)::int AS risk_score,
 COALESCE(SUM(contracts_count),0)::int AS contracts_count
FROM analytics_company_regional_risk_history
WHERE bin = sqlc.arg(bin)::text AND (sqlc.arg(year)::int = 0 OR year = sqlc.arg(year)::int)
 AND region_id = ANY(sqlc.arg(region_ids)::int[])
 AND period >= DATE_TRUNC('month', NOW()) - sqlc.arg(risk_trend_window)::text::interval
GROUP BY period ORDER BY period;
