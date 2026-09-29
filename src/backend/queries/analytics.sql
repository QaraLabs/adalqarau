-- name: SetAnalyticsStatementTimeout :exec
SELECT set_config('statement_timeout', sqlc.arg(value)::text, true);

-- name: SetAnalyticsWorkMem :exec
SELECT set_config('work_mem', sqlc.arg(value)::text, true);

-- name: SetAnalyticsJIT :exec
SELECT set_config('jit', sqlc.arg(value)::text, true);

-- name: GuardAnalyticsAgainstJointBiddersRecalculation :one
WITH lock_acquired AS MATERIALIZED (
    SELECT pg_advisory_xact_lock(4724891851170)
)
SELECT CASE
    WHEN (SELECT COUNT(*) FROM lock_acquired) = 1
     AND NOT EXISTS (
        SELECT 1
        FROM partnerships.joint_bidders_recalculation_runs run
        WHERE run.status = 'building'
     ) THEN true
    ELSE false
END::boolean AS ready;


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
),
desired (fin_year, contract_count, unique_suppliers, unique_customers, contracts_10m_count, direct_contracts_count, items_100k_count, unique_pairs_count, updated_at) AS (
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
),
updated AS (
	UPDATE analytics_market_stats AS existing
	SET
		contract_count = desired.contract_count,
		unique_suppliers = desired.unique_suppliers,
		unique_customers = desired.unique_customers,
		contracts_10m_count = desired.contracts_10m_count,
		direct_contracts_count = desired.direct_contracts_count,
		items_100k_count = desired.items_100k_count,
		unique_pairs_count = desired.unique_pairs_count,
		updated_at = desired.updated_at
	FROM desired
	WHERE existing.fin_year = desired.fin_year
		AND (
			existing.contract_count IS DISTINCT FROM desired.contract_count
		OR existing.unique_suppliers IS DISTINCT FROM desired.unique_suppliers
		OR existing.unique_customers IS DISTINCT FROM desired.unique_customers
		OR existing.contracts_10m_count IS DISTINCT FROM desired.contracts_10m_count
		OR existing.direct_contracts_count IS DISTINCT FROM desired.direct_contracts_count
		OR existing.items_100k_count IS DISTINCT FROM desired.items_100k_count
		OR existing.unique_pairs_count IS DISTINCT FROM desired.unique_pairs_count
		)
	RETURNING existing.fin_year
),
inserted AS (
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
		fin_year,
		contract_count,
		unique_suppliers,
		unique_customers,
		contracts_10m_count,
		direct_contracts_count,
		items_100k_count,
		unique_pairs_count,
		updated_at
	FROM desired
	WHERE NOT EXISTS (
		SELECT 1
		FROM analytics_market_stats AS existing
		WHERE existing.fin_year = desired.fin_year
	)
	ON CONFLICT (fin_year) DO UPDATE SET
		contract_count = EXCLUDED.contract_count,
		unique_suppliers = EXCLUDED.unique_suppliers,
		unique_customers = EXCLUDED.unique_customers,
		contracts_10m_count = EXCLUDED.contracts_10m_count,
		direct_contracts_count = EXCLUDED.direct_contracts_count,
		items_100k_count = EXCLUDED.items_100k_count,
		unique_pairs_count = EXCLUDED.unique_pairs_count,
		updated_at = EXCLUDED.updated_at
	WHERE
		analytics_market_stats.contract_count IS DISTINCT FROM EXCLUDED.contract_count
		OR analytics_market_stats.unique_suppliers IS DISTINCT FROM EXCLUDED.unique_suppliers
		OR analytics_market_stats.unique_customers IS DISTINCT FROM EXCLUDED.unique_customers
		OR analytics_market_stats.contracts_10m_count IS DISTINCT FROM EXCLUDED.contracts_10m_count
		OR analytics_market_stats.direct_contracts_count IS DISTINCT FROM EXCLUDED.direct_contracts_count
		OR analytics_market_stats.items_100k_count IS DISTINCT FROM EXCLUDED.items_100k_count
		OR analytics_market_stats.unique_pairs_count IS DISTINCT FROM EXCLUDED.unique_pairs_count
	RETURNING fin_year
)
DELETE FROM analytics_market_stats AS existing
WHERE NOT EXISTS (
	SELECT 1
	FROM desired
	WHERE desired.fin_year = existing.fin_year
);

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
),
desired (region_id, fin_year, contracts_count, contracts_10m_count, direct_contracts_count, items_100k_count, unique_pairs_count, updated_at) AS (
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
),
updated AS (
	UPDATE analytics_regional_trends AS existing
	SET
		contracts_count = desired.contracts_count,
		contracts_10m_count = desired.contracts_10m_count,
		direct_contracts_count = desired.direct_contracts_count,
		items_100k_count = desired.items_100k_count,
		unique_pairs_count = desired.unique_pairs_count,
		updated_at = desired.updated_at
	FROM desired
	WHERE existing.region_id = desired.region_id AND existing.fin_year = desired.fin_year
		AND (
			existing.contracts_count IS DISTINCT FROM desired.contracts_count
		OR existing.contracts_10m_count IS DISTINCT FROM desired.contracts_10m_count
		OR existing.direct_contracts_count IS DISTINCT FROM desired.direct_contracts_count
		OR existing.items_100k_count IS DISTINCT FROM desired.items_100k_count
		OR existing.unique_pairs_count IS DISTINCT FROM desired.unique_pairs_count
		)
	RETURNING existing.region_id, existing.fin_year
),
inserted AS (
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
		region_id,
		fin_year,
		contracts_count,
		contracts_10m_count,
		direct_contracts_count,
		items_100k_count,
		unique_pairs_count,
		updated_at
	FROM desired
	WHERE NOT EXISTS (
		SELECT 1
		FROM analytics_regional_trends AS existing
		WHERE existing.region_id = desired.region_id AND existing.fin_year = desired.fin_year
	)
	ON CONFLICT (region_id, fin_year) DO UPDATE SET
		contracts_count = EXCLUDED.contracts_count,
		contracts_10m_count = EXCLUDED.contracts_10m_count,
		direct_contracts_count = EXCLUDED.direct_contracts_count,
		items_100k_count = EXCLUDED.items_100k_count,
		unique_pairs_count = EXCLUDED.unique_pairs_count,
		updated_at = EXCLUDED.updated_at
	WHERE
		analytics_regional_trends.contracts_count IS DISTINCT FROM EXCLUDED.contracts_count
		OR analytics_regional_trends.contracts_10m_count IS DISTINCT FROM EXCLUDED.contracts_10m_count
		OR analytics_regional_trends.direct_contracts_count IS DISTINCT FROM EXCLUDED.direct_contracts_count
		OR analytics_regional_trends.items_100k_count IS DISTINCT FROM EXCLUDED.items_100k_count
		OR analytics_regional_trends.unique_pairs_count IS DISTINCT FROM EXCLUDED.unique_pairs_count
	RETURNING region_id, fin_year
)
DELETE FROM analytics_regional_trends AS existing
WHERE NOT EXISTS (
	SELECT 1
	FROM desired
	WHERE desired.region_id = existing.region_id AND desired.fin_year = existing.fin_year
);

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
),
desired (exclude_direct_procurement, fin_year, avg_participants, total_tenders, updated_at) AS (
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
),
updated AS (
	UPDATE analytics_tender_competition AS existing
	SET
		avg_participants = desired.avg_participants,
		total_tenders = desired.total_tenders,
		updated_at = desired.updated_at
	FROM desired
	WHERE existing.exclude_direct_procurement = desired.exclude_direct_procurement AND existing.fin_year = desired.fin_year
		AND (
			existing.avg_participants IS DISTINCT FROM desired.avg_participants
		OR existing.total_tenders IS DISTINCT FROM desired.total_tenders
		)
	RETURNING existing.exclude_direct_procurement, existing.fin_year
),
inserted AS (
	INSERT INTO analytics_tender_competition (
		exclude_direct_procurement,
		fin_year,
		avg_participants,
		total_tenders,
		updated_at
	)
	SELECT
		exclude_direct_procurement,
		fin_year,
		avg_participants,
		total_tenders,
		updated_at
	FROM desired
	WHERE NOT EXISTS (
		SELECT 1
		FROM analytics_tender_competition AS existing
		WHERE existing.exclude_direct_procurement = desired.exclude_direct_procurement AND existing.fin_year = desired.fin_year
	)
	ON CONFLICT (exclude_direct_procurement, fin_year) DO UPDATE SET
		avg_participants = EXCLUDED.avg_participants,
		total_tenders = EXCLUDED.total_tenders,
		updated_at = EXCLUDED.updated_at
	WHERE
		analytics_tender_competition.avg_participants IS DISTINCT FROM EXCLUDED.avg_participants
		OR analytics_tender_competition.total_tenders IS DISTINCT FROM EXCLUDED.total_tenders
	RETURNING exclude_direct_procurement, fin_year
)
DELETE FROM analytics_tender_competition AS existing
WHERE NOT EXISTS (
	SELECT 1
	FROM desired
	WHERE desired.exclude_direct_procurement = existing.exclude_direct_procurement AND desired.fin_year = existing.fin_year
);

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
),
desired (exclude_direct_procurement, participant_count, tender_count, label, total_tenders, updated_at) AS (
	SELECT
		exclude_direct_procurement,
		participant_count,
		tender_count,
		label,
		total_tenders,
		updated_at
	FROM participant_distribution_rows
),
updated AS (
	UPDATE analytics_participant_distribution AS existing
	SET
		tender_count = desired.tender_count,
		label = desired.label,
		total_tenders = desired.total_tenders,
		updated_at = desired.updated_at
	FROM desired
	WHERE existing.exclude_direct_procurement = desired.exclude_direct_procurement AND existing.participant_count = desired.participant_count
		AND (
			existing.tender_count IS DISTINCT FROM desired.tender_count
		OR existing.label IS DISTINCT FROM desired.label
		OR existing.total_tenders IS DISTINCT FROM desired.total_tenders
		)
	RETURNING existing.exclude_direct_procurement, existing.participant_count
),
inserted AS (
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
	FROM desired
	WHERE NOT EXISTS (
		SELECT 1
		FROM analytics_participant_distribution AS existing
		WHERE existing.exclude_direct_procurement = desired.exclude_direct_procurement AND existing.participant_count = desired.participant_count
	)
	ON CONFLICT (exclude_direct_procurement, participant_count) DO UPDATE SET
		tender_count = EXCLUDED.tender_count,
		label = EXCLUDED.label,
		total_tenders = EXCLUDED.total_tenders,
		updated_at = EXCLUDED.updated_at
	WHERE
		analytics_participant_distribution.tender_count IS DISTINCT FROM EXCLUDED.tender_count
		OR analytics_participant_distribution.label IS DISTINCT FROM EXCLUDED.label
		OR analytics_participant_distribution.total_tenders IS DISTINCT FROM EXCLUDED.total_tenders
	RETURNING exclude_direct_procurement, participant_count
)
DELETE FROM analytics_participant_distribution AS existing
WHERE NOT EXISTS (
	SELECT 1
	FROM desired
	WHERE desired.exclude_direct_procurement = existing.exclude_direct_procurement AND desired.participant_count = existing.participant_count
);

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
		AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.super_dumping t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 2 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.minimal_dumping t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 3 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.accelerated_payments t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 4 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.anomalous_prices t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 5 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.contract_fragmentation t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 6 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM partnerships.partnership_intensity_years t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 7 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM partnerships.joint_bidders_2_active t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 8 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.seasonal_year_end_spike t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 9 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.duplicate_plan_costs t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 10 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
	UNION ALL
	SELECT catalog.indicator, catalog.label, t.year, COUNT(*)::bigint
	FROM indicators.unit_quantity_anomalies t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 11 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY catalog.indicator, catalog.label, t.year
),
desired (indicator, label, fin_year, pending_count, updated_at) AS (
	SELECT
		indicator,
		label,
		fin_year,
		SUM(pending_count)::bigint AS pending_count,
		NOW()
	FROM indicator_rows
	GROUP BY indicator, label, fin_year
),
updated AS (
	UPDATE analytics_indicators_by_year AS existing
	SET
		label = desired.label,
		pending_count = desired.pending_count,
		updated_at = desired.updated_at
	FROM desired
	WHERE existing.indicator = desired.indicator AND existing.fin_year = desired.fin_year
		AND (
			existing.label IS DISTINCT FROM desired.label
		OR existing.pending_count IS DISTINCT FROM desired.pending_count
		)
	RETURNING existing.indicator, existing.fin_year
),
inserted AS (
	INSERT INTO analytics_indicators_by_year (
		indicator,
		label,
		fin_year,
		pending_count,
		updated_at
	)
	SELECT
		indicator,
		label,
		fin_year,
		pending_count,
		updated_at
	FROM desired
	WHERE NOT EXISTS (
		SELECT 1
		FROM analytics_indicators_by_year AS existing
		WHERE existing.indicator = desired.indicator AND existing.fin_year = desired.fin_year
	)
	ON CONFLICT (indicator, fin_year) DO UPDATE SET
		label = EXCLUDED.label,
		pending_count = EXCLUDED.pending_count,
		updated_at = EXCLUDED.updated_at
	WHERE
		analytics_indicators_by_year.label IS DISTINCT FROM EXCLUDED.label
		OR analytics_indicators_by_year.pending_count IS DISTINCT FROM EXCLUDED.pending_count
	RETURNING indicator, fin_year
)
DELETE FROM analytics_indicators_by_year AS existing
WHERE existing.indicator NOT IN (SELECT indicator FROM indicator_catalog WHERE ordinality BETWEEN 12 AND 17)
AND NOT EXISTS (
	SELECT 1
	FROM desired
	WHERE desired.indicator = existing.indicator AND desired.fin_year = existing.fin_year
);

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
	WHERE catalog.ordinality = 1 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.super_dumping t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 2 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.minimal_dumping t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 3 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.accelerated_payments t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 4 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.anomalous_prices t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 5 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.contract_fragmentation t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 6 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM partnerships.partnership_intensity_years t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 7 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM partnerships.joint_bidders_2_active t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 8 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.seasonal_year_end_spike t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 9 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.duplicate_plan_costs t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 10 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
	UNION ALL
	SELECT t.region_id, t.year, catalog.indicator, COUNT(*)::bigint
	FROM indicators.unit_quantity_anomalies t
	CROSS JOIN indicator_catalog catalog
	WHERE catalog.ordinality = 11 AND t.hidden = false
		AND t.year >= sqlc.arg(min_year) AND t.year <= sqlc.arg(max_year)
	GROUP BY t.region_id, t.year, catalog.indicator
),
desired (region_id, region_name, indicator, label, fin_year, pending_count, total_contracts, contracts_10m_count, direct_contracts_count, items_100k_count, unique_pairs_count, updated_at) AS (
	SELECT
		r.region_id,
		r.region_name,
		catalog.indicator,
		catalog.label,
		y.fin_year,
		CASE WHEN catalog.ordinality BETWEEN 12 AND 17
			THEN COALESCE(existing.pending_count, 0) ELSE COALESCE(ic.pending_count, 0) END,
		COALESCE(rt.contracts_count, 0),
		COALESCE(rt.contracts_10m_count, 0),
		COALESCE(rt.direct_contracts_count, 0),
		COALESCE(rt.items_100k_count, 0),
		COALESCE(rt.unique_pairs_count, 0),
		NOW()
	FROM base_regions r
	CROSS JOIN years y
	CROSS JOIN indicator_catalog catalog
	LEFT JOIN analytics_indicators_by_region existing
		ON existing.region_id = r.region_id AND existing.fin_year = y.fin_year
		AND existing.indicator = catalog.indicator
	LEFT JOIN indicator_counts ic
		ON ic.region_id = r.region_id
		AND ic.fin_year = y.fin_year
		AND ic.indicator = catalog.indicator
	LEFT JOIN analytics_regional_trends rt
		ON rt.region_id = r.region_id
		AND rt.fin_year = y.fin_year
),
updated AS (
	UPDATE analytics_indicators_by_region AS existing
	SET
		region_name = desired.region_name,
		label = desired.label,
		pending_count = desired.pending_count,
		total_contracts = desired.total_contracts,
		contracts_10m_count = desired.contracts_10m_count,
		direct_contracts_count = desired.direct_contracts_count,
		items_100k_count = desired.items_100k_count,
		unique_pairs_count = desired.unique_pairs_count,
		updated_at = desired.updated_at
	FROM desired
	WHERE existing.region_id = desired.region_id AND existing.indicator = desired.indicator AND existing.fin_year = desired.fin_year
		AND (
			existing.region_name IS DISTINCT FROM desired.region_name
		OR existing.label IS DISTINCT FROM desired.label
		OR existing.pending_count IS DISTINCT FROM desired.pending_count
		OR existing.total_contracts IS DISTINCT FROM desired.total_contracts
		OR existing.contracts_10m_count IS DISTINCT FROM desired.contracts_10m_count
		OR existing.direct_contracts_count IS DISTINCT FROM desired.direct_contracts_count
		OR existing.items_100k_count IS DISTINCT FROM desired.items_100k_count
		OR existing.unique_pairs_count IS DISTINCT FROM desired.unique_pairs_count
		)
	RETURNING existing.region_id, existing.indicator, existing.fin_year
),
inserted AS (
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
	FROM desired
	WHERE NOT EXISTS (
		SELECT 1
		FROM analytics_indicators_by_region AS existing
		WHERE existing.region_id = desired.region_id AND existing.indicator = desired.indicator AND existing.fin_year = desired.fin_year
	)
	ON CONFLICT (region_id, indicator, fin_year) DO UPDATE SET
		region_name = EXCLUDED.region_name,
		label = EXCLUDED.label,
		pending_count = EXCLUDED.pending_count,
		total_contracts = EXCLUDED.total_contracts,
		contracts_10m_count = EXCLUDED.contracts_10m_count,
		direct_contracts_count = EXCLUDED.direct_contracts_count,
		items_100k_count = EXCLUDED.items_100k_count,
		unique_pairs_count = EXCLUDED.unique_pairs_count,
		updated_at = EXCLUDED.updated_at
	WHERE
		analytics_indicators_by_region.region_name IS DISTINCT FROM EXCLUDED.region_name
		OR analytics_indicators_by_region.label IS DISTINCT FROM EXCLUDED.label
		OR analytics_indicators_by_region.pending_count IS DISTINCT FROM EXCLUDED.pending_count
		OR analytics_indicators_by_region.total_contracts IS DISTINCT FROM EXCLUDED.total_contracts
		OR analytics_indicators_by_region.contracts_10m_count IS DISTINCT FROM EXCLUDED.contracts_10m_count
		OR analytics_indicators_by_region.direct_contracts_count IS DISTINCT FROM EXCLUDED.direct_contracts_count
		OR analytics_indicators_by_region.items_100k_count IS DISTINCT FROM EXCLUDED.items_100k_count
		OR analytics_indicators_by_region.unique_pairs_count IS DISTINCT FROM EXCLUDED.unique_pairs_count
	RETURNING region_id, indicator, fin_year
)
DELETE FROM analytics_indicators_by_region AS existing
WHERE NOT EXISTS (
	SELECT 1
	FROM desired
	WHERE desired.region_id = existing.region_id AND desired.indicator = existing.indicator AND desired.fin_year = existing.fin_year
);

