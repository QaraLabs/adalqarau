-- name: SetAnalyticsStatementTimeout :exec
SELECT set_config('statement_timeout', sqlc.arg(value)::text, true);

-- name: SetAnalyticsWorkMem :exec
SELECT set_config('work_mem', sqlc.arg(value)::text, true);

-- name: SetAnalyticsJIT :exec
SELECT set_config('jit', sqlc.arg(value)::text, true);

-- name: HasAnyAnalyticsData :one
SELECT (
	EXISTS (SELECT 1 FROM analytics_market_stats LIMIT 1)
	OR EXISTS (SELECT 1 FROM analytics_regional_trends LIMIT 1)
	OR EXISTS (SELECT 1 FROM analytics_tender_competition LIMIT 1)
	OR EXISTS (SELECT 1 FROM analytics_participant_distribution LIMIT 1)
	OR EXISTS (SELECT 1 FROM analytics_indicators_by_year LIMIT 1)
	OR EXISTS (SELECT 1 FROM analytics_indicators_by_region LIMIT 1)
	OR EXISTS (SELECT 1 FROM analytics_partnership_by_trade_method LIMIT 1)
	OR EXISTS (SELECT 1 FROM analytics_company_indicator_counts LIMIT 1)
	OR EXISTS (SELECT 1 FROM analytics_company_indicator_yearly_counts LIMIT 1)
) AS has_data;

-- name: TruncateAnalyticsMarketStats :exec
DELETE FROM analytics_market_stats;

-- name: RefreshAnalyticsMarketStats :exec
WITH yearly_contracts AS (
	SELECT
		c.fin_year,
		COUNT(*) AS contract_count,
		COUNT(DISTINCT supplier_bin) AS unique_suppliers,
		COUNT(DISTINCT customer_bin) AS unique_customers,
		COUNT(*) FILTER (
			WHERE c.contract_sum >= sqlc.arg(indicator_sum_threshold) OR c.fakt_sum >= sqlc.arg(indicator_sum_threshold)
		) AS contracts_10m_count,
		COUNT(*) FILTER (
			WHERE c.fakt_trade_name ILIKE ANY(sqlc.arg(direct_procurement_patterns)::text[])
		) AS direct_contracts_count,
		COUNT(DISTINCT (c.customer_bin, c.supplier_bin)) FILTER (
			WHERE c.customer_bin IS NOT NULL AND c.supplier_bin IS NOT NULL
		) AS unique_pairs_count
	FROM contracts c
	WHERE c.fin_year >= sqlc.arg(min_year) AND c.fin_year <= sqlc.arg(max_year)
	GROUP BY c.fin_year
),
yearly_items AS (
	SELECT
		c.fin_year,
		COUNT(*) AS items_100k_count
	FROM contract_plans cp
	JOIN contracts c ON c.id = cp.contract_id
	WHERE cp.price >= sqlc.arg(anomalous_price_min_price)
		AND c.fin_year >= sqlc.arg(min_year)
		AND c.fin_year <= sqlc.arg(max_year)
	GROUP BY c.fin_year
)
INSERT INTO analytics_market_stats (
	fin_year,
	contract_count,
	unique_suppliers,
	unique_customers,
	contracts_10m_count,
	direct_contracts_count,
	items_100k_count,
	unique_pairs_count,
	updated_at
)
SELECT
	yc.fin_year,
	yc.contract_count,
	yc.unique_suppliers,
	yc.unique_customers,
	yc.contracts_10m_count,
	yc.direct_contracts_count,
	COALESCE(yi.items_100k_count, 0),
	yc.unique_pairs_count,
	NOW()
FROM yearly_contracts yc
LEFT JOIN yearly_items yi ON yi.fin_year = yc.fin_year
;

-- name: TruncateAnalyticsRegionalTrends :exec
DELETE FROM analytics_regional_trends;

