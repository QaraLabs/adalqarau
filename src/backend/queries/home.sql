-- name: ListIndicatorSignalCounts :many
WITH catalog AS (
	SELECT indicator, ordinality
	FROM unnest(sqlc.arg(indicator_ids)::text[]) WITH ORDINALITY ids(indicator, ordinality)
), counts AS (
	SELECT yearly.indicator, yearly.pending_count AS total
	FROM analytics_indicators_by_year yearly
	WHERE yearly.fin_year = sqlc.arg(year)
		AND cardinality(sqlc.arg(region_ids)::int[]) = 0
	UNION ALL
	SELECT regional.indicator, SUM(regional.pending_count)::bigint
	FROM analytics_indicators_by_region regional
	WHERE regional.fin_year = sqlc.arg(year)
		AND cardinality(sqlc.arg(region_ids)::int[]) > 0
		AND regional.region_id = ANY(sqlc.arg(region_ids)::int[])
	GROUP BY regional.indicator
)
SELECT catalog.indicator::text AS indicator, COALESCE(counts.total, 0)::bigint AS total
FROM catalog
LEFT JOIN counts USING (indicator)
ORDER BY catalog.ordinality;

-- name: ListHomeIndicatorAnalyticsUpdatedAt :many
SELECT indicator, MAX(updated_at)::timestamptz AS updated_at
FROM analytics_indicators_by_year
WHERE indicator = ANY(sqlc.arg(indicators)::text[])
GROUP BY indicator;

-- name: ListHomeAvailableYears :many
SELECT fin_year AS year
FROM analytics_indicators_by_year
WHERE indicator = sqlc.arg(indicator)
	AND fin_year > 0
	AND pending_count > 0
ORDER BY fin_year DESC;

-- name: ListHomeIndicatorsByYear :many
SELECT indicator, label, fin_year, pending_count
FROM analytics_indicators_by_year
WHERE fin_year >= sqlc.arg(from_year) AND fin_year <= sqlc.arg(to_year)
ORDER BY indicator, fin_year;

-- name: ListProtectedHomeIndicatorsByYear :many
SELECT indicator, label, fin_year, pending_count
FROM analytics_indicators_by_year
WHERE indicator = ANY(sqlc.arg(allowed_indicator_ids)::text[])
    AND fin_year >= sqlc.arg(from_year)
    AND fin_year <= sqlc.arg(to_year)
ORDER BY indicator, fin_year;

-- name: ListHomeIndicatorsByRegion :many
SELECT region_id, region_name, indicator, label, pending_count, total_contracts,
    COALESCE(contracts_10m_count, 0)::bigint AS contracts_10m_count,
    COALESCE(direct_contracts_count, 0)::bigint AS direct_contracts_count,
    COALESCE(items_100k_count, 0)::bigint AS items_100k_count,
    COALESCE(unique_pairs_count, 0)::bigint AS unique_pairs_count
FROM analytics_indicators_by_region
WHERE fin_year = sqlc.arg(year)
ORDER BY region_id, indicator;

-- name: ListHomeRegions :many
SELECT region_id, COALESCE(values[1], '')::text AS region_name
FROM regions
WHERE region_id > 0
ORDER BY region_id;

-- name: ListPendingHomeIndicatorsForRegion :many
WITH catalog AS (
	SELECT ids.indicator, labels.label, ids.ordinality
	FROM unnest(sqlc.arg(indicator_ids)::text[]) WITH ORDINALITY ids(indicator, ordinality)
	JOIN unnest(sqlc.arg(indicator_labels)::text[]) WITH ORDINALITY labels(label, ordinality)
		USING (ordinality)
), counts AS (
	SELECT indicator, SUM(pending_count)::bigint AS indicator_count
	FROM analytics_indicators_by_region
	WHERE region_id = sqlc.arg(region_id)
		AND (sqlc.arg(year)::int <= 0 OR fin_year = sqlc.arg(year))
	GROUP BY indicator
)
SELECT catalog.indicator::text AS indicator, catalog.label::text AS label,
	COALESCE(counts.indicator_count, 0)::bigint AS indicator_count
FROM catalog
LEFT JOIN counts USING (indicator)
ORDER BY catalog.ordinality;

-- name: GetHomeRegionContractsCountByYear :one
SELECT COALESCE(contracts_count, 0)::bigint
FROM analytics_regional_trends
WHERE region_id = sqlc.arg(region_id) AND fin_year = sqlc.arg(year);

-- name: GetHomeRegionContractsCount :one
SELECT COALESCE(total_contracts, 0)::bigint
FROM analytics_indicators_by_region
WHERE region_id = sqlc.arg(region_id)
LIMIT 1;

-- name: ListHomeMarketStats :many
SELECT fin_year, contract_count, unique_suppliers, unique_customers,
    COALESCE(contracts_10m_count, 0)::bigint AS contracts_10m_count,
    COALESCE(direct_contracts_count, 0)::bigint AS direct_contracts_count,
    COALESCE(items_100k_count, 0)::bigint AS items_100k_count,
    COALESCE(unique_pairs_count, 0)::bigint AS unique_pairs_count
FROM analytics_market_stats
WHERE fin_year >= sqlc.arg(from_year) AND fin_year <= sqlc.arg(to_year)
ORDER BY fin_year ASC;

-- name: ListHomeTenderCompetition :many
SELECT fin_year, avg_participants::float8 AS avg_participants, total_tenders
FROM analytics_tender_competition
WHERE exclude_direct_procurement = sqlc.arg(exclude_direct_procurement)
    AND fin_year >= sqlc.arg(from_year) AND fin_year <= sqlc.arg(to_year)