-- name: RefreshRoadmapAnalyticsIndicatorsByYear :exec
WITH catalog AS (
	SELECT ids.indicator, labels.label, ids.ordinality
	FROM unnest(sqlc.arg(indicator_ids)::text[]) WITH ORDINALITY ids(indicator, ordinality)
	JOIN unnest(sqlc.arg(indicator_labels)::text[]) WITH ORDINALITY labels(label, ordinality)
		USING (ordinality)
	WHERE ids.ordinality BETWEEN 12 AND 17
), counts AS (
	SELECT 12::bigint ordinality, dac.fin_year, COUNT(*)::bigint pending_count FROM indicators.direct_award_concentration dac
	WHERE dac.hidden = false AND dac.fin_year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year) GROUP BY dac.fin_year
	UNION ALL SELECT 13, rn.year, COUNT(*) FROM indicators.repeated_need rn
	WHERE rn.hidden = false AND rn.year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year) GROUP BY rn.year
	UNION ALL SELECT 14, msf.year, COUNT(*) FROM indicators.multi_supplier_fragmentation msf
	WHERE msf.hidden = false AND msf.year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year) GROUP BY msf.year
	UNION ALL SELECT 15, pwa.fin_year, COUNT(*) FROM indicators.payment_without_act pwa
	WHERE pwa.hidden = false AND pwa.fin_year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year) GROUP BY pwa.fin_year
	UNION ALL SELECT 16, ssc_contract.fin_year, COUNT(DISTINCT ssc.id)
	FROM indicators.shared_supplier_contacts ssc JOIN contracts ssc_contract
		ON ssc_contract.supplier_bin = ssc.supplier_bin AND ssc_contract.id = ssc_contract.root_id AND ssc_contract.parent_id = 0
	WHERE ssc.hidden = false AND ssc_contract.fin_year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year) GROUP BY ssc_contract.fin_year
	UNION ALL SELECT 17, ap.fin_year, COUNT(*) FROM indicators.anomalous_prepayment ap
	WHERE ap.hidden = false AND ap.fin_year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year) GROUP BY ap.fin_year
), desired AS (
	SELECT catalog.indicator, catalog.label, counts.fin_year, counts.pending_count
	FROM counts JOIN catalog USING (ordinality)
), upserted AS (
	INSERT INTO analytics_indicators_by_year (indicator, label, fin_year, pending_count, updated_at)
	SELECT indicator, label, fin_year, pending_count, NOW() FROM desired
	ON CONFLICT (indicator, fin_year) DO UPDATE SET label = EXCLUDED.label,
		pending_count = EXCLUDED.pending_count, updated_at = EXCLUDED.updated_at
	WHERE analytics_indicators_by_year.label IS DISTINCT FROM EXCLUDED.label
		OR analytics_indicators_by_year.pending_count IS DISTINCT FROM EXCLUDED.pending_count
	RETURNING indicator
)
DELETE FROM analytics_indicators_by_year existing
WHERE existing.indicator IN (SELECT indicator FROM catalog)
	AND NOT EXISTS (SELECT 1 FROM desired WHERE desired.indicator = existing.indicator AND desired.fin_year = existing.fin_year);