-- name: RefreshAnalyticsRegionalTrends :exec
WITH contracts_agg AS (
	SELECT
		c.region_id,
		c.fin_year,
		COUNT(*) AS contracts_count,
		COUNT(*) FILTER (
			WHERE c.contract_sum >= sqlc.arg(indicator_sum_threshold) OR c.fakt_sum >= sqlc.arg(indicator_sum_threshold)
		) AS contracts_10m_count,
		COUNT(*) FILTER (
			WHERE c.fakt_trade_name ILIKE ANY(sqlc.arg(direct_procurement_patterns)::text[])
		) AS direct_contracts_count,
		COUNT(DISTINCT (c.customer_bin, c.supplier_bin)) FILTER (
			WHERE c.customer_bin IS NOT NULL
				AND c.supplier_bin IS NOT NULL
		) AS unique_pairs_count
	FROM contracts c
	WHERE c.region_id > 0
		AND c.fin_year >= sqlc.arg(min_year)
		AND c.fin_year <= sqlc.arg(max_year)
	GROUP BY c.region_id, c.fin_year
),
items_agg AS (
	SELECT
		c.region_id,
		c.fin_year,
		COUNT(*) AS items_100k_count
	FROM contract_plans cp
	JOIN contracts c ON c.id = cp.contract_id
	WHERE c.region_id > 0
		AND cp.price >= sqlc.arg(anomalous_price_min_price)
		AND c.fin_year >= sqlc.arg(min_year)
		AND c.fin_year <= sqlc.arg(max_year)
	GROUP BY c.region_id, c.fin_year
)
INSERT INTO analytics_regional_trends (
	region_id,
	fin_year,
	contracts_count,
	contracts_10m_count,
	direct_contracts_count,
	items_100k_count,
	unique_pairs_count,
	updated_at
)
SELECT
	ca.region_id,
	ca.fin_year,
	ca.contracts_count,
	ca.contracts_10m_count,
	ca.direct_contracts_count,
	COALESCE(ia.items_100k_count, 0),
	ca.unique_pairs_count,
	NOW()
FROM contracts_agg ca
LEFT JOIN items_agg ia
	ON ia.region_id = ca.region_id
	AND ia.fin_year = ca.fin_year
;

-- name: TruncateAnalyticsTenderCompetition :exec
DELETE FROM analytics_tender_competition;

-- name: RefreshAnalyticsTenderCompetition :exec
WITH tender_participant_counts AS (
	SELECT
		trd_buy_id,
		COUNT(DISTINCT supplier_bin) AS participant_count
	FROM tender_participants
	GROUP BY trd_buy_id
),
tender_years AS (
	SELECT
		trd_buy_id,
		c.fin_year,
		BOOL_OR(c.fakt_trade_name = ANY(sqlc.arg(direct_procurement_methods)::text[])) AS has_direct_procurement
	FROM contracts c
	WHERE trd_buy_id > 0
		AND c.fin_year >= sqlc.arg(min_year)
		AND c.fin_year <= sqlc.arg(max_year)
	GROUP BY trd_buy_id, c.fin_year
),
	agg AS (
	SELECT
		ty.fin_year,
		AVG(COALESCE(tpc.participant_count, 1)::numeric) AS avg_participants_all,
		COUNT(*) AS total_tenders_all,
		AVG(COALESCE(tpc.participant_count, 1)::numeric) FILTER (WHERE NOT ty.has_direct_procurement) AS avg_participants_non_direct,
		COUNT(*) FILTER (WHERE NOT ty.has_direct_procurement) AS total_tenders_non_direct
	FROM tender_years ty
	LEFT JOIN tender_participant_counts tpc ON tpc.trd_buy_id = ty.trd_buy_id
	GROUP BY ty.fin_year
)
INSERT INTO analytics_tender_competition (
	exclude_direct_procurement,
	fin_year,
	avg_participants,
	total_tenders,
	updated_at
)
SELECT
	FALSE,
	agg.fin_year,
	COALESCE(avg_participants_all, 1),
	total_tenders_all,
	NOW()
