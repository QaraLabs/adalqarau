-- name: ListIndicatorSignalCounts :many
SELECT
    summary.indicator,
    summary.total
FROM (
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[1])::text AS indicator,
        COUNT(*)::bigint AS total
    FROM indicators.contract_sum_increase csi
    WHERE csi.hidden = false AND csi.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR csi.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[2])::text,
        COUNT(*)::bigint
    FROM indicators.super_dumping sd
    WHERE sd.hidden = false AND sd.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR sd.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[3])::text,
        COUNT(*)::bigint
    FROM indicators.minimal_dumping md
    WHERE md.hidden = false AND md.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR md.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[4])::text,
        COUNT(*)::bigint
    FROM indicators.accelerated_payments ap
    WHERE ap.hidden = false AND ap.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR ap.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[5])::text,
        COUNT(*)::bigint
    FROM indicators.anomalous_prices anp
    WHERE anp.hidden = false AND anp.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR anp.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[6])::text,
        COUNT(*)::bigint
    FROM indicators.contract_fragmentation cf
    WHERE cf.hidden = false AND cf.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR cf.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[7])::text,
        COUNT(*)::bigint
    FROM partnerships.partnership_intensity_years pi
    WHERE pi.hidden = false AND pi.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR pi.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[8])::text,
        COUNT(*)::bigint
    FROM partnerships.joint_bidders_2_active jb2
    WHERE jb2.hidden = false AND jb2.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR jb2.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[9])::text,
        COUNT(*)::bigint
    FROM indicators.seasonal_year_end_spike syes
    WHERE syes.hidden = false AND syes.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR syes.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[10])::text,
        COUNT(*)::bigint
    FROM indicators.duplicate_plan_costs dpc
    WHERE dpc.hidden = false AND dpc.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR dpc.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[11])::text,
        COUNT(*)::bigint
	FROM indicators.unit_quantity_anomalies uqa
	WHERE uqa.hidden = false AND uqa.year = sqlc.arg(year)
		AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR uqa.region_id = ANY(sqlc.arg(region_ids)::int[]))
	UNION ALL
	SELECT ((sqlc.arg(indicator_ids)::text[])[12])::text, COUNT(DISTINCT dac.id)::bigint
	FROM indicators.direct_award_concentration dac
	CROSS JOIN LATERAL unnest(dac.contract_ids) AS contract(contract_id)
	INNER JOIN contracts c ON c.id = contract.contract_id
	WHERE dac.hidden = false AND dac.fin_year = sqlc.arg(year)
		AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR c.region_id = ANY(sqlc.arg(region_ids)::int[]))
	UNION ALL
	SELECT ((sqlc.arg(indicator_ids)::text[])[13])::text, COUNT(*)::bigint
	FROM indicators.repeated_need rn
	INNER JOIN contracts c ON c.id = rn.anchor_contract_id
	WHERE rn.hidden = false AND rn.year = sqlc.arg(year)
		AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR c.region_id = ANY(sqlc.arg(region_ids)::int[]))
	UNION ALL
	SELECT ((sqlc.arg(indicator_ids)::text[])[14])::text, COUNT(*)::bigint
	FROM indicators.multi_supplier_fragmentation msf
	WHERE msf.hidden = false AND msf.year = sqlc.arg(year)
		AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR msf.region_id = ANY(sqlc.arg(region_ids)::int[]))
	UNION ALL
	SELECT ((sqlc.arg(indicator_ids)::text[])[15])::text, COUNT(*)::bigint
	FROM indicators.payment_without_act pwa
	WHERE pwa.hidden = false AND pwa.fin_year = sqlc.arg(year)
		AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR pwa.region_id = ANY(sqlc.arg(region_ids)::int[]))
	UNION ALL
	SELECT ((sqlc.arg(indicator_ids)::text[])[16])::text, COUNT(DISTINCT ssc.id)::bigint
	FROM indicators.shared_supplier_contacts ssc
	INNER JOIN contracts c ON c.supplier_bin = ssc.supplier_bin
		AND c.id = c.root_id AND c.parent_id = 0
	WHERE ssc.hidden = false AND c.fin_year = sqlc.arg(year)
		AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR c.region_id = ANY(sqlc.arg(region_ids)::int[]))
	UNION ALL
	SELECT ((sqlc.arg(indicator_ids)::text[])[17])::text, COUNT(*)::bigint
	FROM indicators.anomalous_prepayment apr
	WHERE apr.hidden = false AND apr.fin_year = sqlc.arg(year)
		AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR apr.region_id = ANY(sqlc.arg(region_ids)::int[]))
) summary;