-- name: RefreshRoadmapAnalyticsIndicatorsByRegion :exec
WITH catalog AS (
	SELECT ids.indicator, labels.label, ids.ordinality
	FROM unnest(sqlc.arg(indicator_ids)::text[]) WITH ORDINALITY ids(indicator, ordinality)
	JOIN unnest(sqlc.arg(indicator_labels)::text[]) WITH ORDINALITY labels(label, ordinality)
		USING (ordinality)
	WHERE ids.ordinality BETWEEN 12 AND 17
), counts AS (
	SELECT 12::bigint ordinality, dac_contract.region_id, dac.fin_year, COUNT(DISTINCT dac.id)::bigint pending_count
	FROM indicators.direct_award_concentration dac JOIN contracts dac_contract ON dac_contract.id = ANY(dac.contract_ids)
	WHERE dac.hidden = false AND dac.fin_year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year)
	GROUP BY dac_contract.region_id, dac.fin_year
	UNION ALL
	SELECT 13, rn_contract.region_id, rn.year AS fin_year, COUNT(DISTINCT rn.id)::bigint pending_count
	FROM indicators.repeated_need rn JOIN contracts rn_contract ON rn_contract.id = rn.anchor_contract_id
	WHERE rn.hidden = false AND rn.year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year)
	GROUP BY rn_contract.region_id, rn.year
	UNION ALL SELECT 14, msf.region_id, msf.year, COUNT(*) FROM indicators.multi_supplier_fragmentation msf
	WHERE msf.hidden = false AND msf.year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year) GROUP BY msf.region_id, msf.year
	UNION ALL SELECT 15, pwa.region_id, pwa.fin_year, COUNT(*) FROM indicators.payment_without_act pwa
	WHERE pwa.hidden = false AND pwa.fin_year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year) GROUP BY pwa.region_id, pwa.fin_year
	UNION ALL SELECT 16, ssc_contract.region_id, ssc_contract.fin_year, COUNT(DISTINCT ssc.id)
	FROM indicators.shared_supplier_contacts ssc JOIN contracts ssc_contract
		ON ssc_contract.supplier_bin = ssc.supplier_bin AND ssc_contract.id = ssc_contract.root_id AND ssc_contract.parent_id = 0
	WHERE ssc.hidden = false AND ssc_contract.fin_year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year)
	GROUP BY ssc_contract.region_id, ssc_contract.fin_year
	UNION ALL SELECT 17, ap.region_id, ap.fin_year, COUNT(*) FROM indicators.anomalous_prepayment ap
	WHERE ap.hidden = false AND ap.fin_year BETWEEN sqlc.arg(min_year) AND sqlc.arg(max_year) GROUP BY ap.region_id, ap.fin_year
), desired AS (
	SELECT counts.region_id, COALESCE(regions.values[1], sqlc.arg(region_name_fallback)::text) region_name,
		catalog.indicator, catalog.label, counts.fin_year, counts.pending_count
	FROM counts JOIN catalog USING (ordinality) LEFT JOIN regions USING (region_id)
), upserted AS (
	INSERT INTO analytics_indicators_by_region (
		region_id, region_name, indicator, label, fin_year, pending_count,
		total_contracts, contracts_10m_count, direct_contracts_count, items_100k_count,
		unique_pairs_count, updated_at
	)
	SELECT region_id, region_name, indicator, label, fin_year, pending_count, 0, 0, 0, 0, 0, NOW() FROM desired
	ON CONFLICT (region_id, indicator, fin_year) DO UPDATE SET region_name = EXCLUDED.region_name,
		label = EXCLUDED.label, pending_count = EXCLUDED.pending_count, updated_at = EXCLUDED.updated_at
	WHERE analytics_indicators_by_region.region_name IS DISTINCT FROM EXCLUDED.region_name
		OR analytics_indicators_by_region.label IS DISTINCT FROM EXCLUDED.label
		OR analytics_indicators_by_region.pending_count IS DISTINCT FROM EXCLUDED.pending_count
	RETURNING indicator
)
DELETE FROM analytics_indicators_by_region existing
WHERE existing.indicator IN (SELECT indicator FROM catalog)
	AND NOT EXISTS (SELECT 1 FROM desired WHERE desired.region_id = existing.region_id
		AND desired.indicator = existing.indicator AND desired.fin_year = existing.fin_year);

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
),
desired (trade_method, trade_method_kk, fin_year, pair_count, updated_at) AS (
	SELECT
		trade_method,
		trade_method_kk,
		fin_year,
		pair_count,
		NOW()
	FROM partners
),
updated AS (
	UPDATE analytics_partnership_by_trade_method AS existing
	SET
		trade_method_kk = desired.trade_method_kk,
		pair_count = desired.pair_count,
		updated_at = desired.updated_at
	FROM desired
	WHERE existing.trade_method = desired.trade_method AND existing.fin_year = desired.fin_year
		AND (
			existing.trade_method_kk IS DISTINCT FROM desired.trade_method_kk
		OR existing.pair_count IS DISTINCT FROM desired.pair_count
		)
	RETURNING existing.trade_method, existing.fin_year
),
inserted AS (
	INSERT INTO analytics_partnership_by_trade_method (
		trade_method,
		trade_method_kk,
		fin_year,
		pair_count,
		updated_at
	)
	SELECT
		trade_method,
		trade_method_kk,
		fin_year,
		pair_count,
		updated_at
	FROM desired
	WHERE NOT EXISTS (
		SELECT 1
		FROM analytics_partnership_by_trade_method AS existing
		WHERE existing.trade_method = desired.trade_method AND existing.fin_year = desired.fin_year
	)
	ON CONFLICT (trade_method, fin_year) DO UPDATE SET
		trade_method_kk = EXCLUDED.trade_method_kk,
		pair_count = EXCLUDED.pair_count,
		updated_at = EXCLUDED.updated_at
	WHERE
		analytics_partnership_by_trade_method.trade_method_kk IS DISTINCT FROM EXCLUDED.trade_method_kk
		OR analytics_partnership_by_trade_method.pair_count IS DISTINCT FROM EXCLUDED.pair_count
	RETURNING trade_method, fin_year
)
DELETE FROM analytics_partnership_by_trade_method AS existing
WHERE NOT EXISTS (
	SELECT 1
	FROM desired
	WHERE desired.trade_method = existing.trade_method AND desired.fin_year = existing.fin_year
);