FROM agg
UNION ALL
SELECT
	TRUE,
	agg.fin_year,
	COALESCE(avg_participants_non_direct, 1),
	total_tenders_non_direct,
	NOW()
FROM agg
;

-- name: TruncateAnalyticsParticipantDistribution :exec
DELETE FROM analytics_participant_distribution;

-- name: RefreshAnalyticsParticipantDistribution :exec
WITH tender_counts AS (
	SELECT
		trd_buy_id,
		COUNT(DISTINCT supplier_bin) AS participant_count
	FROM tender_participants
	GROUP BY trd_buy_id
),
tender_flags AS (
	SELECT
		trd_buy_id,
		BOOL_OR(fakt_trade_name = ANY(sqlc.arg(direct_procurement_methods)::text[])) AS has_direct_procurement
	FROM contracts
	WHERE trd_buy_id > 0
	GROUP BY trd_buy_id
),
prepared AS (
	SELECT
		LEAST(tc.participant_count, sqlc.arg(max_participants)::bigint)::int AS participant_bucket,
		COALESCE(tf.has_direct_procurement, FALSE) AS has_direct_procurement
	FROM tender_counts tc
	LEFT JOIN tender_flags tf ON tf.trd_buy_id = tc.trd_buy_id
),
all_bucketed AS (
	SELECT participant_bucket AS bucket, COUNT(*) AS tender_count
	FROM prepared
	GROUP BY participant_bucket
),
non_direct_bucketed AS (
	SELECT participant_bucket AS bucket, COUNT(*) AS tender_count
	FROM prepared
	WHERE has_direct_procurement = FALSE
	GROUP BY participant_bucket
),
all_total AS (
	SELECT COALESCE(SUM(tender_count), 0) AS total_tenders FROM all_bucketed
),
non_direct_total AS (
	SELECT COALESCE(SUM(tender_count), 0) AS total_tenders FROM non_direct_bucketed
),
participant_distribution_rows AS (
	SELECT
		FALSE AS exclude_direct_procurement,
		ab.bucket AS participant_count,
		ab.tender_count,
		CASE
			WHEN ab.bucket >= sqlc.arg(max_participants) THEN sqlc.arg(max_participants)::text || '+'
			ELSE ab.bucket::text
		END AS label,
		(SELECT total_tenders FROM all_total) AS total_tenders,
		NOW() AS updated_at
	FROM all_bucketed ab
	UNION ALL
	SELECT
		TRUE AS exclude_direct_procurement,
		nb.bucket AS participant_count,
		nb.tender_count,
		CASE
			WHEN nb.bucket >= sqlc.arg(max_participants) THEN sqlc.arg(max_participants)::text || '+'
			ELSE nb.bucket::text
		END AS label,
		(SELECT total_tenders FROM non_direct_total) AS total_tenders,
		NOW() AS updated_at
	FROM non_direct_bucketed nb
)
INSERT INTO analytics_participant_distribution (
	exclude_direct_procurement,
	participant_count,
	tender_count,
	label,
	total_tenders,
	updated_at
)
SELECT
	exclude_direct_procurement,
	participant_count,
	tender_count,
	label,
	total_tenders,
	updated_at
FROM participant_distribution_rows
;

-- name: TruncateAnalyticsIndicatorsByYear :exec
DELETE FROM analytics_indicators_by_year;

-- name: RefreshAnalyticsIndicatorsByYear :exec
WITH indicator_catalog AS (
	SELECT ids.indicator, labels.label, ids.ordinality
	FROM unnest(sqlc.arg(indicator_ids)::text[])
		WITH ORDINALITY AS ids(indicator, ordinality)
	INNER JOIN unnest(sqlc.arg(indicator_labels)::text[])
		WITH ORDINALITY AS labels(label, ordinality)
		ON labels.ordinality = ids.ordinality
), indicator_rows AS (
	SELECT
		catalog.indicator,
		catalog.label,
		t.year AS fin_year,
		COUNT(*)::bigint AS pending_count
	FROM indicators.contract_sum_increase t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 1
		AND t.status = sqlc.arg(pending_status)::int
		AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.super_dumping t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 2 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.minimal_dumping t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 3 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.accelerated_payments t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 4 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.anomalous_prices t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 5 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.contract_fragmentation t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 6 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM partnerships.partnership_intensity_years t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 7 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM partnerships.joint_bidders_2_years t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 8 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.seasonal_year_end_spike t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 9 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.duplicate_plan_costs t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 10 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.unit_quantity_anomalies t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 11 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
)
INSERT INTO analytics_indicators_by_year (indicator, label, fin_year, pending_count, updated_at)
SELECT
	indicator,
	label,
	fin_year,
	SUM(pending_count)::bigint AS pending_count,
	NOW()
