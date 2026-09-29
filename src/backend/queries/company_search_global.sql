-- National searches use indexed projections directly. Regional UNION branches
-- hide index ordering and uniqueness from PostgreSQL even for unrestricted users.
-- The repository selects these queries only for authenticated all-region access.

-- name: SearchCompaniesByExactBinGlobal :many
WITH scoped_counts AS NOT MATERIALIZED (
 SELECT * FROM analytics_company_indicator_counts
), scoped_risk AS NOT MATERIALIZED (
 SELECT company_bin, risk_score FROM mv_company_risk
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
			WHEN cr.risk_score IS NULL THEN ''::text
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
	COALESCE(p.risk_level, '')::text AS risk_level,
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

-- name: SearchCompaniesByBinPrefixGlobal :many
WITH scoped_counts AS NOT MATERIALIZED (
 SELECT * FROM analytics_company_indicator_counts
), scoped_risk AS NOT MATERIALIZED (
 SELECT company_bin, risk_score FROM mv_company_risk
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
			WHEN cr.risk_score IS NULL THEN ''::text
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
	COALESCE(p.risk_level, '')::text AS risk_level,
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

-- name: SearchCompaniesByNameGlobal :many
WITH scoped_counts AS NOT MATERIALIZED (
 SELECT * FROM analytics_company_indicator_counts
), scoped_risk AS NOT MATERIALIZED (
 SELECT company_bin, risk_score FROM mv_company_risk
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
			WHEN cr.risk_score IS NULL THEN ''::text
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
	COALESCE(p.risk_level, '')::text AS risk_level,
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

-- name: ListTopCompaniesByCountNoExclusionsGlobal :many
WITH scoped_counts AS NOT MATERIALIZED (
 SELECT * FROM analytics_company_indicator_counts
), scoped_risk AS NOT MATERIALIZED (
 SELECT company_bin, risk_score FROM mv_company_risk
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
			WHEN cr.risk_score IS NULL THEN ''::text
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
	COALESCE(p.risk_level, '')::text AS risk_level,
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

-- name: ListTopCompaniesByCountWithoutContractSumIncreaseGlobal :many
WITH scoped_counts AS NOT MATERIALIZED (
 SELECT * FROM analytics_company_indicator_counts
), scoped_risk AS NOT MATERIALIZED (
 SELECT company_bin, risk_score FROM mv_company_risk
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
			WHEN cr.risk_score IS NULL THEN ''::text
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
	COALESCE(p.risk_level, '')::text AS risk_level,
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

-- name: ListTopCompaniesByCountGlobal :many
WITH scoped_counts AS NOT MATERIALIZED (
 SELECT * FROM analytics_company_indicator_counts
), scoped_risk AS NOT MATERIALIZED (
 SELECT company_bin, risk_score FROM mv_company_risk
), eligible_bins AS MATERIALIZED (
	SELECT
		ic.bin,
		COALESCE(cr.risk_score, 0)::int AS risk_score,
		(cr.risk_score IS NOT NULL) AS has_risk,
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
		WHEN NOT COALESCE(p.has_risk, false) THEN ''::text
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

-- name: ListTopCompaniesByRiskGlobal :many
WITH scoped_counts AS NOT MATERIALIZED (
 SELECT * FROM analytics_company_indicator_counts
), scoped_risk AS NOT MATERIALIZED (
 SELECT company_bin, risk_score FROM mv_company_risk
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
		cr.risk_score::int AS risk_score,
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
		WHEN p.risk_score IS NULL THEN ''::text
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
ORDER BY COALESCE(p.risk_score, 0) DESC, p.total_count DESC, p.name_ru, p.bin, p.pid;