-- name: RefreshAnalyticsCompanyIndicatorCounts :exec
WITH legacy_desired (bin, contract_sum_increase, partnership_intensity, accelerated_payments, super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs, joint_bidders_triples, anomalous_prices, contract_fragmentation, seasonal_year_end_spike, duplicate_plan_costs, unit_quantity_anomalies, total_count, updated_at) AS (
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
		SUM(seasonal_year_end_spike)::int,
		SUM(duplicate_plan_costs)::int,
		SUM(unit_quantity_anomalies)::int,
		(SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
			SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
			SUM(anomalous_prices) + SUM(contract_fragmentation) + SUM(seasonal_year_end_spike) +
			SUM(duplicate_plan_costs) + SUM(unit_quantity_anomalies))::int,
		NOW()
	FROM (
		SELECT role.bin, 1 AS contract_sum_increase, 0 AS partnership_intensity,
			0 AS accelerated_payments, 0 AS super_dumping, 0 AS minimal_dumping,
			0 AS joint_bidders, 0 AS joint_bidders_pairs, 0 AS joint_bidders_triples,
			0 AS anomalous_prices, 0 AS contract_fragmentation,
			0 AS seasonal_year_end_spike, 0 AS duplicate_plan_costs, 0 AS unit_quantity_anomalies
		FROM indicators.contract_sum_increase AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false
		UNION ALL
		SELECT role.bin, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0
		FROM partnerships.partnership_intensity_years AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
		UNION ALL
		SELECT role.bin, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0
		FROM indicators.accelerated_payments AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false
		UNION ALL
		SELECT role.bin, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0
		FROM indicators.super_dumping AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false
		UNION ALL
		SELECT role.bin, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0
		FROM indicators.minimal_dumping AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false
		UNION ALL
		SELECT role.bin, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0
		FROM partnerships.joint_bidders_2_active AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.participant_bin_1, source.participant_bin_2]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
		UNION ALL
		SELECT role.bin, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0
		FROM partnerships.joint_bidders_3_active AS source
		CROSS JOIN LATERAL unnest(ARRAY[
			source.participant_bin_1, source.participant_bin_2, source.participant_bin_3
		]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
		UNION ALL
		SELECT role.bin, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0
		FROM indicators.anomalous_prices AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false
		UNION ALL
		SELECT role.bin, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0
		FROM indicators.contract_fragmentation AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false
		UNION ALL
		SELECT role.bin, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0
		FROM indicators.seasonal_year_end_spike AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false
		UNION ALL
		SELECT role.bin, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0
		FROM indicators.duplicate_plan_costs AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false
		UNION ALL
		SELECT role.bin, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1
		FROM indicators.unit_quantity_anomalies AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false
	) AS all_indicators
	GROUP BY bin
	HAVING (SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
			SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
			SUM(anomalous_prices) + SUM(contract_fragmentation) + SUM(seasonal_year_end_spike) +
			SUM(duplicate_plan_costs) + SUM(unit_quantity_anomalies)) > 0
),
desired AS (
	SELECT * FROM legacy_desired
	UNION ALL
	-- Retain roadmap-only companies and clear legacy counts that disappeared.
	SELECT bin, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, NOW()
	FROM analytics_company_indicator_counts existing
	WHERE direct_award_concentration + repeated_need + multi_supplier_fragmentation
		+ payment_without_act + shared_supplier_contacts + anomalous_prepayment > 0
		AND NOT EXISTS (SELECT 1 FROM legacy_desired WHERE legacy_desired.bin = existing.bin)
),
updated AS (
	UPDATE analytics_company_indicator_counts AS existing
	SET
		contract_sum_increase = desired.contract_sum_increase,
		partnership_intensity = desired.partnership_intensity,
		accelerated_payments = desired.accelerated_payments,
		super_dumping = desired.super_dumping,
		minimal_dumping = desired.minimal_dumping,
		joint_bidders = desired.joint_bidders,
		joint_bidders_pairs = desired.joint_bidders_pairs,
		joint_bidders_triples = desired.joint_bidders_triples,
		anomalous_prices = desired.anomalous_prices,
		contract_fragmentation = desired.contract_fragmentation,
		seasonal_year_end_spike = desired.seasonal_year_end_spike,
		duplicate_plan_costs = desired.duplicate_plan_costs,
		unit_quantity_anomalies = desired.unit_quantity_anomalies,
		total_count = desired.total_count + existing.direct_award_concentration
			+ existing.repeated_need + existing.multi_supplier_fragmentation
			+ existing.payment_without_act + existing.shared_supplier_contacts
			+ existing.anomalous_prepayment,
		updated_at = desired.updated_at
	FROM desired
	WHERE existing.bin = desired.bin
		AND (
			existing.contract_sum_increase IS DISTINCT FROM desired.contract_sum_increase
		OR existing.partnership_intensity IS DISTINCT FROM desired.partnership_intensity
		OR existing.accelerated_payments IS DISTINCT FROM desired.accelerated_payments
		OR existing.super_dumping IS DISTINCT FROM desired.super_dumping
		OR existing.minimal_dumping IS DISTINCT FROM desired.minimal_dumping
		OR existing.joint_bidders IS DISTINCT FROM desired.joint_bidders
		OR existing.joint_bidders_pairs IS DISTINCT FROM desired.joint_bidders_pairs
		OR existing.joint_bidders_triples IS DISTINCT FROM desired.joint_bidders_triples
		OR existing.anomalous_prices IS DISTINCT FROM desired.anomalous_prices
		OR existing.contract_fragmentation IS DISTINCT FROM desired.contract_fragmentation
		OR existing.seasonal_year_end_spike IS DISTINCT FROM desired.seasonal_year_end_spike
		OR existing.duplicate_plan_costs IS DISTINCT FROM desired.duplicate_plan_costs
		OR existing.unit_quantity_anomalies IS DISTINCT FROM desired.unit_quantity_anomalies
		OR existing.total_count IS DISTINCT FROM desired.total_count + existing.direct_award_concentration + existing.repeated_need + existing.multi_supplier_fragmentation + existing.payment_without_act + existing.shared_supplier_contacts + existing.anomalous_prepayment
		)
	RETURNING existing.bin
),
inserted AS (
	INSERT INTO analytics_company_indicator_counts (
		bin,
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
		total_count,
		updated_at
	)
	SELECT
		bin,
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
		total_count,
		updated_at
	FROM desired
	WHERE NOT EXISTS (
		SELECT 1
		FROM analytics_company_indicator_counts AS existing
		WHERE existing.bin = desired.bin
	)
	ON CONFLICT (bin) DO UPDATE SET
		contract_sum_increase = EXCLUDED.contract_sum_increase,
		partnership_intensity = EXCLUDED.partnership_intensity,
		accelerated_payments = EXCLUDED.accelerated_payments,
		super_dumping = EXCLUDED.super_dumping,
		minimal_dumping = EXCLUDED.minimal_dumping,
		joint_bidders = EXCLUDED.joint_bidders,
		joint_bidders_pairs = EXCLUDED.joint_bidders_pairs,
		joint_bidders_triples = EXCLUDED.joint_bidders_triples,
		anomalous_prices = EXCLUDED.anomalous_prices,
		contract_fragmentation = EXCLUDED.contract_fragmentation,
		seasonal_year_end_spike = EXCLUDED.seasonal_year_end_spike,
		duplicate_plan_costs = EXCLUDED.duplicate_plan_costs,
		unit_quantity_anomalies = EXCLUDED.unit_quantity_anomalies,
		total_count = EXCLUDED.total_count
			+ analytics_company_indicator_counts.direct_award_concentration
			+ analytics_company_indicator_counts.repeated_need
			+ analytics_company_indicator_counts.multi_supplier_fragmentation
			+ analytics_company_indicator_counts.payment_without_act
			+ analytics_company_indicator_counts.shared_supplier_contacts
			+ analytics_company_indicator_counts.anomalous_prepayment,
		updated_at = EXCLUDED.updated_at
	WHERE
		analytics_company_indicator_counts.contract_sum_increase IS DISTINCT FROM EXCLUDED.contract_sum_increase
		OR analytics_company_indicator_counts.partnership_intensity IS DISTINCT FROM EXCLUDED.partnership_intensity
		OR analytics_company_indicator_counts.accelerated_payments IS DISTINCT FROM EXCLUDED.accelerated_payments
		OR analytics_company_indicator_counts.super_dumping IS DISTINCT FROM EXCLUDED.super_dumping
		OR analytics_company_indicator_counts.minimal_dumping IS DISTINCT FROM EXCLUDED.minimal_dumping
		OR analytics_company_indicator_counts.joint_bidders IS DISTINCT FROM EXCLUDED.joint_bidders
		OR analytics_company_indicator_counts.joint_bidders_pairs IS DISTINCT FROM EXCLUDED.joint_bidders_pairs
		OR analytics_company_indicator_counts.joint_bidders_triples IS DISTINCT FROM EXCLUDED.joint_bidders_triples
		OR analytics_company_indicator_counts.anomalous_prices IS DISTINCT FROM EXCLUDED.anomalous_prices
		OR analytics_company_indicator_counts.contract_fragmentation IS DISTINCT FROM EXCLUDED.contract_fragmentation
		OR analytics_company_indicator_counts.seasonal_year_end_spike IS DISTINCT FROM EXCLUDED.seasonal_year_end_spike
		OR analytics_company_indicator_counts.duplicate_plan_costs IS DISTINCT FROM EXCLUDED.duplicate_plan_costs
		OR analytics_company_indicator_counts.unit_quantity_anomalies IS DISTINCT FROM EXCLUDED.unit_quantity_anomalies
		OR analytics_company_indicator_counts.total_count IS DISTINCT FROM EXCLUDED.total_count
	RETURNING bin
)
DELETE FROM analytics_company_indicator_counts AS existing
WHERE NOT EXISTS (
	SELECT 1
	FROM desired
	WHERE desired.bin = existing.bin
);