FROM indicator_rows
GROUP BY indicator, label, fin_year
;

-- name: TruncateAnalyticsIndicatorsByRegion :exec
DELETE FROM analytics_indicators_by_region;

-- name: RefreshAnalyticsIndicatorsByRegion :exec
WITH years AS (
	SELECT generate_series(sqlc.arg(min_year)::int, sqlc.arg(max_year)::int)::int AS fin_year
),
base_regions AS (
	SELECT region_id, COALESCE(values[1], sqlc.arg(region_name_fallback)::text) AS region_name
	FROM regions
	WHERE region_id > 0 AND cardinality(values) > 0
),
indicator_catalog AS (
	SELECT ids.indicator, labels.label, ids.ordinality
	FROM unnest(sqlc.arg(indicator_ids)::text[])
		WITH ORDINALITY AS ids(indicator, ordinality)
	INNER JOIN unnest(sqlc.arg(indicator_labels)::text[])
		WITH ORDINALITY AS labels(label, ordinality)
		ON labels.ordinality = ids.ordinality
),
indicator_counts AS (
	SELECT t.region_id, t.year AS fin_year, catalog.indicator, COUNT(*)::bigint AS pending_count
	FROM indicators.contract_sum_increase t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 1 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.super_dumping t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 2 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.minimal_dumping t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 3 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.accelerated_payments t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 4 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.anomalous_prices t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 5 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.contract_fragmentation t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 6 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM partnerships.partnership_intensity_years t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 7 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM partnerships.joint_bidders_2_years t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 8 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.seasonal_year_end_spike t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 9 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.duplicate_plan_costs t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 10 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.unit_quantity_anomalies t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 11 AND t.status = sqlc.arg(pending_status)::int AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
)
INSERT INTO analytics_indicators_by_region (
	region_id,
	region_name,
	indicator,
	label,
	fin_year,
	pending_count,
	total_contracts,
	contracts_10m_count,
	direct_contracts_count,
	items_100k_count,
	unique_pairs_count,
	updated_at
)
SELECT
	r.region_id,
	r.region_name,
	catalog.indicator,
	catalog.label,
	y.fin_year,
	COALESCE(ic.pending_count, 0),
	COALESCE(rt.contracts_count, 0),
	COALESCE(rt.contracts_10m_count, 0),
	COALESCE(rt.direct_contracts_count, 0),
	COALESCE(rt.items_100k_count, 0),
	COALESCE(rt.unique_pairs_count, 0),
	NOW()
FROM base_regions r
CROSS JOIN years y
CROSS JOIN indicator_catalog catalog
LEFT JOIN indicator_counts ic
	ON ic.region_id = r.region_id
	AND ic.fin_year = y.fin_year
	AND ic.indicator = catalog.indicator
LEFT JOIN analytics_regional_trends rt
	ON rt.region_id = r.region_id
	AND rt.fin_year = y.fin_year
ON CONFLICT (region_id, indicator, fin_year) DO UPDATE SET
	region_name = EXCLUDED.region_name,
	label = EXCLUDED.label,
	pending_count = EXCLUDED.pending_count,
	total_contracts = EXCLUDED.total_contracts,
	contracts_10m_count = EXCLUDED.contracts_10m_count,
	direct_contracts_count = EXCLUDED.direct_contracts_count,
	items_100k_count = EXCLUDED.items_100k_count,
	unique_pairs_count = EXCLUDED.unique_pairs_count,
	updated_at = NOW();