-- name: ListHomeIndicatorAnalyticsUpdatedAt :many
SELECT indicator, MAX(updated_at)::timestamptz AS updated_at
FROM analytics_indicators_by_year
WHERE indicator = ANY(sqlc.arg(indicators)::text[])
GROUP BY indicator;

-- name: ListHomeAvailableYears :many
SELECT DISTINCT csi.year AS year
FROM indicators.contract_sum_increase csi
WHERE csi.hidden = false AND csi.year > 0
ORDER BY csi.year DESC;

-- name: ListHomeIndicatorsByYear :many
SELECT indicator, label, fin_year, pending_count
FROM analytics_indicators_by_year
WHERE fin_year >= sqlc.arg(from_year) AND fin_year <= sqlc.arg(to_year)
ORDER BY indicator, fin_year;

-- name: ListProtectedHomeIndicatorsByYear :many
SELECT ((sqlc.arg(indicator_ids)::text[])[1])::text AS indicator, ((sqlc.arg(indicator_labels)::text[])[1])::text AS label, syes.year AS fin_year, COUNT(*)::bigint AS pending_count FROM indicators.seasonal_year_end_spike syes WHERE syes.hidden = false AND ((sqlc.arg(indicator_ids)::text[])[1]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND syes.year >= sqlc.arg(from_year) AND syes.year <= sqlc.arg(to_year) GROUP BY syes.year
UNION ALL
SELECT ((sqlc.arg(indicator_ids)::text[])[2])::text, ((sqlc.arg(indicator_labels)::text[])[2])::text, dpc.year, COUNT(*)::bigint FROM indicators.duplicate_plan_costs dpc WHERE dpc.hidden = false AND ((sqlc.arg(indicator_ids)::text[])[2]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND dpc.year >= sqlc.arg(from_year) AND dpc.year <= sqlc.arg(to_year) GROUP BY dpc.year
UNION ALL
SELECT ((sqlc.arg(indicator_ids)::text[])[3])::text, ((sqlc.arg(indicator_labels)::text[])[3])::text, uqa.year, COUNT(*)::bigint FROM indicators.unit_quantity_anomalies uqa WHERE uqa.hidden = false AND ((sqlc.arg(indicator_ids)::text[])[3]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND uqa.year >= sqlc.arg(from_year) AND uqa.year <= sqlc.arg(to_year) GROUP BY uqa.year
UNION ALL
SELECT ((sqlc.arg(indicator_ids)::text[])[4])::text, ((sqlc.arg(indicator_labels)::text[])[4])::text, dac.fin_year, COUNT(*)::bigint FROM indicators.direct_award_concentration dac WHERE dac.hidden = false AND ((sqlc.arg(indicator_ids)::text[])[4]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND dac.fin_year >= sqlc.arg(from_year) AND dac.fin_year <= sqlc.arg(to_year) GROUP BY dac.fin_year
UNION ALL
SELECT ((sqlc.arg(indicator_ids)::text[])[5])::text, ((sqlc.arg(indicator_labels)::text[])[5])::text, rn.year, COUNT(*)::bigint FROM indicators.repeated_need rn WHERE rn.hidden = false AND ((sqlc.arg(indicator_ids)::text[])[5]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND rn.year >= sqlc.arg(from_year) AND rn.year <= sqlc.arg(to_year) GROUP BY rn.year
UNION ALL
SELECT ((sqlc.arg(indicator_ids)::text[])[6])::text, ((sqlc.arg(indicator_labels)::text[])[6])::text, msf.year, COUNT(*)::bigint FROM indicators.multi_supplier_fragmentation msf WHERE msf.hidden = false AND ((sqlc.arg(indicator_ids)::text[])[6]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND msf.year >= sqlc.arg(from_year) AND msf.year <= sqlc.arg(to_year) GROUP BY msf.year
UNION ALL
SELECT ((sqlc.arg(indicator_ids)::text[])[7])::text, ((sqlc.arg(indicator_labels)::text[])[7])::text, pwa.fin_year, COUNT(*)::bigint FROM indicators.payment_without_act pwa WHERE pwa.hidden = false AND ((sqlc.arg(indicator_ids)::text[])[7]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND pwa.fin_year >= sqlc.arg(from_year) AND pwa.fin_year <= sqlc.arg(to_year) GROUP BY pwa.fin_year
UNION ALL
SELECT ((sqlc.arg(indicator_ids)::text[])[8])::text, ((sqlc.arg(indicator_labels)::text[])[8])::text, c.fin_year, COUNT(DISTINCT ssc.id)::bigint FROM indicators.shared_supplier_contacts ssc INNER JOIN contracts c ON c.supplier_bin = ssc.supplier_bin AND c.id = c.root_id AND c.parent_id = 0 WHERE ssc.hidden = false AND ((sqlc.arg(indicator_ids)::text[])[8]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND c.fin_year >= sqlc.arg(from_year) AND c.fin_year <= sqlc.arg(to_year) GROUP BY c.fin_year
UNION ALL
SELECT ((sqlc.arg(indicator_ids)::text[])[9])::text, ((sqlc.arg(indicator_labels)::text[])[9])::text, apr.fin_year, COUNT(*)::bigint FROM indicators.anomalous_prepayment apr WHERE apr.hidden = false AND ((sqlc.arg(indicator_ids)::text[])[9]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND apr.fin_year >= sqlc.arg(from_year) AND apr.fin_year <= sqlc.arg(to_year) GROUP BY apr.fin_year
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
SELECT indicator, label, indicator_count
FROM (
    SELECT ((sqlc.arg(indicator_ids)::text[])[1])::text AS indicator, ((sqlc.arg(indicator_labels)::text[])[1])::text AS label, COUNT(*) AS indicator_count
    FROM indicators.contract_sum_increase csi WHERE csi.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR csi.year = sqlc.arg(year)) AND csi.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[2])::text, ((sqlc.arg(indicator_labels)::text[])[2])::text, COUNT(*) FROM indicators.super_dumping sd WHERE sd.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR sd.year = sqlc.arg(year)) AND sd.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[3])::text, ((sqlc.arg(indicator_labels)::text[])[3])::text, COUNT(*) FROM indicators.minimal_dumping md WHERE md.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR md.year = sqlc.arg(year)) AND md.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[4])::text, ((sqlc.arg(indicator_labels)::text[])[4])::text, COUNT(*) FROM indicators.accelerated_payments ap WHERE ap.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR ap.year = sqlc.arg(year)) AND ap.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[5])::text, ((sqlc.arg(indicator_labels)::text[])[5])::text, COUNT(*) FROM indicators.anomalous_prices anp WHERE anp.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR anp.year = sqlc.arg(year)) AND anp.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[6])::text, ((sqlc.arg(indicator_labels)::text[])[6])::text, COUNT(*) FROM indicators.contract_fragmentation cf WHERE cf.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR cf.year = sqlc.arg(year)) AND cf.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[7])::text, ((sqlc.arg(indicator_labels)::text[])[7])::text, COUNT(*) FROM partnerships.partnership_intensity_years pi WHERE pi.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR pi.year = sqlc.arg(year)) AND pi.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[8])::text, ((sqlc.arg(indicator_labels)::text[])[8])::text, COUNT(*) FROM partnerships.joint_bidders_2_active jb2 WHERE jb2.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR jb2.year = sqlc.arg(year)) AND jb2.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[9])::text, ((sqlc.arg(indicator_labels)::text[])[9])::text, COUNT(*) FROM indicators.seasonal_year_end_spike syes WHERE syes.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR syes.year = sqlc.arg(year)) AND syes.hidden = false
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[10])::text, ((sqlc.arg(indicator_labels)::text[])[10])::text, COUNT(*) FROM indicators.duplicate_plan_costs dpc WHERE dpc.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR dpc.year = sqlc.arg(year)) AND dpc.hidden = false
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[11])::text, ((sqlc.arg(indicator_labels)::text[])[11])::text, COUNT(*) FROM indicators.unit_quantity_anomalies uqa WHERE uqa.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR uqa.year = sqlc.arg(year)) AND uqa.hidden = false
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[12])::text, ((sqlc.arg(indicator_labels)::text[])[12])::text, COUNT(DISTINCT dac.id) FROM indicators.direct_award_concentration dac CROSS JOIN LATERAL unnest(dac.contract_ids) AS contract(contract_id) INNER JOIN contracts c ON c.id = contract.contract_id WHERE c.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR dac.fin_year = sqlc.arg(year)) AND dac.hidden = false
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[13])::text, ((sqlc.arg(indicator_labels)::text[])[13])::text, COUNT(*) FROM indicators.repeated_need rn INNER JOIN contracts c ON c.id = rn.anchor_contract_id WHERE c.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR rn.year = sqlc.arg(year)) AND rn.hidden = false
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[14])::text, ((sqlc.arg(indicator_labels)::text[])[14])::text, COUNT(*) FROM indicators.multi_supplier_fragmentation msf WHERE msf.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR msf.year = sqlc.arg(year)) AND msf.hidden = false
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[15])::text, ((sqlc.arg(indicator_labels)::text[])[15])::text, COUNT(*) FROM indicators.payment_without_act pwa WHERE pwa.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR pwa.fin_year = sqlc.arg(year)) AND pwa.hidden = false
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[16])::text, ((sqlc.arg(indicator_labels)::text[])[16])::text, COUNT(DISTINCT ssc.id) FROM indicators.shared_supplier_contacts ssc INNER JOIN contracts c ON c.supplier_bin = ssc.supplier_bin AND c.id = c.root_id AND c.parent_id = 0 WHERE c.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR c.fin_year = sqlc.arg(year)) AND ssc.hidden = false
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[17])::text, ((sqlc.arg(indicator_labels)::text[])[17])::text, COUNT(*) FROM indicators.anomalous_prepayment apr WHERE apr.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR apr.fin_year = sqlc.arg(year)) AND apr.hidden = false
) indicators;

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
WITH all_indicators AS (
    SELECT ((sqlc.arg(indicator_ids)::text[])[1])::text AS indicator, ((sqlc.arg(indicator_labels)::text[])[1])::text AS label, csi.year AS year, COUNT(*) AS indicator_count
    FROM indicators.contract_sum_increase csi WHERE csi.region_id = sqlc.arg(region_id) AND csi.year >= sqlc.arg(from_year) AND csi.year <= sqlc.arg(to_year) AND csi.hidden = false GROUP BY csi.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[2])::text, ((sqlc.arg(indicator_labels)::text[])[2])::text, sd.year, COUNT(*) FROM indicators.super_dumping sd WHERE sd.region_id = sqlc.arg(region_id) AND sd.year >= sqlc.arg(from_year) AND sd.year <= sqlc.arg(to_year) AND sd.hidden = false GROUP BY sd.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[3])::text, ((sqlc.arg(indicator_labels)::text[])[3])::text, md.year, COUNT(*) FROM indicators.minimal_dumping md WHERE md.region_id = sqlc.arg(region_id) AND md.year >= sqlc.arg(from_year) AND md.year <= sqlc.arg(to_year) AND md.hidden = false GROUP BY md.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[4])::text, ((sqlc.arg(indicator_labels)::text[])[4])::text, ap.year, COUNT(*) FROM indicators.accelerated_payments ap WHERE ap.region_id = sqlc.arg(region_id) AND ap.year >= sqlc.arg(from_year) AND ap.year <= sqlc.arg(to_year) AND ap.hidden = false GROUP BY ap.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[5])::text, ((sqlc.arg(indicator_labels)::text[])[5])::text, anp.year, COUNT(*) FROM indicators.anomalous_prices anp WHERE anp.region_id = sqlc.arg(region_id) AND anp.year >= sqlc.arg(from_year) AND anp.year <= sqlc.arg(to_year) AND anp.hidden = false GROUP BY anp.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[6])::text, ((sqlc.arg(indicator_labels)::text[])[6])::text, cf.year, COUNT(*) FROM indicators.contract_fragmentation cf WHERE cf.region_id = sqlc.arg(region_id) AND cf.year >= sqlc.arg(from_year) AND cf.year <= sqlc.arg(to_year) AND cf.hidden = false GROUP BY cf.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[9])::text, ((sqlc.arg(indicator_labels)::text[])[9])::text, syes.year, COUNT(*) FROM indicators.seasonal_year_end_spike syes WHERE syes.region_id = sqlc.arg(region_id) AND syes.year >= sqlc.arg(from_year) AND syes.year <= sqlc.arg(to_year) AND syes.hidden = false GROUP BY syes.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[10])::text, ((sqlc.arg(indicator_labels)::text[])[10])::text, dpc.year, COUNT(*) FROM indicators.duplicate_plan_costs dpc WHERE dpc.region_id = sqlc.arg(region_id) AND dpc.year >= sqlc.arg(from_year) AND dpc.year <= sqlc.arg(to_year) AND dpc.hidden = false GROUP BY dpc.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[11])::text, ((sqlc.arg(indicator_labels)::text[])[11])::text, uqa.year, COUNT(*) FROM indicators.unit_quantity_anomalies uqa WHERE uqa.region_id = sqlc.arg(region_id) AND uqa.year >= sqlc.arg(from_year) AND uqa.year <= sqlc.arg(to_year) AND uqa.hidden = false GROUP BY uqa.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[7])::text, ((sqlc.arg(indicator_labels)::text[])[7])::text, pi.year, COUNT(*) FROM partnerships.partnership_intensity_years pi WHERE pi.region_id = sqlc.arg(region_id) AND pi.year >= sqlc.arg(from_year) AND pi.year <= sqlc.arg(to_year) AND pi.hidden = false GROUP BY pi.year
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[8])::text, ((sqlc.arg(indicator_labels)::text[])[8])::text, jb2.year, COUNT(*) FROM partnerships.joint_bidders_2_active jb2 WHERE jb2.region_id = sqlc.arg(region_id) AND jb2.year >= sqlc.arg(from_year) AND jb2.year <= sqlc.arg(to_year) AND jb2.hidden = false GROUP BY jb2.year
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[12])::text, ((sqlc.arg(indicator_labels)::text[])[12])::text, dac.fin_year, COUNT(DISTINCT dac.id) FROM indicators.direct_award_concentration dac CROSS JOIN LATERAL unnest(dac.contract_ids) AS contract(contract_id) INNER JOIN contracts c ON c.id = contract.contract_id WHERE c.region_id = sqlc.arg(region_id) AND dac.fin_year >= sqlc.arg(from_year) AND dac.fin_year <= sqlc.arg(to_year) AND dac.hidden = false GROUP BY dac.fin_year
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[13])::text, ((sqlc.arg(indicator_labels)::text[])[13])::text, rn.year, COUNT(*) FROM indicators.repeated_need rn INNER JOIN contracts c ON c.id = rn.anchor_contract_id WHERE c.region_id = sqlc.arg(region_id) AND rn.year >= sqlc.arg(from_year) AND rn.year <= sqlc.arg(to_year) AND rn.hidden = false GROUP BY rn.year
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[14])::text, ((sqlc.arg(indicator_labels)::text[])[14])::text, msf.year, COUNT(*) FROM indicators.multi_supplier_fragmentation msf WHERE msf.region_id = sqlc.arg(region_id) AND msf.year >= sqlc.arg(from_year) AND msf.year <= sqlc.arg(to_year) AND msf.hidden = false GROUP BY msf.year
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[15])::text, ((sqlc.arg(indicator_labels)::text[])[15])::text, pwa.fin_year, COUNT(*) FROM indicators.payment_without_act pwa WHERE pwa.region_id = sqlc.arg(region_id) AND pwa.fin_year >= sqlc.arg(from_year) AND pwa.fin_year <= sqlc.arg(to_year) AND pwa.hidden = false GROUP BY pwa.fin_year
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[16])::text, ((sqlc.arg(indicator_labels)::text[])[16])::text, c.fin_year, COUNT(DISTINCT ssc.id) FROM indicators.shared_supplier_contacts ssc INNER JOIN contracts c ON c.supplier_bin = ssc.supplier_bin AND c.id = c.root_id AND c.parent_id = 0 WHERE c.region_id = sqlc.arg(region_id) AND c.fin_year >= sqlc.arg(from_year) AND c.fin_year <= sqlc.arg(to_year) AND ssc.hidden = false GROUP BY c.fin_year
	UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[17])::text, ((sqlc.arg(indicator_labels)::text[])[17])::text, apr.fin_year, COUNT(*) FROM indicators.anomalous_prepayment apr WHERE apr.region_id = sqlc.arg(region_id) AND apr.fin_year >= sqlc.arg(from_year) AND apr.fin_year <= sqlc.arg(to_year) AND apr.hidden = false GROUP BY apr.fin_year
)
SELECT indicator, label, year, indicator_count FROM all_indicators ORDER BY indicator, year;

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