-- name: RefreshRoadmapCompanyIndicatorCounts :exec
WITH desired AS (
	SELECT bin, SUM(direct_award_concentration)::int AS direct_award_concentration,
		SUM(repeated_need)::int AS repeated_need,
		SUM(multi_supplier_fragmentation)::int AS multi_supplier_fragmentation,
		SUM(payment_without_act)::int AS payment_without_act,
		SUM(shared_supplier_contacts)::int AS shared_supplier_contacts,
		SUM(anomalous_prepayment)::int AS anomalous_prepayment
	FROM (
		SELECT role.bin, 1 AS direct_award_concentration, 0 AS repeated_need,
			0 AS multi_supplier_fragmentation, 0 AS payment_without_act,
			0 AS shared_supplier_contacts, 0 AS anomalous_prepayment
		FROM indicators.direct_award_concentration source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
		WHERE source.hidden = false
		UNION ALL
		SELECT participant.bin, 0, 1, 0, 0, 0, 0
		FROM indicators.repeated_need source
		CROSS JOIN LATERAL (
			SELECT DISTINCT bin
			FROM (
				SELECT source.customer_bin AS bin
				UNION ALL
				SELECT contract.customer_bin FROM unnest(source.contract_ids) contract_id
				JOIN contracts contract ON contract.id = contract_id
					AND contract.id = contract.root_id AND contract.parent_id = 0
				UNION ALL
				SELECT contract.supplier_bin FROM unnest(source.contract_ids) contract_id
				JOIN contracts contract ON contract.id = contract_id
					AND contract.id = contract.root_id AND contract.parent_id = 0
			) participants
			WHERE bin <> ''
		) participant
		WHERE source.hidden = false
		UNION ALL
		SELECT participant.bin, 0, 0, 1, 0, 0, 0
		FROM indicators.multi_supplier_fragmentation source
		CROSS JOIN LATERAL (
			SELECT DISTINCT bin
			FROM (
				SELECT source.customer_bin AS bin
				UNION ALL
				SELECT contract.customer_bin FROM unnest(source.contract_ids) contract_id
				JOIN contracts contract ON contract.id = contract_id
					AND contract.id = contract.root_id AND contract.parent_id = 0
				UNION ALL
				SELECT contract.supplier_bin FROM unnest(source.contract_ids) contract_id
				JOIN contracts contract ON contract.id = contract_id
					AND contract.id = contract.root_id AND contract.parent_id = 0
			) participants
			WHERE bin <> ''
		) participant
		WHERE source.hidden = false
		UNION ALL
		SELECT role.bin, 0, 0, 0, 1, 0, 0 FROM indicators.payment_without_act source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
		WHERE source.hidden = false
		UNION ALL SELECT supplier_bin, 0, 0, 0, 0, 1, 0 FROM indicators.shared_supplier_contacts WHERE hidden = false
		UNION ALL
		SELECT role.bin, 0, 0, 0, 0, 0, 1 FROM indicators.anomalous_prepayment source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
		WHERE source.hidden = false
	) source
	GROUP BY bin
), upserted AS (
	INSERT INTO analytics_company_indicator_counts (
	bin, direct_award_concentration, repeated_need, multi_supplier_fragmentation,
	payment_without_act, shared_supplier_contacts, anomalous_prepayment, total_count, updated_at
)
SELECT bin, direct_award_concentration, repeated_need, multi_supplier_fragmentation,
	payment_without_act, shared_supplier_contacts, anomalous_prepayment,
	direct_award_concentration + repeated_need + multi_supplier_fragmentation
		+ payment_without_act + shared_supplier_contacts + anomalous_prepayment, NOW()
FROM desired
ON CONFLICT (bin) DO UPDATE SET
	direct_award_concentration = EXCLUDED.direct_award_concentration,
	repeated_need = EXCLUDED.repeated_need,
	multi_supplier_fragmentation = EXCLUDED.multi_supplier_fragmentation,
	payment_without_act = EXCLUDED.payment_without_act,
	shared_supplier_contacts = EXCLUDED.shared_supplier_contacts,
	anomalous_prepayment = EXCLUDED.anomalous_prepayment,
	total_count = analytics_company_indicator_counts.total_count
		- analytics_company_indicator_counts.direct_award_concentration
		- analytics_company_indicator_counts.repeated_need
		- analytics_company_indicator_counts.multi_supplier_fragmentation
		- analytics_company_indicator_counts.payment_without_act
		- analytics_company_indicator_counts.shared_supplier_contacts
		- analytics_company_indicator_counts.anomalous_prepayment
		+ EXCLUDED.direct_award_concentration + EXCLUDED.repeated_need
		+ EXCLUDED.multi_supplier_fragmentation + EXCLUDED.payment_without_act
		+ EXCLUDED.shared_supplier_contacts + EXCLUDED.anomalous_prepayment,
	updated_at = EXCLUDED.updated_at
WHERE analytics_company_indicator_counts.direct_award_concentration IS DISTINCT FROM EXCLUDED.direct_award_concentration
	OR analytics_company_indicator_counts.repeated_need IS DISTINCT FROM EXCLUDED.repeated_need
	OR analytics_company_indicator_counts.multi_supplier_fragmentation IS DISTINCT FROM EXCLUDED.multi_supplier_fragmentation
	OR analytics_company_indicator_counts.payment_without_act IS DISTINCT FROM EXCLUDED.payment_without_act
	OR analytics_company_indicator_counts.shared_supplier_contacts IS DISTINCT FROM EXCLUDED.shared_supplier_contacts
	OR analytics_company_indicator_counts.anomalous_prepayment IS DISTINCT FROM EXCLUDED.anomalous_prepayment
	RETURNING bin
)
UPDATE analytics_company_indicator_counts existing
SET total_count = total_count - direct_award_concentration - repeated_need
		- multi_supplier_fragmentation - payment_without_act - shared_supplier_contacts
		- anomalous_prepayment,
	direct_award_concentration = 0, repeated_need = 0, multi_supplier_fragmentation = 0,
	payment_without_act = 0, shared_supplier_contacts = 0, anomalous_prepayment = 0,
	updated_at = NOW()