-- name: TruncateAnalyticsPartnershipByTradeMethod :exec
DELETE FROM analytics_partnership_by_trade_method;

-- name: RefreshAnalyticsPartnershipByTradeMethod :exec
WITH pair_methods AS (
	SELECT DISTINCT
	customer_bin,
	supplier_bin,
	c.fin_year,
	c.fakt_trade_name,
	c.fakt_trade_name_kk
	FROM contracts c
	WHERE c.fin_year >= sqlc.arg(min_year)
		AND c.fin_year <= sqlc.arg(max_year)
		AND c.fakt_trade_name <> ''
		AND customer_bin IS NOT NULL
		AND supplier_bin IS NOT NULL
),
partners AS (
	SELECT
		pm.fakt_trade_name AS trade_method,
		COALESCE(MAX(pm.fakt_trade_name_kk), '') AS trade_method_kk,
		pm.fin_year,
		COUNT(*) AS pair_count
	FROM pair_methods pm
	JOIN partnerships.partnership_intensity_years pi
		ON pi.customer_bin = pm.customer_bin
		AND pi.supplier_bin = pm.supplier_bin
		AND pi.year = pm.fin_year
	GROUP BY pm.fakt_trade_name, pm.fin_year
	ORDER BY pm.fakt_trade_name, pm.fin_year
)
INSERT INTO analytics_partnership_by_trade_method (trade_method, trade_method_kk, fin_year, pair_count, updated_at)
SELECT
	trade_method,
	trade_method_kk,
	fin_year,
	pair_count,
	NOW()
FROM partners
;

-- name: RefreshAnalyticsCompanyIndicatorCounts :exec
INSERT INTO analytics_company_indicator_counts (
	bin, contract_sum_increase, partnership_intensity, accelerated_payments,
	super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs,
	joint_bidders_triples, anomalous_prices, contract_fragmentation, total_count, updated_at
)
SELECT
	bin,
	SUM(contract_sum_increase)::int,
	SUM(partnership_intensity)::int,
	SUM(accelerated_payments)::int,
	SUM(super_dumping)::int,
	SUM(minimal_dumping)::int,
	SUM(joint_bidders)::int,
	SUM(joint_bidders_pairs)::int,
	SUM(joint_bidders_triples)::int,
	SUM(anomalous_prices)::int,
	SUM(contract_fragmentation)::int,
	(SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
		SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
		SUM(anomalous_prices) + SUM(contract_fragmentation))::int,
	NOW()
FROM (
	SELECT customer_bin AS bin, 1 AS contract_sum_increase, 0 AS partnership_intensity,
		0 AS accelerated_payments, 0 AS super_dumping, 0 AS minimal_dumping,
		0 AS joint_bidders, 0 AS joint_bidders_pairs, 0 AS joint_bidders_triples,
		0 AS anomalous_prices, 0 AS contract_fragmentation
	FROM indicators.contract_sum_increase WHERE status = sqlc.arg(pending_status)::int AND hidden = false
	UNION ALL
	SELECT supplier_bin, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.contract_sum_increase WHERE status = sqlc.arg(pending_status)::int AND hidden = false
	UNION ALL
	SELECT customer_bin, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0
	FROM partnerships.partnership_intensity_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0
	FROM partnerships.partnership_intensity_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.accelerated_payments WHERE status = sqlc.arg(pending_status)::int AND hidden = false
	UNION ALL
	SELECT supplier_bin, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.accelerated_payments WHERE status = sqlc.arg(pending_status)::int AND hidden = false
	UNION ALL
	SELECT customer_bin, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0
	FROM indicators.super_dumping WHERE status = sqlc.arg(pending_status)::int AND hidden = false
	UNION ALL
	SELECT supplier_bin, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0
	FROM indicators.super_dumping WHERE status = sqlc.arg(pending_status)::int AND hidden = false
	UNION ALL
	SELECT customer_bin, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0
	FROM indicators.minimal_dumping WHERE status = sqlc.arg(pending_status)::int AND hidden = false
	UNION ALL
	SELECT supplier_bin, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0
	FROM indicators.minimal_dumping WHERE status = sqlc.arg(pending_status)::int AND hidden = false
	UNION ALL
	SELECT participant_bin_1, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0
	FROM partnerships.joint_bidders_2_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_2, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0
	FROM partnerships.joint_bidders_2_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_1, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_2, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_3, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0
	FROM indicators.anomalous_prices WHERE status = sqlc.arg(pending_status)::int AND hidden = false
	UNION ALL
	SELECT supplier_bin, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0
	FROM indicators.anomalous_prices WHERE status = sqlc.arg(pending_status)::int AND hidden = false
	UNION ALL
	SELECT customer_bin, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1
	FROM indicators.contract_fragmentation WHERE status = sqlc.arg(pending_status)::int AND hidden = false
	UNION ALL
	SELECT supplier_bin, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1
	FROM indicators.contract_fragmentation WHERE status = sqlc.arg(pending_status)::int AND hidden = false
) AS all_indicators
GROUP BY bin
HAVING (SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
		SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
		SUM(anomalous_prices) + SUM(contract_fragmentation)) > 0