ORDER BY fin_year ASC;

-- name: ListHomeParticipantDistribution :many
SELECT participant_count, tender_count, label, total_tenders
FROM analytics_participant_distribution
WHERE exclude_direct_procurement = sqlc.arg(exclude_direct_procurement)
ORDER BY participant_count ASC;

-- name: ListHomeHighRiskCobidderPairs :many
SELECT year, COUNT(*)::bigint AS pair_count
FROM partnerships.joint_bidders_2_active jb2
WHERE jb2.year >= sqlc.arg(from_year) AND jb2.year <= sqlc.arg(to_year)
    AND max_percentage >= sqlc.arg(threshold)
GROUP BY jb2.year ORDER BY year ASC;

-- name: ListHomeHighRiskCobidderTriples :many
SELECT year, COUNT(*)::bigint AS pair_count
FROM partnerships.joint_bidders_3_active jb3
WHERE jb3.year >= sqlc.arg(from_year) AND jb3.year <= sqlc.arg(to_year)
    AND max_percentage >= sqlc.arg(threshold)
GROUP BY jb3.year ORDER BY year ASC;

-- name: ListHomeHighRiskCobidderQuadruples :many
SELECT year, COUNT(*)::bigint AS pair_count
FROM partnerships.joint_bidders_4_years jb4
WHERE jb4.year >= sqlc.arg(from_year) AND jb4.year <= sqlc.arg(to_year)
    AND max_percentage >= sqlc.arg(threshold)
GROUP BY jb4.year ORDER BY year ASC;

-- name: ListHomePartnershipByTradeMethod :many
SELECT trade_method, trade_method_kk, fin_year, pair_count
FROM analytics_partnership_by_trade_method
WHERE fin_year >= sqlc.arg(from_year) AND fin_year <= sqlc.arg(to_year)
ORDER BY trade_method, fin_year;

-- name: ListHomeRegionalTrends :many
SELECT fin_year, contracts_count, contracts_10m_count, direct_contracts_count,
    items_100k_count, unique_pairs_count
FROM analytics_regional_trends
WHERE region_id = sqlc.arg(region_id)
    AND fin_year >= sqlc.arg(from_year) AND fin_year <= sqlc.arg(to_year)
ORDER BY fin_year ASC;

-- name: ListHomeRegionalIndicatorCounts :many
SELECT
	indicator,
	label,
	fin_year AS year,
	pending_count AS indicator_count
FROM analytics_indicators_by_region
WHERE region_id = sqlc.arg(region_id)
	AND fin_year >= sqlc.arg(from_year)
	AND fin_year <= sqlc.arg(to_year)
	AND indicator = ANY(sqlc.arg(indicator_ids)::text[])
	AND pending_count > 0
ORDER BY indicator, fin_year;

-- name: ListHomePartnershipGraphEdges :many
SELECT customer_bin AS source_bin, supplier_bin AS target_bin, COALESCE(count, 0)::bigint AS edge_count,
    COALESCE(customer_percentage, 0)::float8 AS customer_percentage,
    COALESCE(supplier_percentage, 0)::float8 AS supplier_percentage,
    region_id, id AS indicator_id
FROM partnerships.partnership_intensity_years pi
WHERE pi.year = sqlc.arg(year) AND pi.hidden = false AND COALESCE(count, 0) >= sqlc.arg(min_edge_weight)::int
    AND (
        sqlc.arg(min_percentage_fraction)::float8 <= 0
        OR GREATEST(COALESCE(customer_percentage, 0), COALESCE(supplier_percentage, 0))::float8 >= sqlc.arg(min_percentage_fraction)::float8
    )
    AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR pi.region_id = ANY(sqlc.arg(region_ids)::int[]))
    AND (sqlc.arg(focus_bin)::text = '' OR customer_bin = sqlc.arg(focus_bin) OR supplier_bin = sqlc.arg(focus_bin))
ORDER BY count DESC
LIMIT CASE WHEN sqlc.arg(max_edges)::int > 0 THEN sqlc.arg(max_edges)::int ELSE NULL END;

-- name: ListHomeJointBiddersGraphEdges :many
SELECT participant_bin_1 AS source_bin, participant_bin_2 AS target_bin, joint_tender_count::bigint AS edge_count,
    max_percentage::float8 AS customer_percentage, max_percentage::float8 AS supplier_percentage,
    region_id, id AS indicator_id
FROM partnerships.joint_bidders_2_active jb2
WHERE jb2.year = sqlc.arg(year) AND jb2.hidden = false AND joint_tender_count >= sqlc.arg(min_edge_weight)
    AND (sqlc.arg(min_percentage)::double precision <= 0 OR max_percentage >= sqlc.arg(min_percentage))
    AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR jb2.region_id = ANY(sqlc.arg(region_ids)::int[]))
    AND (sqlc.arg(focus_bin)::text = '' OR participant_bin_1 = sqlc.arg(focus_bin) OR participant_bin_2 = sqlc.arg(focus_bin))
ORDER BY joint_tender_count DESC
LIMIT CASE WHEN sqlc.arg(max_edges)::int > 0 THEN sqlc.arg(max_edges)::int ELSE NULL END;

-- name: ListHomeCompanyNames :many
SELECT DISTINCT ON (bin) bin, COALESCE(name_ru, '')::text AS name
FROM company
WHERE bin = ANY(sqlc.arg(bins)::text[]);