WHERE NOT EXISTS (SELECT 1 FROM desired WHERE desired.bin = existing.bin)
	AND (direct_award_concentration + repeated_need + multi_supplier_fragmentation
		+ payment_without_act + shared_supplier_contacts + anomalous_prepayment) > 0;

-- name: RefreshAnalyticsCompanyIndicatorYearlyCounts :exec
WITH desired (bin, year, contract_sum_increase, partnership_intensity, accelerated_payments, super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs, joint_bidders_triples, anomalous_prices, contract_fragmentation, total_count, updated_at) AS (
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
		SELECT role.bin, source.year, 1 AS contract_sum_increase, 0 AS partnership_intensity,
			0 AS accelerated_payments, 0 AS super_dumping, 0 AS minimal_dumping,
			0 AS joint_bidders, 0 AS joint_bidders_pairs, 0 AS joint_bidders_triples,
			0 AS anomalous_prices, 0 AS contract_fragmentation
		FROM indicators.contract_sum_increase AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
		UNION ALL
		SELECT role.bin, source.year, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0
		FROM partnerships.partnership_intensity_years AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
		UNION ALL
		SELECT role.bin, source.year, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0
		FROM indicators.accelerated_payments AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
		UNION ALL
		SELECT role.bin, source.year, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0
		FROM indicators.super_dumping AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
		UNION ALL
		SELECT role.bin, source.year, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0
		FROM indicators.minimal_dumping AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
		UNION ALL
		SELECT role.bin, source.year, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0
		FROM partnerships.joint_bidders_2_active AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.participant_bin_1, source.participant_bin_2]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
		UNION ALL
		SELECT role.bin, source.year, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
		FROM partnerships.joint_bidders_3_active AS source
		CROSS JOIN LATERAL unnest(ARRAY[
			source.participant_bin_1, source.participant_bin_2, source.participant_bin_3
		]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
		UNION ALL
		SELECT role.bin, source.year, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0
		FROM indicators.anomalous_prices AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
		UNION ALL
		SELECT role.bin, source.year, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1
		FROM indicators.contract_fragmentation AS source
		CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) AS role(bin)
		WHERE source.hidden = false AND source.year > 0
	) AS all_indicators
	GROUP BY bin, year
	HAVING (SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
			SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
			SUM(anomalous_prices) + SUM(contract_fragmentation)) > 0
),
updated AS (
	UPDATE analytics_company_indicator_yearly_counts AS existing
	SET
		contract_sum_increase = desired.contract_sum_increase,
		partnership_intensity = desired.partnership_intensity,
		accelerated_payments = desired.accelerated_payments,
		super_dumping = desired.super_dumping,
		minimal_dumping = desired.minimal_dumping,
		joint_bidders = desired.joint_bidders,
		joint_bidders_pairs = desired.joint_bidders_pairs,
		joint_bidders_triples = desired.joint_bidders_triples,
		anomalous_prices = desired.anomalous_prices,
		contract_fragmentation = desired.contract_fragmentation,
		total_count = desired.total_count,
		updated_at = desired.updated_at
	FROM desired
	WHERE existing.bin = desired.bin AND existing.year = desired.year
		AND (
			existing.contract_sum_increase IS DISTINCT FROM desired.contract_sum_increase
		OR existing.partnership_intensity IS DISTINCT FROM desired.partnership_intensity
		OR existing.accelerated_payments IS DISTINCT FROM desired.accelerated_payments
		OR existing.super_dumping IS DISTINCT FROM desired.super_dumping
		OR existing.minimal_dumping IS DISTINCT FROM desired.minimal_dumping
		OR existing.joint_bidders IS DISTINCT FROM desired.joint_bidders
		OR existing.joint_bidders_pairs IS DISTINCT FROM desired.joint_bidders_pairs
		OR existing.joint_bidders_triples IS DISTINCT FROM desired.joint_bidders_triples
		OR existing.anomalous_prices IS DISTINCT FROM desired.anomalous_prices
		OR existing.contract_fragmentation IS DISTINCT FROM desired.contract_fragmentation
		OR existing.total_count IS DISTINCT FROM desired.total_count
		)
	RETURNING existing.bin, existing.year
),
inserted AS (
	INSERT INTO analytics_company_indicator_yearly_counts (
		bin,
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
		total_count,
		updated_at
	)
	SELECT
		bin,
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
		total_count,
		updated_at
	FROM desired
	WHERE NOT EXISTS (
		SELECT 1
		FROM analytics_company_indicator_yearly_counts AS existing
		WHERE existing.bin = desired.bin AND existing.year = desired.year
	)
	ON CONFLICT (bin, year) DO UPDATE SET
		contract_sum_increase = EXCLUDED.contract_sum_increase,
		partnership_intensity = EXCLUDED.partnership_intensity,
		accelerated_payments = EXCLUDED.accelerated_payments,
		super_dumping = EXCLUDED.super_dumping,
		minimal_dumping = EXCLUDED.minimal_dumping,
		joint_bidders = EXCLUDED.joint_bidders,
		joint_bidders_pairs = EXCLUDED.joint_bidders_pairs,
		joint_bidders_triples = EXCLUDED.joint_bidders_triples,
		anomalous_prices = EXCLUDED.anomalous_prices,
		contract_fragmentation = EXCLUDED.contract_fragmentation,
		total_count = EXCLUDED.total_count,
		updated_at = EXCLUDED.updated_at
	WHERE
		analytics_company_indicator_yearly_counts.contract_sum_increase IS DISTINCT FROM EXCLUDED.contract_sum_increase
		OR analytics_company_indicator_yearly_counts.partnership_intensity IS DISTINCT FROM EXCLUDED.partnership_intensity
		OR analytics_company_indicator_yearly_counts.accelerated_payments IS DISTINCT FROM EXCLUDED.accelerated_payments
		OR analytics_company_indicator_yearly_counts.super_dumping IS DISTINCT FROM EXCLUDED.super_dumping
		OR analytics_company_indicator_yearly_counts.minimal_dumping IS DISTINCT FROM EXCLUDED.minimal_dumping
		OR analytics_company_indicator_yearly_counts.joint_bidders IS DISTINCT FROM EXCLUDED.joint_bidders
		OR analytics_company_indicator_yearly_counts.joint_bidders_pairs IS DISTINCT FROM EXCLUDED.joint_bidders_pairs
		OR analytics_company_indicator_yearly_counts.joint_bidders_triples IS DISTINCT FROM EXCLUDED.joint_bidders_triples
		OR analytics_company_indicator_yearly_counts.anomalous_prices IS DISTINCT FROM EXCLUDED.anomalous_prices
		OR analytics_company_indicator_yearly_counts.contract_fragmentation IS DISTINCT FROM EXCLUDED.contract_fragmentation
		OR analytics_company_indicator_yearly_counts.total_count IS DISTINCT FROM EXCLUDED.total_count
	RETURNING bin, year
)
DELETE FROM analytics_company_indicator_yearly_counts AS existing
WHERE NOT EXISTS (
	SELECT 1
	FROM desired
	WHERE desired.bin = existing.bin AND desired.year = existing.year
);