;

-- name: TruncateAnalyticsCompanyIndicatorCounts :exec
DELETE FROM analytics_company_indicator_counts;

-- name: TruncateAnalyticsCompanyIndicatorYearlyCounts :exec
DELETE FROM analytics_company_indicator_yearly_counts;

-- name: RefreshAnalyticsCompanyIndicatorYearlyCounts :exec
INSERT INTO analytics_company_indicator_yearly_counts (
	bin, year, contract_sum_increase, partnership_intensity, accelerated_payments,
	super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs,
	joint_bidders_triples, anomalous_prices, contract_fragmentation, total_count, updated_at
)
SELECT
	bin,
	year,
	SUM(contract_sum_increase)::int,
	SUM(partnership_intensity)::int,
	SUM(accelerated_payments)::int,
	SUM(super_dumping)::int,
	SUM(minimal_dumping)::int,
	SUM(joint_bidders)::int,
	SUM(joint_bidders_pairs)::int,
	SUM(joint_bidders_triples)::int,
	SUM(anomalous_prices)::int,
	SUM(contract_fragmentation)::int,
	(SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
		SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
		SUM(anomalous_prices) + SUM(contract_fragmentation))::int,
	NOW()
FROM (
	SELECT customer_bin AS bin, year, 1 AS contract_sum_increase, 0 AS partnership_intensity,
		0 AS accelerated_payments, 0 AS super_dumping, 0 AS minimal_dumping,
		0 AS joint_bidders, 0 AS joint_bidders_pairs, 0 AS joint_bidders_triples,
		0 AS anomalous_prices, 0 AS contract_fragmentation
	FROM indicators.contract_sum_increase WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.contract_sum_increase WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0
	FROM partnerships.partnership_intensity_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0
	FROM partnerships.partnership_intensity_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.accelerated_payments WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.accelerated_payments WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0
	FROM indicators.super_dumping WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0
	FROM indicators.super_dumping WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0
	FROM indicators.minimal_dumping WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0
	FROM indicators.minimal_dumping WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_1, year, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0
	FROM partnerships.joint_bidders_2_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_2, year, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0
	FROM partnerships.joint_bidders_2_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_1, year, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_2, year, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_3, year, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0
	FROM indicators.anomalous_prices WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0
	FROM indicators.anomalous_prices WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1
	FROM indicators.contract_fragmentation WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1
	FROM indicators.contract_fragmentation WHERE status = sqlc.arg(pending_status)::int AND hidden = false AND year > 0
) AS all_indicators
GROUP BY bin, year
HAVING (SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
		SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
		SUM(anomalous_prices) + SUM(contract_fragmentation)) > 0
;