-- name: RefreshAnalyticsCompanyRiskYearly :exec
WITH risk_source AS MATERIALIZED (
	SELECT
		role.bin,
		contract.fin_year AS year,
		score.contract_id,
		score.score,
		score.risk_level
	FROM suspicious_contract_scores AS score
	INNER JOIN contracts AS contract ON contract.id = score.contract_id
	CROSS JOIN LATERAL (
		SELECT DISTINCT participant.bin
		FROM unnest(ARRAY[contract.customer_bin, contract.supplier_bin]) AS participant(bin)
		WHERE participant.bin <> ''
	) AS role
	WHERE contract.fin_year > 0 AND score.algorithm_version = 2 AND score.risk_level <> 'unknown'
), desired (
	bin,
	year,
	risk_score,
	suspicious_contracts_count,
	high_risk_contracts_count,
	medium_risk_contracts_count,
	low_risk_contracts_count,
	updated_at
) AS (
	SELECT
		bin,
		year,
		LEAST(100, GREATEST(0, ROUND(AVG(score) * 0.6 + MAX(score) * 0.4)))::int AS risk_score,
		COUNT(*)::int AS suspicious_contracts_count,
		COUNT(*) FILTER (WHERE risk_level = 'high')::int AS high_risk_contracts_count,
		COUNT(*) FILTER (WHERE risk_level = 'medium')::int AS medium_risk_contracts_count,
		COUNT(*) FILTER (WHERE risk_level = 'low')::int AS low_risk_contracts_count,
		NOW() AS updated_at
	FROM risk_source
	GROUP BY bin, year
), updated AS (
	UPDATE analytics_company_risk_yearly AS existing
	SET
		risk_score = desired.risk_score,
		suspicious_contracts_count = desired.suspicious_contracts_count,
		high_risk_contracts_count = desired.high_risk_contracts_count,
		medium_risk_contracts_count = desired.medium_risk_contracts_count,
		low_risk_contracts_count = desired.low_risk_contracts_count,
		updated_at = desired.updated_at
	FROM desired
	WHERE existing.bin = desired.bin AND existing.year = desired.year
		AND (
			existing.risk_score IS DISTINCT FROM desired.risk_score
			OR existing.suspicious_contracts_count IS DISTINCT FROM desired.suspicious_contracts_count
			OR existing.high_risk_contracts_count IS DISTINCT FROM desired.high_risk_contracts_count
			OR existing.medium_risk_contracts_count IS DISTINCT FROM desired.medium_risk_contracts_count
			OR existing.low_risk_contracts_count IS DISTINCT FROM desired.low_risk_contracts_count
		)
	RETURNING existing.bin, existing.year
), inserted AS (
	INSERT INTO analytics_company_risk_yearly (
		bin,
		year,
		risk_score,
		suspicious_contracts_count,
		high_risk_contracts_count,
		medium_risk_contracts_count,
		low_risk_contracts_count,
		updated_at
	)
	SELECT
		bin,
		year,
		risk_score,
		suspicious_contracts_count,
		high_risk_contracts_count,
		medium_risk_contracts_count,
		low_risk_contracts_count,
		updated_at
	FROM desired
	WHERE NOT EXISTS (
		SELECT 1
		FROM analytics_company_risk_yearly AS existing
		WHERE existing.bin = desired.bin AND existing.year = desired.year
	)
	ON CONFLICT (bin, year) DO NOTHING
	RETURNING bin, year
)
DELETE FROM analytics_company_risk_yearly AS existing
WHERE NOT EXISTS (
	SELECT 1
	FROM desired
	WHERE desired.bin = existing.bin AND desired.year = existing.year
);

-- name: RefreshAnalyticsCompanyRiskMonthly :exec
WITH latest_scores AS MATERIALIZED (
	SELECT DISTINCT ON (contract_id, DATE_TRUNC('month', calculated_at)) *
	FROM suspicious_contract_score_history
	WHERE algorithm_version = 2 AND risk_level <> 'unknown'
	ORDER BY contract_id, DATE_TRUNC('month', calculated_at), calculated_at DESC, id DESC
), risk_source AS MATERIALIZED (
	SELECT
		role.bin,
		contract.fin_year AS year,
		score.contract_id,
		score.score,
		DATE_TRUNC('month', score.calculated_at)::date AS period
	FROM latest_scores AS score
	INNER JOIN contracts AS contract ON contract.id = score.contract_id
	CROSS JOIN LATERAL (
		SELECT DISTINCT participant.bin
		FROM unnest(ARRAY[contract.customer_bin, contract.supplier_bin]) AS participant(bin)
		WHERE participant.bin <> ''
	) AS role
	WHERE contract.fin_year > 0
), desired (bin, year, period, risk_score, contracts_count, updated_at) AS (
	SELECT
		bin,
		year,
		period,
		LEAST(100, GREATEST(0, ROUND(AVG(score) * 0.6 + MAX(score) * 0.4)))::int AS risk_score,
		COUNT(DISTINCT contract_id)::int AS contracts_count,
		NOW() AS updated_at
	FROM risk_source
	GROUP BY bin, year, period
), updated AS (
	UPDATE analytics_company_risk_monthly AS existing
	SET
		risk_score = desired.risk_score,
		contracts_count = desired.contracts_count,
		updated_at = desired.updated_at
	FROM desired
	WHERE existing.bin = desired.bin
		AND existing.year = desired.year
		AND existing.period = desired.period
		AND (
			existing.risk_score IS DISTINCT FROM desired.risk_score
			OR existing.contracts_count IS DISTINCT FROM desired.contracts_count
		)
	RETURNING existing.bin, existing.year, existing.period
), inserted AS (
	INSERT INTO analytics_company_risk_monthly (
		bin,
		year,
		period,
		risk_score,
		contracts_count,
		updated_at
	)
	SELECT bin, year, period, risk_score, contracts_count, updated_at
	FROM desired
	WHERE NOT EXISTS (
		SELECT 1
		FROM analytics_company_risk_monthly AS existing
		WHERE existing.bin = desired.bin
			AND existing.year = desired.year
			AND existing.period = desired.period
	)
	ON CONFLICT (bin, year, period) DO NOTHING
	RETURNING bin, year, period
)
DELETE FROM analytics_company_risk_monthly AS existing
WHERE NOT EXISTS (
	SELECT 1
	FROM desired
	WHERE desired.bin = existing.bin
		AND desired.year = existing.year
		AND desired.period = existing.period
);

-- name: RefreshRegionalCompanySignals :exec
REFRESH MATERIALIZED VIEW CONCURRENTLY analytics_company_regional_signals;

-- name: RefreshRegionalCompanyRisk :exec
REFRESH MATERIALIZED VIEW CONCURRENTLY analytics_company_regional_risk;

-- name: RefreshRegionalCompanyRiskHistory :exec
REFRESH MATERIALIZED VIEW CONCURRENTLY analytics_company_regional_risk_history;
