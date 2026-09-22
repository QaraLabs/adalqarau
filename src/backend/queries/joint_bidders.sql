-- name: GetJointBiddersPairs :many
SELECT
    fc.id, fc.participant_bin_1, fc.participant_bin_2, fc.joint_tender_count,
    fc.participant_1_total, fc.participant_2_total, fc.participant_1_percentage,
    fc.participant_2_percentage, fc.max_percentage, fc.region_id, fc.year, fc.month,
    collusion.distinct_winner_count AS collusion_distinct_winner_count,
    collusion.winner_switch_count AS collusion_winner_switch_count,
    collusion.distinct_customer_count AS collusion_distinct_customer_count,
    collusion.single_customer AS collusion_single_customer,
    collusion.market_enstru_family AS collusion_market_enstru_family,
    collusion.market_tender_count AS collusion_market_tender_count,
    collusion.market_supplier_count AS collusion_market_supplier_count
FROM partnerships.joint_bidders_2_active fc
LEFT JOIN partnerships.joint_bidders_collusion_active collusion
  ON collusion.participant_count = 2
 AND collusion.participant_bin_1 = fc.participant_bin_1
 AND collusion.participant_bin_2 = fc.participant_bin_2
 AND collusion.participant_bin_3 = ''
WHERE fc.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR fc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR fc.month = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR fc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (sqlc.arg('participant_count')::int = 0 OR sqlc.arg('participant_count')::int = 2)
    AND (sqlc.arg('minimum_joint_tender_count')::int = 0 OR fc.joint_tender_count >= sqlc.arg('minimum_joint_tender_count')::int)
    AND (COALESCE(cardinality(sqlc.arg('filter_bins')::text[]), 0) = 0 OR NOT EXISTS (
        SELECT 1 FROM unnest(sqlc.arg('filter_bins')::text[]) requested(bin)
        WHERE requested.bin <> ALL(ARRAY[fc.participant_bin_1, fc.participant_bin_2])
    ))
    AND (sqlc.narg('customer_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%' OR EXISTS (
        SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2]) AND c.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'
    ))
    AND (sqlc.narg('supplier_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR EXISTS (
        SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2]) AND c.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'
    ))
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR fc.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL OR CAST(fc.id AS text) ILIKE '%' || sqlc.narg('id_search_text') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM tender_participants tp
        INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND c.fin_year = fc.year
            AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[])
    ))
ORDER BY
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND sqlc.arg('sort_asc')::bool THEN fc.id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND NOT sqlc.arg('sort_asc')::bool THEN fc.id END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'joint_tender_count' AND sqlc.arg('sort_asc')::bool THEN fc.joint_tender_count END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'joint_tender_count' AND NOT sqlc.arg('sort_asc')::bool THEN fc.joint_tender_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'max_percentage' AND sqlc.arg('sort_asc')::bool THEN fc.max_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'max_percentage' AND NOT sqlc.arg('sort_asc')::bool THEN fc.max_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'region_id' AND sqlc.arg('sort_asc')::bool THEN fc.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'region_id' AND NOT sqlc.arg('sort_asc')::bool THEN fc.region_id END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'year' AND sqlc.arg('sort_asc')::bool THEN fc.year END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'year' AND NOT sqlc.arg('sort_asc')::bool THEN fc.year END DESC NULLS LAST,
    fc.id ASC
LIMIT sqlc.arg('limit_count') OFFSET sqlc.arg('offset_count');

-- name: GetJointBiddersPairsAll :many
SELECT
    fc.id, fc.participant_bin_1, fc.participant_bin_2, fc.joint_tender_count,
    fc.participant_1_total, fc.participant_2_total, fc.participant_1_percentage,
    fc.participant_2_percentage, fc.max_percentage, fc.region_id, fc.year, fc.month,
    collusion.distinct_winner_count AS collusion_distinct_winner_count,
    collusion.winner_switch_count AS collusion_winner_switch_count,
    collusion.distinct_customer_count AS collusion_distinct_customer_count,
    collusion.single_customer AS collusion_single_customer,
    collusion.market_enstru_family AS collusion_market_enstru_family,
    collusion.market_tender_count AS collusion_market_tender_count,
    collusion.market_supplier_count AS collusion_market_supplier_count
FROM partnerships.joint_bidders_2_active fc
LEFT JOIN partnerships.joint_bidders_collusion_active collusion
  ON collusion.participant_count = 2
 AND collusion.participant_bin_1 = fc.participant_bin_1
 AND collusion.participant_bin_2 = fc.participant_bin_2
 AND collusion.participant_bin_3 = ''
WHERE fc.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR fc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR fc.month = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR fc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (sqlc.arg('participant_count')::int = 0 OR sqlc.arg('participant_count')::int = 2)
    AND (sqlc.arg('minimum_joint_tender_count')::int = 0 OR fc.joint_tender_count >= sqlc.arg('minimum_joint_tender_count')::int)
    AND (COALESCE(cardinality(sqlc.arg('filter_bins')::text[]), 0) = 0 OR NOT EXISTS (SELECT 1 FROM unnest(sqlc.arg('filter_bins')::text[]) requested(bin) WHERE requested.bin <> ALL(ARRAY[fc.participant_bin_1, fc.participant_bin_2])))
    AND (sqlc.narg('customer_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%' OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2]) AND c.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2]) AND c.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR fc.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL OR CAST(fc.id AS text) ILIKE '%' || sqlc.narg('id_search_text') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1 AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[])
    ))
ORDER BY fc.max_percentage DESC NULLS LAST, fc.id ASC;

-- name: CountJointBiddersPairs :one
SELECT COUNT(*)
FROM partnerships.joint_bidders_2_active fc
WHERE fc.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR fc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR fc.month = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR fc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (sqlc.arg('participant_count')::int = 0 OR sqlc.arg('participant_count')::int = 2)
    AND (sqlc.arg('minimum_joint_tender_count')::int = 0 OR fc.joint_tender_count >= sqlc.arg('minimum_joint_tender_count')::int)
    AND (COALESCE(cardinality(sqlc.arg('filter_bins')::text[]), 0) = 0 OR NOT EXISTS (SELECT 1 FROM unnest(sqlc.arg('filter_bins')::text[]) requested(bin) WHERE requested.bin <> ALL(ARRAY[fc.participant_bin_1, fc.participant_bin_2])))
    AND (sqlc.narg('customer_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%' OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2]) AND c.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2]) AND c.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR fc.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL OR CAST(fc.id AS text) ILIKE '%' || sqlc.narg('id_search_text') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1 AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[])
    ));

-- name: GetJointBiddersTriples :many
SELECT
    fc.id, fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3,
    fc.joint_tender_count, fc.participant_1_total, fc.participant_2_total,
    fc.participant_3_total, fc.participant_1_percentage, fc.participant_2_percentage,
    fc.participant_3_percentage, fc.max_percentage, fc.region_id, fc.year, fc.month,
    collusion.distinct_winner_count AS collusion_distinct_winner_count,
    collusion.winner_switch_count AS collusion_winner_switch_count,
    collusion.distinct_customer_count AS collusion_distinct_customer_count,
    collusion.single_customer AS collusion_single_customer,
    collusion.market_enstru_family AS collusion_market_enstru_family,
    collusion.market_tender_count AS collusion_market_tender_count,
    collusion.market_supplier_count AS collusion_market_supplier_count
FROM partnerships.joint_bidders_3_active fc
LEFT JOIN partnerships.joint_bidders_collusion_active collusion
  ON collusion.participant_count = 3
 AND collusion.participant_bin_1 = fc.participant_bin_1
 AND collusion.participant_bin_2 = fc.participant_bin_2
 AND collusion.participant_bin_3 = fc.participant_bin_3
WHERE fc.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR fc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR fc.month = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR fc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (sqlc.arg('participant_count')::int = 0 OR sqlc.arg('participant_count')::int = 3)
    AND (sqlc.arg('minimum_joint_tender_count')::int = 0 OR fc.joint_tender_count >= sqlc.arg('minimum_joint_tender_count')::int)
    AND (COALESCE(cardinality(sqlc.arg('filter_bins')::text[]), 0) = 0 OR NOT EXISTS (SELECT 1 FROM unnest(sqlc.arg('filter_bins')::text[]) requested(bin) WHERE requested.bin <> ALL(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3])))
    AND (sqlc.narg('customer_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%' OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('customer_search') || '%' OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3]) AND c.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3]) AND c.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR fc.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL OR CAST(fc.id AS text) ILIKE '%' || sqlc.narg('id_search_text') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_3)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_3)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[])
    ))
ORDER BY
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND sqlc.arg('sort_asc')::bool THEN fc.id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND NOT sqlc.arg('sort_asc')::bool THEN fc.id END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'joint_tender_count' AND sqlc.arg('sort_asc')::bool THEN fc.joint_tender_count END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'joint_tender_count' AND NOT sqlc.arg('sort_asc')::bool THEN fc.joint_tender_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'max_percentage' AND sqlc.arg('sort_asc')::bool THEN fc.max_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'max_percentage' AND NOT sqlc.arg('sort_asc')::bool THEN fc.max_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'region_id' AND sqlc.arg('sort_asc')::bool THEN fc.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'region_id' AND NOT sqlc.arg('sort_asc')::bool THEN fc.region_id END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'year' AND sqlc.arg('sort_asc')::bool THEN fc.year END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'year' AND NOT sqlc.arg('sort_asc')::bool THEN fc.year END DESC NULLS LAST,
    fc.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetJointBiddersTriplesAll :many
SELECT
    fc.id,
    fc.participant_bin_1,
    fc.participant_bin_2,
    fc.participant_bin_3,
    fc.joint_tender_count,
    fc.participant_1_total,
    fc.participant_2_total,
    fc.participant_3_total,
    fc.participant_1_percentage,
    fc.participant_2_percentage,
    fc.participant_3_percentage,
    fc.max_percentage,
    fc.region_id,
    fc.year,
    fc.month,
    collusion.distinct_winner_count AS collusion_distinct_winner_count,
    collusion.winner_switch_count AS collusion_winner_switch_count,
    collusion.distinct_customer_count AS collusion_distinct_customer_count,
    collusion.single_customer AS collusion_single_customer,
    collusion.market_enstru_family AS collusion_market_enstru_family,
    collusion.market_tender_count AS collusion_market_tender_count,
    collusion.market_supplier_count AS collusion_market_supplier_count
FROM partnerships.joint_bidders_3_active fc
LEFT JOIN partnerships.joint_bidders_collusion_active collusion
  ON collusion.participant_count = 3
 AND collusion.participant_bin_1 = fc.participant_bin_1
 AND collusion.participant_bin_2 = fc.participant_bin_2
 AND collusion.participant_bin_3 = fc.participant_bin_3
WHERE fc.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR fc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR fc.month = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR fc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (sqlc.arg('participant_count')::int = 0 OR sqlc.arg('participant_count')::int = 3)
    AND (sqlc.arg('minimum_joint_tender_count')::int = 0 OR fc.joint_tender_count >= sqlc.arg('minimum_joint_tender_count')::int)
    AND (COALESCE(cardinality(sqlc.arg('filter_bins')::text[]), 0) = 0 OR NOT EXISTS (SELECT 1 FROM unnest(sqlc.arg('filter_bins')::text[]) requested(bin) WHERE requested.bin <> ALL(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3])))
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3]) AND c.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    )
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3]) AND c.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    )
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR fc.id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(fc.id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%'
    )
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_3)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_3)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[])
    ))
ORDER BY fc.max_percentage DESC NULLS LAST, fc.id ASC;

-- name: CountJointBiddersTriples :one
SELECT COUNT(*)
FROM partnerships.joint_bidders_3_active fc
WHERE fc.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR fc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR fc.month = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR fc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (sqlc.arg('participant_count')::int = 0 OR sqlc.arg('participant_count')::int = 3)
    AND (sqlc.arg('minimum_joint_tender_count')::int = 0 OR fc.joint_tender_count >= sqlc.arg('minimum_joint_tender_count')::int)
    AND (COALESCE(cardinality(sqlc.arg('filter_bins')::text[]), 0) = 0 OR NOT EXISTS (SELECT 1 FROM unnest(sqlc.arg('filter_bins')::text[]) requested(bin) WHERE requested.bin <> ALL(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3])))
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3]) AND c.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    )
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3]) AND c.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    )
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR fc.id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(fc.id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%'
    )
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_3)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_3)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[])
    ));

-- name: ListJointBiddersYears :many
SELECT fin_year
FROM analytics_indicators_by_year
WHERE indicator = 'JOINT_BIDDERS'
    AND pending_count > 0
ORDER BY fin_year DESC;

-- name: ListJointBidderContracts :many
WITH joint_tenders AS (
    SELECT tp.trd_buy_id
    FROM tender_participants tp
    WHERE tp.supplier_bin = ANY(sqlc.arg('bins')::text[])
    GROUP BY tp.trd_buy_id
    HAVING COUNT(DISTINCT tp.supplier_bin) = cardinality(sqlc.arg('bins')::text[])
)
SELECT
    c.id,
    c.contract_sum,
    c.fakt_sum,
    c.root_id,
    c.parent_id,
    c.customer_bin,
    c.supplier_bin,
    COALESCE(c.crdate::text, '')::text AS crdate,
    COALESCE(c.last_update_date::text, '')::text AS last_update_date,
    c.fin_year,
    c.fakt_trade_name
FROM contracts c
WHERE c.trd_buy_id IN (SELECT trd_buy_id FROM joint_tenders)
    AND (sqlc.arg('year')::integer = 0 OR c.fin_year = sqlc.arg('year')::integer)
    AND (sqlc.narg('month')::integer IS NULL
        OR COALESCE(EXTRACT(MONTH FROM c.crdate)::integer, 0) = sqlc.narg('month')::integer)
    AND (
        COALESCE(cardinality(sqlc.arg('region_ids')::integer[]), 0) = 0
        OR c.region_id = ANY(sqlc.arg('region_ids')::integer[])
    )
ORDER BY c.crdate DESC NULLS LAST, c.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountJointBidderContracts :one
WITH joint_tenders AS (
    SELECT tp.trd_buy_id
    FROM tender_participants tp
    WHERE tp.supplier_bin = ANY(sqlc.arg('bins')::text[])
    GROUP BY tp.trd_buy_id
    HAVING COUNT(DISTINCT tp.supplier_bin) = cardinality(sqlc.arg('bins')::text[])
)
SELECT COUNT(*)
FROM contracts c
WHERE c.trd_buy_id IN (SELECT trd_buy_id FROM joint_tenders)
    AND (sqlc.arg('year')::integer = 0 OR c.fin_year = sqlc.arg('year')::integer)
    AND (sqlc.narg('month')::integer IS NULL
        OR COALESCE(EXTRACT(MONTH FROM c.crdate)::integer, 0) = sqlc.narg('month')::integer)
    AND (
        COALESCE(cardinality(sqlc.arg('region_ids')::integer[]), 0) = 0
        OR c.region_id = ANY(sqlc.arg('region_ids')::integer[])
    );

-- name: RequestJointBiddersRecalculation :one
UPDATE partnerships.joint_bidders_recalculation_request
SET requested_generation = requested_generation + 1,
    request_reason = sqlc.arg('reason')::text,
    requested_at = NOW(),
    capacity_attested_at = NULL
WHERE singleton
RETURNING requested_generation;

-- name: MarkJointBiddersAnalyticsCompleted :one
UPDATE partnerships.joint_bidders_recalculation_request
SET analytics_generation = published_generation
WHERE singleton
  AND analytics_generation < published_generation
RETURNING analytics_generation;

-- name: AttestJointBiddersCapacity :one
SELECT partnerships.attest_joint_bidders_capacity()::boolean AS attested;

-- name: StartOrResumeJointBiddersRecalculation :one
WITH lock_acquired AS MATERIALIZED (
    SELECT pg_advisory_xact_lock(4724891851170)
),
request AS MATERIALIZED (
    SELECT request.requested_generation, request.published_generation,
           request.analytics_generation, request.capacity_attested_at, request.requested_at
    FROM partnerships.joint_bidders_recalculation_request request
    CROSS JOIN lock_acquired
    WHERE request.singleton
    FOR UPDATE OF request
),
active_run AS MATERIALIZED (
    SELECT r.id, r.through_year, r.through_month, true AS should_run, false AS analytics_pending
    FROM partnerships.joint_bidders_recalculation_runs r
    CROSS JOIN lock_acquired
    WHERE r.status = 'building'
    ORDER BY r.id LIMIT 1
    FOR UPDATE OF r
),
inserted_run AS (
    INSERT INTO partnerships.joint_bidders_recalculation_runs (
        generation, target_threshold, through_year, through_month
    )
    SELECT request.requested_generation,
           sqlc.arg('target_threshold')::numeric,
           sqlc.arg('through_year')::integer
               - CASE WHEN EXTRACT(MONTH FROM CURRENT_DATE)::integer = 1 THEN 1 ELSE 0 END,
           CASE WHEN EXTRACT(MONTH FROM CURRENT_DATE)::integer = 1 THEN 12
                ELSE EXTRACT(MONTH FROM CURRENT_DATE)::integer - 1 END
    FROM request
    WHERE request.requested_generation > request.published_generation
      AND request.capacity_attested_at >= request.requested_at
      AND NOT EXISTS (SELECT 1 FROM active_run)
    ON CONFLICT (generation) DO NOTHING
    RETURNING id, through_year, through_month, true AS should_run, false AS analytics_pending
)
SELECT id, through_year, through_month, should_run, analytics_pending FROM active_run
UNION ALL
SELECT id, through_year, through_month, should_run, analytics_pending FROM inserted_run
UNION ALL
SELECT 0::bigint, sqlc.arg('through_year')::integer,
       CASE WHEN EXTRACT(MONTH FROM CURRENT_DATE)::integer = 1 THEN 12
            ELSE EXTRACT(MONTH FROM CURRENT_DATE)::integer - 1 END,
       false,
       request.published_generation > request.analytics_generation
FROM request
WHERE NOT EXISTS (SELECT 1 FROM active_run) AND NOT EXISTS (SELECT 1 FROM inserted_run)
LIMIT 1;

-- name: ProcessJointBiddersCollusion :one
WITH run_input AS MATERIALIZED (
    SELECT r.id,
           r.through_year,
           NULLIF(r.through_month, 0) AS through_month
    FROM partnerships.joint_bidders_recalculation_runs r
    WHERE r.id = sqlc.arg('run_id')::bigint
      AND r.status = 'building'
    FOR UPDATE
), period AS MATERIALIZED (
    SELECT run_input.id AS run_id,
           (make_date(run_input.through_year, COALESCE(run_input.through_month, 12), 1)
               + INTERVAL '1 month' - INTERVAL '1 day')::date AS period_end,
           (make_date(run_input.through_year, COALESCE(run_input.through_month, 12), 1)
               - INTERVAL '11 months')::date AS period_start
    FROM run_input
), eligible_tenders AS MATERIALIZED (
    SELECT contract.trd_buy_id,
           MAX(contract.region_id)::integer AS tender_region_id,
           MIN(contract.crdate) AS tender_date
    FROM contracts contract
    CROSS JOIN period
    WHERE contract.id = contract.root_id
      AND contract.parent_id = 0
      AND contract.crdate >= period.period_start
      AND contract.crdate < period.period_end + 1
    GROUP BY contract.trd_buy_id
), memberships AS MATERIALIZED (
    SELECT DISTINCT snapshot.trd_buy_id, snapshot.supplier_bin
    FROM partnerships.joint_bidders_tender_membership_snapshot snapshot
    CROSS JOIN period
    JOIN eligible_tenders ON eligible_tenders.trd_buy_id = snapshot.trd_buy_id
    WHERE snapshot.run_id = period.run_id
), supplier_totals AS MATERIALIZED (
    SELECT supplier_bin, COUNT(*)::integer AS total_tenders
    FROM memberships
    GROUP BY supplier_bin
), pair_counts AS MATERIALIZED (
    SELECT first_member.supplier_bin AS bin_1,
           second_member.supplier_bin AS bin_2,
           COUNT(*)::integer AS joint_tender_count
    FROM memberships first_member
    JOIN memberships second_member
      ON second_member.trd_buy_id = first_member.trd_buy_id
     AND second_member.supplier_bin > first_member.supplier_bin
    GROUP BY first_member.supplier_bin, second_member.supplier_bin
), qualified_pairs AS MATERIALIZED (
    SELECT pair_counts.*, first_total.total_tenders AS total_1, second_total.total_tenders AS total_2
    FROM pair_counts
    JOIN supplier_totals first_total ON first_total.supplier_bin = pair_counts.bin_1
    JOIN supplier_totals second_total ON second_total.supplier_bin = pair_counts.bin_2
    WHERE pair_counts.joint_tender_count >= 5
      AND pair_counts.joint_tender_count::numeric / first_total.total_tenders >= 0.70
      AND pair_counts.joint_tender_count::numeric / second_total.total_tenders >= 0.70
), triple_keys AS MATERIALIZED (
    SELECT first_pair.bin_1,
           first_pair.bin_2,
           second_pair.bin_2 AS bin_3
    FROM qualified_pairs first_pair
    JOIN qualified_pairs second_pair
      ON second_pair.bin_1 = first_pair.bin_1
     AND second_pair.bin_2 > first_pair.bin_2
    JOIN qualified_pairs third_pair
      ON third_pair.bin_1 = first_pair.bin_2
     AND third_pair.bin_2 = second_pair.bin_2
), groups AS MATERIALIZED (
    SELECT 2::smallint AS participant_count, pair.bin_1, pair.bin_2, ''::text AS bin_3,
           pair.joint_tender_count, pair.total_1, pair.total_2, NULL::integer AS total_3
    FROM qualified_pairs pair
    WHERE sqlc.arg('participant_count')::smallint = 2
    UNION ALL
    SELECT 3::smallint, triple.bin_1, triple.bin_2, triple.bin_3,
           COUNT(*)::integer,
           first_total.total_tenders, second_total.total_tenders, third_total.total_tenders
    FROM triple_keys triple
    JOIN memberships first_member ON first_member.supplier_bin = triple.bin_1
    JOIN memberships second_member
      ON second_member.trd_buy_id = first_member.trd_buy_id
     AND second_member.supplier_bin = triple.bin_2
    JOIN memberships third_member
      ON third_member.trd_buy_id = first_member.trd_buy_id
     AND third_member.supplier_bin = triple.bin_3
    JOIN supplier_totals first_total ON first_total.supplier_bin = triple.bin_1
    JOIN supplier_totals second_total ON second_total.supplier_bin = triple.bin_2
    JOIN supplier_totals third_total ON third_total.supplier_bin = triple.bin_3
    WHERE sqlc.arg('participant_count')::smallint = 3
    GROUP BY triple.bin_1, triple.bin_2, triple.bin_3,
             first_total.total_tenders, second_total.total_tenders, third_total.total_tenders
    HAVING COUNT(*) >= 5
       AND COUNT(*)::numeric / first_total.total_tenders >= 0.70
       AND COUNT(*)::numeric / second_total.total_tenders >= 0.70
       AND COUNT(*)::numeric / third_total.total_tenders >= 0.70
), period_tenders AS MATERIALIZED (
    SELECT eligible_tenders.*
    FROM eligible_tenders
), group_tenders AS MATERIALIZED (
    SELECT groups.*, first_member.trd_buy_id, period_tenders.tender_date
    FROM groups
    JOIN memberships first_member ON first_member.supplier_bin = groups.bin_1
    JOIN memberships second_member
      ON second_member.trd_buy_id = first_member.trd_buy_id
     AND second_member.supplier_bin = groups.bin_2
    LEFT JOIN memberships third_member
      ON third_member.trd_buy_id = first_member.trd_buy_id
     AND third_member.supplier_bin = groups.bin_3
    JOIN period_tenders ON period_tenders.trd_buy_id = first_member.trd_buy_id
    WHERE groups.participant_count = 2 OR third_member.supplier_bin IS NOT NULL
), root_winners AS MATERIALIZED (
    SELECT DISTINCT contract.trd_buy_id, contract.supplier_bin, contract.customer_bin
    FROM contracts contract
    JOIN period_tenders tender ON tender.trd_buy_id = contract.trd_buy_id
    WHERE contract.id = contract.root_id
      AND contract.parent_id = 0
), tender_families AS MATERIALIZED (
    SELECT DISTINCT contract.trd_buy_id, LEFT(plan.ref_enstru_code, 4) AS enstru_family
    FROM contracts contract
    JOIN contract_plans plan ON plan.contract_id = contract.id
    JOIN period_tenders tender ON tender.trd_buy_id = contract.trd_buy_id
    WHERE contract.id = contract.root_id
      AND contract.parent_id = 0
      AND plan.ref_enstru_code IS NOT NULL
      AND LEFT(plan.ref_enstru_code, 4) <> ''
), winner_rows AS MATERIALIZED (
    SELECT group_tenders.participant_count, group_tenders.bin_1, group_tenders.bin_2, group_tenders.bin_3,
           group_tenders.trd_buy_id, winner.supplier_bin, winner.customer_bin,
           CASE winner.supplier_bin
               WHEN group_tenders.bin_1 THEN 1
               WHEN group_tenders.bin_2 THEN 2
               WHEN group_tenders.bin_3 THEN 4
           END::integer AS winner_mask
    FROM group_tenders
    JOIN root_winners winner ON winner.trd_buy_id = group_tenders.trd_buy_id
    WHERE winner.supplier_bin IN (group_tenders.bin_1, group_tenders.bin_2, group_tenders.bin_3)
), tender_winner_masks AS MATERIALIZED (
    SELECT group_tenders.participant_count, group_tenders.bin_1, group_tenders.bin_2, group_tenders.bin_3,
           group_tenders.trd_buy_id, MAX(group_tenders.tender_date) AS tender_date,
           COALESCE(SUM(DISTINCT winner_rows.winner_mask), 0)::integer AS winner_mask
    FROM group_tenders
    LEFT JOIN winner_rows USING (participant_count, bin_1, bin_2, bin_3, trd_buy_id)
    GROUP BY group_tenders.participant_count, group_tenders.bin_1, group_tenders.bin_2,
             group_tenders.bin_3, group_tenders.trd_buy_id
), winner_sequence AS MATERIALIZED (
    SELECT masks.*,
           LAG(masks.winner_mask) OVER (
               PARTITION BY masks.participant_count, masks.bin_1, masks.bin_2, masks.bin_3
               ORDER BY masks.tender_date NULLS LAST, masks.trd_buy_id
           ) AS previous_winner_mask
    FROM tender_winner_masks masks
), evidence AS MATERIALIZED (
    SELECT groups.participant_count, groups.bin_1, groups.bin_2, groups.bin_3,
           winner_counts.distinct_winner_count, switches.winner_switch_count,
           winner_counts.distinct_customer_count, winner_counts.single_customer,
           tenders.joint_tender_ids
    FROM groups
    JOIN (
        SELECT participant_count, bin_1, bin_2, bin_3,
               COUNT(DISTINCT supplier_bin)::integer AS distinct_winner_count,
               COUNT(DISTINCT customer_bin)::integer AS distinct_customer_count,
               COUNT(DISTINCT customer_bin) = 1 AS single_customer
        FROM winner_rows
        GROUP BY participant_count, bin_1, bin_2, bin_3
    ) winner_counts USING (participant_count, bin_1, bin_2, bin_3)
    JOIN (
        SELECT participant_count, bin_1, bin_2, bin_3,
               COUNT(*) FILTER (
                   WHERE previous_winner_mask > 0
                     AND winner_mask > 0
                     AND previous_winner_mask <> winner_mask
               )::integer AS winner_switch_count
        FROM winner_sequence
        GROUP BY participant_count, bin_1, bin_2, bin_3
    ) switches USING (participant_count, bin_1, bin_2, bin_3)
    JOIN (
        SELECT participant_count, bin_1, bin_2, bin_3,
               ARRAY_AGG(DISTINCT trd_buy_id ORDER BY trd_buy_id) AS joint_tender_ids
        FROM group_tenders
        GROUP BY participant_count, bin_1, bin_2, bin_3
    ) tenders USING (participant_count, bin_1, bin_2, bin_3)
), market_counts AS MATERIALIZED (
    SELECT group_tenders.participant_count, group_tenders.bin_1, group_tenders.bin_2, group_tenders.bin_3,
           period_tenders.tender_region_id, families.enstru_family,
           COUNT(DISTINCT group_tenders.trd_buy_id)::integer AS joint_family_tenders
    FROM group_tenders
    JOIN period_tenders ON period_tenders.trd_buy_id = group_tenders.trd_buy_id
    JOIN tender_families families ON families.trd_buy_id = group_tenders.trd_buy_id
    GROUP BY group_tenders.participant_count, group_tenders.bin_1, group_tenders.bin_2,
             group_tenders.bin_3, period_tenders.tender_region_id, families.enstru_family
), dominant_market AS MATERIALIZED (
    SELECT ranked.*
    FROM (
        SELECT market_counts.*,
               ROW_NUMBER() OVER (
                   PARTITION BY participant_count, bin_1, bin_2, bin_3
                   ORDER BY joint_family_tenders DESC, tender_region_id, enstru_family
               ) AS rank
        FROM market_counts
    ) ranked
    WHERE ranked.rank = 1
), market_evidence AS MATERIALIZED (
    SELECT dominant_market.participant_count, dominant_market.bin_1, dominant_market.bin_2, dominant_market.bin_3,
           dominant_market.enstru_family,
           COUNT(DISTINCT market_tender.trd_buy_id)::integer AS market_tender_count,
           COUNT(DISTINCT market_membership.supplier_bin)::integer AS market_supplier_count
    FROM dominant_market
    JOIN period_tenders market_tender ON market_tender.tender_region_id = dominant_market.tender_region_id
    JOIN tender_families market_family
      ON market_family.trd_buy_id = market_tender.trd_buy_id
     AND market_family.enstru_family = dominant_market.enstru_family
    JOIN memberships market_membership ON market_membership.trd_buy_id = market_tender.trd_buy_id
    GROUP BY dominant_market.participant_count, dominant_market.bin_1, dominant_market.bin_2,
             dominant_market.bin_3, dominant_market.enstru_family
), inserted AS (
    INSERT INTO partnerships.joint_bidders_collusion_shadow (
        run_id, participant_count, participant_bin_1, participant_bin_2, participant_bin_3,
        period_start, period_end, joint_tender_count,
        participant_1_total, participant_2_total, participant_3_total,
        participant_1_percentage, participant_2_percentage, participant_3_percentage,
        distinct_winner_count, winner_switch_count, distinct_customer_count, single_customer,
        joint_tender_ids,
        market_enstru_family, market_tender_count, market_supplier_count
    )
    SELECT period.run_id, groups.participant_count, groups.bin_1, groups.bin_2, groups.bin_3,
           period.period_start, period.period_end, groups.joint_tender_count,
           groups.total_1, groups.total_2, groups.total_3,
           groups.joint_tender_count::numeric / groups.total_1,
           groups.joint_tender_count::numeric / groups.total_2,
           CASE WHEN groups.total_3 IS NULL THEN NULL ELSE groups.joint_tender_count::numeric / groups.total_3 END,
           evidence.distinct_winner_count, evidence.winner_switch_count,
           evidence.distinct_customer_count, evidence.single_customer,
           evidence.joint_tender_ids,
           market_evidence.enstru_family, market_evidence.market_tender_count, market_evidence.market_supplier_count
    FROM groups
    CROSS JOIN period
    JOIN evidence USING (participant_count, bin_1, bin_2, bin_3)
    LEFT JOIN market_evidence USING (participant_count, bin_1, bin_2, bin_3)
    WHERE evidence.distinct_winner_count >= 2
    ON CONFLICT (run_id, participant_count, participant_bin_1, participant_bin_2, participant_bin_3)
    DO UPDATE SET period_start = EXCLUDED.period_start, period_end = EXCLUDED.period_end,
        joint_tender_count = EXCLUDED.joint_tender_count,
        participant_1_total = EXCLUDED.participant_1_total, participant_2_total = EXCLUDED.participant_2_total,
        participant_3_total = EXCLUDED.participant_3_total,
        participant_1_percentage = EXCLUDED.participant_1_percentage, participant_2_percentage = EXCLUDED.participant_2_percentage,
        participant_3_percentage = EXCLUDED.participant_3_percentage,
        distinct_winner_count = EXCLUDED.distinct_winner_count, winner_switch_count = EXCLUDED.winner_switch_count,
        distinct_customer_count = EXCLUDED.distinct_customer_count, single_customer = EXCLUDED.single_customer,
        joint_tender_ids = EXCLUDED.joint_tender_ids,
        market_enstru_family = EXCLUDED.market_enstru_family, market_tender_count = EXCLUDED.market_tender_count,
        market_supplier_count = EXCLUDED.market_supplier_count
    RETURNING 1
)
SELECT COUNT(*)::integer AS processed_candidates, true AS completed FROM inserted;

-- name: PublishJointBiddersCollusion :one
WITH run AS MATERIALIZED (
    SELECT id, generation
    FROM partnerships.joint_bidders_recalculation_runs
    WHERE id = sqlc.arg('run_id')::bigint AND status = 'building'
    FOR UPDATE
), inserted AS (
    INSERT INTO partnerships.joint_bidders_collusion_years (
        generation, participant_count, participant_bin_1, participant_bin_2, participant_bin_3,
        period_start, period_end, joint_tender_count, participant_1_total, participant_2_total,
        participant_3_total, participant_1_percentage, participant_2_percentage, participant_3_percentage,
        distinct_winner_count, winner_switch_count, distinct_customer_count, single_customer,
        joint_tender_ids,
        market_enstru_family, market_tender_count, market_supplier_count
    )
    SELECT run.generation, shadow.participant_count, shadow.participant_bin_1, shadow.participant_bin_2,
           shadow.participant_bin_3, shadow.period_start, shadow.period_end, shadow.joint_tender_count,
           shadow.participant_1_total, shadow.participant_2_total, shadow.participant_3_total,
           shadow.participant_1_percentage, shadow.participant_2_percentage, shadow.participant_3_percentage,
           shadow.distinct_winner_count, shadow.winner_switch_count, shadow.distinct_customer_count,
           shadow.single_customer, shadow.joint_tender_ids, shadow.market_enstru_family,
           shadow.market_tender_count, shadow.market_supplier_count
    FROM run JOIN partnerships.joint_bidders_collusion_shadow shadow ON shadow.run_id = run.id
    ON CONFLICT (generation, participant_count, participant_bin_1, participant_bin_2, participant_bin_3)
    DO UPDATE SET period_start = EXCLUDED.period_start, period_end = EXCLUDED.period_end,
        joint_tender_count = EXCLUDED.joint_tender_count, participant_1_total = EXCLUDED.participant_1_total,
        participant_2_total = EXCLUDED.participant_2_total, participant_3_total = EXCLUDED.participant_3_total,
        participant_1_percentage = EXCLUDED.participant_1_percentage, participant_2_percentage = EXCLUDED.participant_2_percentage,
        participant_3_percentage = EXCLUDED.participant_3_percentage, distinct_winner_count = EXCLUDED.distinct_winner_count,
        winner_switch_count = EXCLUDED.winner_switch_count, distinct_customer_count = EXCLUDED.distinct_customer_count,
        single_customer = EXCLUDED.single_customer, joint_tender_ids = EXCLUDED.joint_tender_ids,
        market_enstru_family = EXCLUDED.market_enstru_family,
        market_tender_count = EXCLUDED.market_tender_count, market_supplier_count = EXCLUDED.market_supplier_count
    RETURNING 1
)
SELECT COUNT(*)::integer AS published_count FROM inserted;

-- name: PrepareJointBiddersMembershipSnapshot :one
WITH lock_acquired AS MATERIALIZED (SELECT pg_advisory_xact_lock(4724891851170)),
run_input AS MATERIALIZED (
 SELECT r.id,r.through_year FROM partnerships.joint_bidders_recalculation_runs r CROSS JOIN lock_acquired
 WHERE r.id=sqlc.arg('run_id')::bigint AND r.status='building' FOR UPDATE OF r
), next_batch AS MATERIALIZED (
 SELECT y::integer AS year,m::integer AS month FROM run_input
 CROSS JOIN generate_series(2016,run_input.through_year)y CROSS JOIN generate_series(0,12)m
 WHERE NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_snapshot_batches b WHERE b.run_id=run_input.id AND b.year=y AND b.month=m)
 ORDER BY y,m LIMIT 1
), cursor AS MATERIALIZED (
 SELECT COALESCE(MAX(last_tender_id),'-9223372036854775808'::bigint) last_tender_id,
        COALESCE(MAX(packet_number),0)::bigint packet_number
 FROM partnerships.joint_bidders_snapshot_packets packet,next_batch,run_input
 WHERE packet.run_id=run_input.id AND packet.year=next_batch.year AND packet.month=next_batch.month
), candidate_tenders AS MATERIALIZED (
 SELECT c.trd_buy_id,MODE() WITHIN GROUP(ORDER BY c.region_id)::integer tender_region_id
 FROM contracts c,next_batch,cursor
 WHERE c.fin_year=next_batch.year AND COALESCE(EXTRACT(MONTH FROM c.crdate)::integer,0)=next_batch.month
   AND c.trd_buy_id>cursor.last_tender_id
 GROUP BY c.trd_buy_id ORDER BY c.trd_buy_id LIMIT 500
), candidate_rows AS MATERIALIZED (
 SELECT DISTINCT tender.trd_buy_id,participant.supplier_bin,contract.region_id,tender.tender_region_id
 FROM candidate_tenders tender JOIN contracts contract ON contract.trd_buy_id=tender.trd_buy_id
   AND contract.fin_year=(SELECT year FROM next_batch)
   AND COALESCE(EXTRACT(MONTH FROM contract.crdate)::integer,0)=(SELECT month FROM next_batch)
 JOIN tender_participants participant ON participant.trd_buy_id=tender.trd_buy_id
), tender_sizes AS MATERIALIZED (
 SELECT tender.trd_buy_id,COUNT(row.trd_buy_id)::bigint row_count,
        SUM(COUNT(row.trd_buy_id)) OVER(ORDER BY tender.trd_buy_id)::bigint cumulative_rows
 FROM candidate_tenders tender LEFT JOIN candidate_rows row USING(trd_buy_id) GROUP BY tender.trd_buy_id
), accepted_tenders AS MATERIALIZED (
 SELECT trd_buy_id FROM tender_sizes WHERE cumulative_rows<=20000
), oversize_guard AS MATERIALIZED (
 SELECT 1/CASE WHEN EXISTS(SELECT 1 FROM tender_sizes WHERE cumulative_rows=row_count AND row_count>20000) THEN 0 ELSE 1 END AS allowed
), packet_rows AS MATERIALIZED (
 SELECT row.* FROM candidate_rows row JOIN accepted_tenders USING(trd_buy_id)
), packet_value AS MATERIALIZED (
 SELECT (COUNT(row.trd_buy_id)+MAX(oversize_guard.allowed)*0)::bigint row_count,COUNT(DISTINCT tender.trd_buy_id)::integer tender_count,
        MIN(tender.trd_buy_id)::bigint first_tender_id,MAX(tender.trd_buy_id)::bigint last_tender_id,
        COALESCE(SUM(pg_column_size(row)),0)::bigint byte_count,
        COALESCE(bit_xor(hashtextextended(concat_ws('|',row.trd_buy_id,row.supplier_bin,row.region_id,row.tender_region_id),0)),0)::bigint checksum
 FROM accepted_tenders tender LEFT JOIN packet_rows row USING(trd_buy_id) CROSS JOIN oversize_guard
), inserted AS (
 INSERT INTO partnerships.joint_bidders_tender_membership_snapshot(run_id,year,month,trd_buy_id,supplier_bin,region_id,tender_region_id)
 SELECT run_input.id,next_batch.year,next_batch.month,row.* FROM run_input,next_batch,packet_rows row
 RETURNING *
), packet_inserted AS (
 INSERT INTO partnerships.joint_bidders_snapshot_packets(run_id,year,month,packet_number,first_tender_id,last_tender_id,
   tender_count,input_row_count,row_count,byte_count,checksum)
 SELECT run_input.id,next_batch.year,next_batch.month,cursor.packet_number+1,value.first_tender_id,value.last_tender_id,
   value.tender_count,value.row_count,value.row_count,value.byte_count,value.checksum
 FROM run_input,next_batch,cursor,packet_value value WHERE value.row_count BETWEEN 0 AND 20000
   AND value.tender_count BETWEEN 1 AND 500 AND (SELECT COUNT(*) FROM inserted)=value.row_count
 RETURNING run_id
), batch_value AS MATERIALIZED (
 SELECT COALESCE(SUM(packet.row_count),0)::bigint membership_count,
        COALESCE(SUM(packet.byte_count),0)::bigint byte_count,
        COALESCE(bit_xor(packet.checksum),0)::bigint checksum
 FROM partnerships.joint_bidders_snapshot_packets packet,run_input,next_batch
 WHERE packet.run_id=run_input.id AND packet.year=next_batch.year AND packet.month=next_batch.month
   AND (SELECT COUNT(*) FROM packet_inserted)>=0
), batch_completed AS (
 INSERT INTO partnerships.joint_bidders_snapshot_batches(run_id,year,month,membership_count,byte_count,checksum)
 SELECT run_input.id,next_batch.year,next_batch.month,value.membership_count,value.byte_count,value.checksum
 FROM run_input,next_batch,batch_value value
 WHERE NOT EXISTS(SELECT 1 FROM candidate_tenders) ON CONFLICT DO NOTHING RETURNING run_id
), progress AS MATERIALIZED (
 SELECT run_input.id,COUNT(batch.*)::integer completed_batches,COALESCE(SUM(batch.membership_count),0)::bigint membership_count,
        COALESCE(bit_xor(batch.checksum),0)::bigint checksum,((run_input.through_year-2016+1)*13)::integer expected_batches
 FROM run_input LEFT JOIN partnerships.joint_bidders_snapshot_batches batch ON batch.run_id=run_input.id
 WHERE (SELECT COUNT(*) FROM batch_completed)>=0 GROUP BY run_input.id,run_input.through_year
), marked AS (
 UPDATE partnerships.joint_bidders_recalculation_runs run SET
 snapshot_completed_at=CASE WHEN progress.completed_batches=progress.expected_batches THEN COALESCE(run.snapshot_completed_at,NOW()) ELSE NULL END,
 snapshot_membership_count=progress.membership_count,snapshot_checksum=CASE WHEN progress.completed_batches=progress.expected_batches THEN progress.checksum ELSE NULL END,
 updated_at=NOW() FROM progress WHERE run.id=progress.id
 RETURNING (run.snapshot_completed_at IS NOT NULL)::boolean ready,run.snapshot_membership_count membership_count
)
SELECT ready,membership_count FROM marked;

-- name: PreflightJointBiddersRecalculation :one
WITH run AS MATERIALIZED (
    SELECT id, target_threshold
    FROM partnerships.joint_bidders_recalculation_runs
    WHERE id = sqlc.arg('run_id')::bigint AND status = 'building'
      AND snapshot_completed_at IS NOT NULL
),
anchor_counts AS MATERIALIZED (
    SELECT edge.year,edge.month,edge.anchor_bin,COUNT(*)::numeric edge_count
    FROM partnerships.joint_bidders_triple_anchor_edges edge JOIN run ON run.id=edge.run_id
    GROUP BY edge.year,edge.month,edge.anchor_bin HAVING COUNT(*)>=2
),
estimate AS MATERIALIZED (
    SELECT
      COALESCE((SELECT SUM(packet.candidate_count) FROM partnerships.joint_bidders_pair_packets_20260723010000 packet JOIN run ON run.id=packet.run_id),0)::numeric AS pair_candidates,
      COALESCE((SELECT SUM(edge_count * (edge_count - 1) / 2) FROM anchor_counts), 0)::numeric AS triple_candidates,
      COALESCE((SELECT snapshot_membership_count FROM partnerships.joint_bidders_recalculation_runs current_run JOIN run ON run.id=current_run.id),0)::numeric AS membership_rows,
      (COALESCE((SELECT COUNT(*) FROM partnerships.joint_bidders_pair_aggregates aggregate JOIN run ON run.id=aggregate.run_id),0)+
       COALESCE((SELECT COUNT(*) FROM partnerships.joint_bidders_supplier_totals total JOIN run ON run.id=total.run_id),0)+
       COALESCE((SELECT COUNT(*) FROM partnerships.joint_bidders_triple_anchor_edges edge JOIN run ON run.id=edge.run_id),0))::numeric AS pair_group_rows,
      COALESCE((SELECT COUNT(*) FROM partnerships.joint_bidders_3_shadow shadow JOIN run ON run.id=shadow.run_id),0)::numeric AS triple_group_rows,
      COALESCE((SELECT COUNT(*) FROM partnerships.joint_bidders_triple_packets_20260723010000 packet JOIN run ON run.id=packet.run_id),0)::numeric AS packet_rows
),
limits AS MATERIALIZED (
    SELECT request.staging_capacity_bytes::numeric AS capacity_bytes,
           request.min_free_space_bytes::numeric AS reserve_bytes,
           (LEAST(request.packet_input_row_limit,50000)*2)::numeric AS packet_input_rows,
           100000::numeric AS packet_output_rows,
           request.packet_temp_bytes_per_input_row::numeric AS temp_bytes_per_input_row,
           request.packet_wal_bytes_per_output_row::numeric AS wal_bytes_per_output_row,
           request.packet_fixed_overhead_bytes::numeric AS fixed_overhead_bytes,
           pg_database_size(current_database())::numeric AS database_bytes,
           LEAST(
             CASE WHEN current_setting('temp_file_limit') = '-1' THEN 1073741824::numeric
                  ELSE pg_size_bytes(current_setting('temp_file_limit'))::numeric END,
             COALESCE(request.packet_temp_capacity_bytes, 9223372036854775807)::numeric
           ) AS temp_limit_bytes,
           LEAST(
             pg_size_bytes(current_setting('max_wal_size'))::numeric,
             COALESCE(request.packet_wal_capacity_bytes, 9223372036854775807)::numeric
           ) AS wal_limit_bytes
    FROM partnerships.joint_bidders_recalculation_request request
    WHERE request.singleton
),
assessment AS MATERIALIZED (
    SELECT estimate.*,
           (estimate.membership_rows*192 + estimate.pair_group_rows*320 +
            estimate.triple_group_rows*448 + estimate.packet_rows*192 + 67108864)::numeric AS staging_bytes,
           (limits.packet_output_rows*limits.wal_bytes_per_output_row+limits.fixed_overhead_bytes)::numeric AS next_packet_bytes,
           limits.*
    FROM estimate, limits
),
updated AS (
    UPDATE partnerships.joint_bidders_recalculation_runs run
    SET expected_pair_candidates = assessment.pair_candidates,
        expected_triple_candidates = assessment.triple_candidates,
        estimated_staging_bytes = assessment.staging_bytes,
        updated_at = NOW()
    FROM assessment
    WHERE run.id = sqlc.arg('run_id')::bigint
    RETURNING run.id
)
SELECT
    (assessment.database_bytes + assessment.next_packet_bytes + assessment.reserve_bytes <= assessment.capacity_bytes
      AND assessment.packet_input_rows*assessment.temp_bytes_per_input_row+assessment.fixed_overhead_bytes<=assessment.temp_limit_bytes
      AND assessment.fixed_overhead_bytes+assessment.packet_output_rows*assessment.wal_bytes_per_output_row<=assessment.wal_limit_bytes)::boolean AS allowed,
    CASE
      WHEN assessment.database_bytes + assessment.next_packet_bytes + assessment.reserve_bytes > assessment.capacity_bytes
        THEN 'compact grouped staging plus reserve exceeds measured database capacity gate'
      WHEN assessment.packet_input_rows*assessment.temp_bytes_per_input_row+assessment.fixed_overhead_bytes>assessment.temp_limit_bytes
        THEN 'measured conservative input fanout exceeds PostgreSQL temp_file_limit gate'
      WHEN assessment.fixed_overhead_bytes+assessment.packet_output_rows*assessment.wal_bytes_per_output_row>assessment.wal_limit_bytes
        THEN 'measured conservative output WAL exceeds PostgreSQL max_wal_size gate'
      ELSE ''
    END AS reason,
    assessment.pair_candidates, assessment.triple_candidates,
    assessment.staging_bytes::bigint AS estimated_staging_bytes
FROM assessment
WHERE EXISTS (SELECT 1 FROM updated);

-- name: CheckJointBiddersPacketCapacity :one
WITH limits AS MATERIALIZED (
 SELECT request.staging_capacity_bytes::numeric AS capacity_bytes,
        request.min_free_space_bytes::numeric AS reserve_bytes,
        (LEAST(request.packet_input_row_limit,50000)*2)::numeric AS input_rows,
        request.packet_temp_bytes_per_input_row::numeric AS temp_coefficient,
        request.packet_wal_bytes_per_output_row::numeric AS wal_coefficient,
        request.packet_fixed_overhead_bytes::numeric AS fixed_overhead,
        pg_database_size(current_database())::numeric AS database_bytes,
        LEAST(CASE WHEN current_setting('temp_file_limit')='-1' THEN 1073741824::numeric
                   ELSE pg_size_bytes(current_setting('temp_file_limit'))::numeric END,
              COALESCE(request.packet_temp_capacity_bytes,9223372036854775807)::numeric) AS temp_limit_bytes,
        LEAST(pg_size_bytes(current_setting('max_wal_size'))::numeric,
              COALESCE(request.packet_wal_capacity_bytes,9223372036854775807)::numeric) AS wal_limit_bytes
 FROM partnerships.joint_bidders_recalculation_request request
 JOIN partnerships.joint_bidders_recalculation_runs run
   ON run.id=sqlc.arg('run_id')::bigint AND run.status='building'
 WHERE request.singleton
)
SELECT (database_bytes+fixed_overhead+100000*wal_coefficient+reserve_bytes<=capacity_bytes
        AND input_rows*temp_coefficient+fixed_overhead<=temp_limit_bytes
        AND fixed_overhead+100000*wal_coefficient<=wal_limit_bytes)::boolean AS allowed,
 CASE
   WHEN database_bytes+fixed_overhead+100000*wal_coefficient+reserve_bytes>capacity_bytes THEN 'bounded next packet plus reserve exceeds measured database capacity gate'
   WHEN input_rows*temp_coefficient+fixed_overhead>temp_limit_bytes THEN 'measured conservative input fanout exceeds PostgreSQL temp_file_limit gate'
   WHEN fixed_overhead+100000*wal_coefficient>wal_limit_bytes THEN 'measured conservative output WAL exceeds PostgreSQL max_wal_size gate'
   ELSE ''
 END AS reason
FROM limits;

-- name: MarkJointBiddersRecalculationFailed :one
WITH lock_acquired AS MATERIALIZED (SELECT pg_advisory_xact_lock(4724891851170)),
failed AS (
    UPDATE partnerships.joint_bidders_recalculation_runs run
    SET status = 'failed', failure_reason = sqlc.arg('failure_reason')::text,
        retained_until = NOW() + INTERVAL '7 days', updated_at = NOW()
    FROM lock_acquired
    WHERE run.id = sqlc.arg('run_id')::bigint AND run.status = 'building'
    RETURNING run.id
)
SELECT EXISTS (SELECT 1 FROM failed) AS failed;

-- name: AbortJointBiddersRecalculation :one
SELECT partnerships.abort_joint_bidders_recalculation(
  sqlc.arg('run_id')::bigint,sqlc.arg('reason')::text
)::boolean AS aborted;

-- name: ListIncompleteJointBiddersBatches :many
WITH run AS (
    SELECT id, through_year FROM partnerships.joint_bidders_recalculation_runs
    WHERE id = sqlc.arg('run_id')::bigint AND status = 'building'
      AND snapshot_completed_at IS NOT NULL
), expected AS (
    SELECT year_value::integer AS year, month_value::integer AS month
    FROM run CROSS JOIN generate_series(2016, run.through_year) year_value
    CROSS JOIN generate_series(0, 12) month_value
)
SELECT expected.year, expected.month
FROM expected
LEFT JOIN partnerships.joint_bidders_recalculation_batches batch
  ON batch.run_id = sqlc.arg('run_id')::bigint
 AND batch.combination_size = sqlc.arg('combination_size')::smallint
 AND batch.year = expected.year AND batch.month = expected.month
WHERE batch.run_id IS NULL
ORDER BY expected.year, expected.month;

-- name: ProcessJointBiddersPairBatch :one
WITH lock_acquired AS MATERIALIZED (SELECT pg_advisory_xact_lock(4724891851170)),
input AS MATERIALIZED (
 SELECT run.id run_id,run.target_threshold threshold,sqlc.arg('year')::integer target_year,sqlc.arg('month')::integer target_month
 FROM partnerships.joint_bidders_recalculation_runs run CROSS JOIN lock_acquired
 WHERE run.id=sqlc.arg('run_id')::bigint AND run.status='building' AND run.snapshot_completed_at IS NOT NULL
   AND sqlc.arg('year')::integer BETWEEN 2016 AND run.through_year AND sqlc.arg('month')::integer BETWEEN 0 AND 12
   AND NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_batches batch WHERE batch.run_id=run.id AND batch.combination_size=2 AND batch.year=sqlc.arg('year')::integer AND batch.month=sqlc.arg('month')::integer)
 FOR UPDATE OF run
), cursor AS MATERIALIZED (
 SELECT COALESCE(MAX(packet.trd_buy_id),'-9223372036854775808'::bigint) last_tender_id,
  COALESCE(MAX(packet.packet_number),0)::bigint packet_number
 FROM input LEFT JOIN partnerships.joint_bidders_pair_packets_20260723010000 packet ON packet.run_id=input.run_id AND packet.year=input.target_year AND packet.month=input.target_month
), tender_window AS MATERIALIZED (
 SELECT DISTINCT snapshot.trd_buy_id FROM input JOIN cursor ON true
 JOIN partnerships.joint_bidders_tender_membership_snapshot snapshot ON snapshot.run_id=input.run_id
  AND snapshot.year=input.target_year AND snapshot.month=input.target_month AND snapshot.trd_buy_id>cursor.last_tender_id
 ORDER BY snapshot.trd_buy_id LIMIT 128
), window_tenders AS MATERIALIZED (
 SELECT selected.trd_buy_id,ARRAY_AGG(DISTINCT snapshot.supplier_bin ORDER BY snapshot.supplier_bin) members,
  COUNT(DISTINCT snapshot.supplier_bin)::integer member_count,MAX(snapshot.tender_region_id)::integer tender_region_id
 FROM tender_window selected JOIN input ON true JOIN partnerships.joint_bidders_tender_membership_snapshot snapshot
  ON snapshot.run_id=input.run_id AND snapshot.year=input.target_year AND snapshot.month=input.target_month AND snapshot.trd_buy_id=selected.trd_buy_id
 GROUP BY selected.trd_buy_id
), tender_sizes AS MATERIALIZED (
 SELECT tender.*,(member_count::bigint*(member_count-1)/2)::bigint candidate_count,
  SUM(member_count::bigint*(member_count-1)/2) OVER(ORDER BY trd_buy_id)::bigint cumulative_candidates
 FROM window_tenders tender
), accepted_tenders AS MATERIALIZED (
 SELECT *,(1/CASE WHEN member_count<=200 THEN 1 ELSE 0 END) bounded FROM tender_sizes
 WHERE cumulative_candidates<=50000 OR trd_buy_id=(SELECT MIN(trd_buy_id) FROM tender_sizes)
), pair_keys AS MATERIALIZED (
 SELECT tender.trd_buy_id,tender.members[first_position] bin1,tender.members[second_position] bin2
 FROM accepted_tenders tender CROSS JOIN LATERAL generate_series(1,tender.member_count-1) first_position
 CROSS JOIN LATERAL generate_series(first_position+1,tender.member_count) second_position WHERE tender.bounded=1
), contract_regions AS MATERIALIZED (
 SELECT tender.trd_buy_id,COALESCE(jsonb_object_agg(region_id::text,1),'{}'::jsonb) region_counts
 FROM accepted_tenders tender LEFT JOIN LATERAL(
  SELECT DISTINCT snapshot.region_id FROM input JOIN partnerships.joint_bidders_tender_membership_snapshot snapshot
   ON snapshot.run_id=input.run_id AND snapshot.year=input.target_year AND snapshot.month=input.target_month AND snapshot.trd_buy_id=tender.trd_buy_id
 ) regions ON true GROUP BY tender.trd_buy_id
), triple_members AS MATERIALIZED (
 SELECT tender.trd_buy_id,ARRAY_AGG(member ORDER BY member) members,COUNT(*)::integer member_count
 FROM accepted_tenders tender CROSS JOIN LATERAL unnest(tender.members) member
 WHERE tender.trd_buy_id>0 AND member<>'' GROUP BY tender.trd_buy_id
), triple_keys AS MATERIALIZED (
 SELECT tender.trd_buy_id,triple.members[first_position] bin1,triple.members[second_position] bin2
 FROM accepted_tenders tender JOIN triple_members triple USING(trd_buy_id)
 CROSS JOIN LATERAL generate_series(1,triple.member_count-1) first_position
 CROSS JOIN LATERAL generate_series(first_position+1,triple.member_count) second_position
), contributions AS MATERIALIZED (
 SELECT 2::smallint scope,pair.trd_buy_id,pair.bin1,pair.bin2,regions.region_counts FROM pair_keys pair JOIN contract_regions regions USING(trd_buy_id)
 UNION ALL SELECT 3::smallint,triple.trd_buy_id,triple.bin1,triple.bin2,jsonb_build_object(tender.tender_region_id::text,1)
 FROM triple_keys triple JOIN accepted_tenders tender USING(trd_buy_id)
), candidate_packet_values AS MATERIALIZED (
 SELECT key.trd_buy_id,COUNT(*)::bigint candidate_count,
  bit_xor(hashtextextended(concat_ws('|',key.trd_buy_id,key.bin1,key.bin2),0))::bigint candidate_checksum
 FROM pair_keys key GROUP BY key.trd_buy_id
), output_packet_values AS MATERIALIZED (
 SELECT value.trd_buy_id,COUNT(*)::bigint output_row_count,
  bit_xor(hashtextextended(concat_ws('|',value.scope,value.trd_buy_id,value.bin1,value.bin2,value.region_counts),0))::bigint output_checksum
 FROM contributions value GROUP BY value.trd_buy_id
), packet_values AS MATERIALIZED (
 SELECT tender.trd_buy_id,tender.member_count,tender.candidate_count,
  COALESCE(candidate.candidate_checksum,0)::bigint candidate_checksum,
  COALESCE(output.output_row_count,0)::bigint output_row_count,
  COALESCE(output.output_checksum,0)::bigint output_checksum
 FROM accepted_tenders tender
 LEFT JOIN candidate_packet_values candidate USING(trd_buy_id)
 LEFT JOIN output_packet_values output USING(trd_buy_id)
), packets_inserted AS (
 INSERT INTO partnerships.joint_bidders_pair_packets_20260723010000(run_id,year,month,packet_number,trd_buy_id,member_count,input_row_count,candidate_count,candidate_checksum,output_row_count,output_checksum)
 SELECT input.run_id,input.target_year,input.target_month,cursor.packet_number+1,value.trd_buy_id,value.member_count,value.member_count,value.candidate_count,value.candidate_checksum,value.output_row_count,value.output_checksum
 FROM input,cursor,packet_values value
 WHERE value.candidate_count<=19900 AND value.output_row_count<=value.candidate_count*2
   AND (SELECT COUNT(*) FROM contributions)<=100000
 ON CONFLICT DO NOTHING RETURNING trd_buy_id
), contribution_region_totals AS MATERIALIZED (
 SELECT value.scope,value.bin1,value.bin2,entry.region_key,SUM(entry.region_value::bigint) total
 FROM contributions value JOIN packets_inserted packet USING(trd_buy_id)
 CROSS JOIN LATERAL jsonb_each_text(value.region_counts) AS entry(region_key,region_value)
 GROUP BY value.scope,value.bin1,value.bin2,entry.region_key
), contribution_regions AS MATERIALIZED (
 SELECT value.scope,value.bin1,value.bin2,jsonb_object_agg(value.region_key,value.total) region_counts
 FROM contribution_region_totals value GROUP BY value.scope,value.bin1,value.bin2
), contribution_counts AS MATERIALIZED (
 SELECT value.scope,value.bin1,value.bin2,COUNT(*)::integer joint_tender_count,region.region_counts
 FROM contributions value JOIN packets_inserted packet USING(trd_buy_id)
 JOIN contribution_regions region USING(scope,bin1,bin2)
 GROUP BY value.scope,value.bin1,value.bin2,region.region_counts
), aggregates_upserted AS (
 INSERT INTO partnerships.joint_bidders_pair_aggregates(run_id,year,month,scope,participant_bin_1,participant_bin_2,joint_tender_count,region_counts)
 SELECT input.run_id,input.target_year,input.target_month,value.scope,value.bin1,value.bin2,value.joint_tender_count,value.region_counts FROM input,contribution_counts value
 ON CONFLICT(run_id,year,month,scope,participant_bin_1,participant_bin_2) DO UPDATE
 SET joint_tender_count=partnerships.joint_bidders_pair_aggregates.joint_tender_count+EXCLUDED.joint_tender_count,
  region_counts=partnerships.joint_bidders_merge_counts(partnerships.joint_bidders_pair_aggregates.region_counts,EXCLUDED.region_counts) RETURNING run_id
), supplier_contributions AS MATERIALIZED (
 SELECT 2::smallint scope,tender.trd_buy_id,member supplier_bin FROM accepted_tenders tender CROSS JOIN LATERAL unnest(tender.members) member
 UNION ALL SELECT 3::smallint,tender.trd_buy_id,member FROM accepted_tenders tender CROSS JOIN LATERAL unnest(tender.members) member WHERE tender.trd_buy_id>0 AND member<>''
), supplier_counts AS MATERIALIZED (
 SELECT value.scope,value.supplier_bin,COUNT(*)::integer total_tenders FROM supplier_contributions value JOIN packets_inserted packet USING(trd_buy_id) GROUP BY value.scope,value.supplier_bin
), totals_upserted AS (
 INSERT INTO partnerships.joint_bidders_supplier_totals(run_id,year,month,scope,supplier_bin,total_tenders)
 SELECT input.run_id,input.target_year,input.target_month,value.scope,value.supplier_bin,value.total_tenders FROM input,supplier_counts value
 ON CONFLICT(run_id,year,month,scope,supplier_bin) DO UPDATE SET total_tenders=partnerships.joint_bidders_supplier_totals.total_tenders+EXCLUDED.total_tenders RETURNING run_id
), all_tenders_done AS MATERIALIZED (
 SELECT input.* FROM input WHERE NOT EXISTS(SELECT 1 FROM tender_window)
), progress_seed AS (
 INSERT INTO partnerships.joint_bidders_pair_finalize_progress(run_id,year,month)
 SELECT run_id,target_year,target_month FROM all_tenders_done ON CONFLICT DO NOTHING RETURNING *
), progress AS MATERIALIZED (
 SELECT value.* FROM partnerships.joint_bidders_pair_finalize_progress value,all_tenders_done
 WHERE value.run_id=all_tenders_done.run_id AND value.year=all_tenders_done.target_year AND value.month=all_tenders_done.target_month
), finalize_source AS MATERIALIZED (
 SELECT aggregate.* FROM progress JOIN partnerships.joint_bidders_pair_aggregates aggregate
  ON aggregate.run_id=progress.run_id AND aggregate.year=progress.year AND aggregate.month=progress.month AND aggregate.scope=progress.scope
 WHERE progress.scope IN(2,3) AND (progress.last_bin_1 IS NULL OR (aggregate.participant_bin_1,aggregate.participant_bin_2)>(progress.last_bin_1,progress.last_bin_2))
 ORDER BY aggregate.participant_bin_1,aggregate.participant_bin_2
 LIMIT CASE WHEN (SELECT scope FROM progress)=2 THEN 25000 ELSE 16666 END
), pair_stats AS MATERIALIZED (
 SELECT aggregate.participant_bin_1 bin1,aggregate.participant_bin_2 bin2,aggregate.joint_tender_count,total1.total_tenders total1,total2.total_tenders total2,
  ROUND(aggregate.joint_tender_count::numeric/total1.total_tenders*100,1) pct1,ROUND(aggregate.joint_tender_count::numeric/total2.total_tenders*100,1) pct2,
  (SELECT key::integer FROM jsonb_each_text(aggregate.region_counts) ORDER BY value::bigint DESC,key::integer LIMIT 1) region_id
 FROM finalize_source aggregate JOIN progress ON progress.scope=2
 JOIN partnerships.joint_bidders_supplier_totals total1 ON total1.run_id=aggregate.run_id AND total1.year=aggregate.year AND total1.month=aggregate.month AND total1.scope=2 AND total1.supplier_bin=aggregate.participant_bin_1
 JOIN partnerships.joint_bidders_supplier_totals total2 ON total2.run_id=aggregate.run_id AND total2.year=aggregate.year AND total2.month=aggregate.month AND total2.scope=2 AND total2.supplier_bin=aggregate.participant_bin_2
 WHERE aggregate.joint_tender_count>=3 AND GREATEST(ROUND(aggregate.joint_tender_count::numeric/total1.total_tenders*100,1),ROUND(aggregate.joint_tender_count::numeric/total2.total_tenders*100,1))>=(SELECT threshold FROM all_tenders_done)
), anchor_stats AS MATERIALIZED (
 SELECT aggregate.participant_bin_1 bin1,aggregate.participant_bin_2 bin2,aggregate.joint_tender_count,total1.total_tenders total1,total2.total_tenders total2,
  ROUND(aggregate.joint_tender_count::numeric/total1.total_tenders*100,1) pct1,ROUND(aggregate.joint_tender_count::numeric/total2.total_tenders*100,1) pct2
 FROM finalize_source aggregate JOIN progress ON progress.scope=3
 JOIN partnerships.joint_bidders_supplier_totals total1 ON total1.run_id=aggregate.run_id AND total1.year=aggregate.year AND total1.month=aggregate.month AND total1.scope=3 AND total1.supplier_bin=aggregate.participant_bin_1
 JOIN partnerships.joint_bidders_supplier_totals total2 ON total2.run_id=aggregate.run_id AND total2.year=aggregate.year AND total2.month=aggregate.month AND total2.scope=3 AND total2.supplier_bin=aggregate.participant_bin_2
 WHERE aggregate.joint_tender_count>=3
), pair_inserted AS (
 INSERT INTO partnerships.joint_bidders_2_shadow(run_id,participant_bin_1,participant_bin_2,year,month,joint_tender_count,participant_1_total,participant_2_total,participant_1_percentage,participant_2_percentage,max_percentage,region_id)
 SELECT done.run_id,stats.bin1,stats.bin2,done.target_year,done.target_month,stats.joint_tender_count,stats.total1,stats.total2,stats.pct1,stats.pct2,GREATEST(stats.pct1,stats.pct2),stats.region_id
 FROM pair_stats stats CROSS JOIN all_tenders_done done ON CONFLICT DO NOTHING RETURNING *
), anchor_inserted AS (
 INSERT INTO partnerships.joint_bidders_triple_anchor_edges(run_id,year,month,anchor_bin,neighbor_bin,joint_tender_count,anchor_total,anchor_percentage)
 SELECT done.run_id,done.target_year,done.target_month,stats.bin1,stats.bin2,stats.joint_tender_count,stats.total1,stats.pct1 FROM anchor_stats stats CROSS JOIN all_tenders_done done WHERE stats.pct1>=done.threshold
 UNION ALL SELECT done.run_id,done.target_year,done.target_month,stats.bin2,stats.bin1,stats.joint_tender_count,stats.total2,stats.pct2 FROM anchor_stats stats CROSS JOIN all_tenders_done done WHERE stats.pct2>=done.threshold
 ON CONFLICT DO NOTHING RETURNING *
), finalize_value AS MATERIALIZED (
 SELECT COUNT(*)::bigint aggregate_count,(SELECT COUNT(*) FROM pair_inserted)::bigint pair_count,
  COALESCE((SELECT bit_xor(hashtextextended(concat_ws('|',participant_bin_1,participant_bin_2,year,month,joint_tender_count,participant_1_total,participant_2_total,participant_1_percentage,participant_2_percentage,max_percentage,region_id),0)) FROM pair_inserted),0)::bigint pair_checksum,
  (SELECT COUNT(*) FROM anchor_inserted)::bigint anchor_count,
  COALESCE((SELECT bit_xor(hashtextextended(concat_ws('|',anchor_bin,neighbor_bin,year,month,joint_tender_count,anchor_total,anchor_percentage),0)) FROM anchor_inserted),0)::bigint anchor_checksum,
  (ARRAY_AGG(participant_bin_1 ORDER BY participant_bin_1 DESC,participant_bin_2 DESC))[1] last_bin_1,
  (ARRAY_AGG(participant_bin_2 ORDER BY participant_bin_1 DESC,participant_bin_2 DESC))[1] last_bin_2 FROM finalize_source
), finalize_batch_inserted AS (
 INSERT INTO partnerships.joint_bidders_pair_finalize_batches(run_id,year,month,packet_number,scope,aggregate_key_count,output_key_count,pair_row_count,pair_checksum,anchor_row_count,anchor_checksum,last_bin_1,last_bin_2)
 SELECT progress.run_id,progress.year,progress.month,progress.packet_count+1,progress.scope,value.aggregate_count,value.pair_count+value.anchor_count,value.pair_count,value.pair_checksum,value.anchor_count,value.anchor_checksum,value.last_bin_1,value.last_bin_2
 FROM progress,finalize_value value WHERE value.aggregate_count>0 RETURNING run_id
), progress_advanced AS (
 UPDATE partnerships.joint_bidders_pair_finalize_progress target SET last_bin_1=value.last_bin_1,last_bin_2=value.last_bin_2,packet_count=target.packet_count+1,
  pair_row_count=target.pair_row_count+value.pair_count,pair_checksum=target.pair_checksum#value.pair_checksum,
  anchor_row_count=target.anchor_row_count+value.anchor_count,anchor_checksum=target.anchor_checksum#value.anchor_checksum,updated_at=NOW()
 FROM progress,finalize_value value,finalize_batch_inserted WHERE (target.run_id,target.year,target.month)=(progress.run_id,progress.year,progress.month) RETURNING target.*
), scope_advanced AS (
 UPDATE partnerships.joint_bidders_pair_finalize_progress target SET scope=target.scope+1,last_bin_1=NULL,last_bin_2=NULL,updated_at=NOW()
 FROM progress,finalize_value value WHERE (target.run_id,target.year,target.month)=(progress.run_id,progress.year,progress.month)
  AND progress.scope IN(2,3) AND value.aggregate_count=0 RETURNING target.*
), finalize_ready AS MATERIALIZED (
 SELECT * FROM progress WHERE scope=4 UNION ALL SELECT * FROM scope_advanced WHERE scope=4
), finalize_inserted AS (
 INSERT INTO partnerships.joint_bidders_pair_finalize(run_id,year,month,pair_row_count,pair_checksum,anchor_row_count,anchor_checksum,packet_candidate_count,packet_candidate_checksum,packet_output_row_count,packet_output_checksum)
 SELECT ready.run_id,ready.year,ready.month,ready.pair_row_count,ready.pair_checksum,ready.anchor_row_count,ready.anchor_checksum,
  COALESCE(SUM(packet.candidate_count),0),COALESCE(bit_xor(packet.candidate_checksum),0),COALESCE(SUM(packet.output_row_count),0),COALESCE(bit_xor(packet.output_checksum),0)
 FROM finalize_ready ready LEFT JOIN partnerships.joint_bidders_pair_packets_20260723010000 packet ON packet.run_id=ready.run_id AND packet.year=ready.year AND packet.month=ready.month
 GROUP BY ready.run_id,ready.year,ready.month,ready.pair_row_count,ready.pair_checksum,ready.anchor_row_count,ready.anchor_checksum ON CONFLICT DO NOTHING RETURNING *
), triple_progress_seed AS (
 INSERT INTO partnerships.joint_bidders_triple_batch_progress(run_id,year,month) SELECT run_id,year,month FROM finalize_ready ON CONFLICT DO NOTHING RETURNING run_id
), completed AS (
 INSERT INTO partnerships.joint_bidders_recalculation_batches(run_id,combination_size,year,month,candidate_count,row_count,byte_count,checksum)
 SELECT finalize.run_id,2,finalize.year,finalize.month,finalize.packet_candidate_count,finalize.pair_row_count,0,finalize.pair_checksum
 FROM finalize_inserted finalize,triple_progress_seed
 ON CONFLICT DO NOTHING RETURNING run_id
)
SELECT 0::integer removed_count,COALESCE((SELECT COUNT(*) FROM pair_inserted),0)::integer upserted_count,
 COALESCE(EXISTS(SELECT 1 FROM completed) OR EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_batches batch WHERE batch.run_id=sqlc.arg('run_id')::bigint AND batch.combination_size=2 AND batch.year=sqlc.arg('year')::integer AND batch.month=sqlc.arg('month')::integer),false)::boolean completed,
 GREATEST(COALESCE((SELECT SUM(candidate_count) FROM packet_values),0),COALESCE((SELECT aggregate_count FROM finalize_value),0),COALESCE((SELECT COUNT(*) FROM packets_inserted),0),CASE WHEN EXISTS(SELECT 1 FROM progress_seed) OR EXISTS(SELECT 1 FROM scope_advanced) THEN 1 ELSE 0 END)::integer processed_candidates;

-- name: ProcessJointBiddersTripleBatch :one
WITH lock_acquired AS MATERIALIZED (SELECT pg_advisory_xact_lock(4724891851170)),
input AS MATERIALIZED (
 SELECT run.id run_id,run.target_threshold threshold,sqlc.arg('year')::integer target_year,sqlc.arg('month')::integer target_month
 FROM partnerships.joint_bidders_recalculation_runs run CROSS JOIN lock_acquired
 WHERE run.id=sqlc.arg('run_id')::bigint AND run.status='building' AND run.snapshot_completed_at IS NOT NULL
  AND sqlc.arg('year')::integer BETWEEN 2016 AND run.through_year AND sqlc.arg('month')::integer BETWEEN 0 AND 12
  AND NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_batches batch WHERE batch.run_id=run.id AND batch.combination_size=3 AND batch.year=sqlc.arg('year')::integer AND batch.month=sqlc.arg('month')::integer)
 FOR UPDATE OF run
), progress_seed AS (
 INSERT INTO partnerships.joint_bidders_triple_batch_progress(run_id,year,month)
 SELECT run_id,target_year,target_month FROM input ON CONFLICT DO NOTHING RETURNING *
), progress AS MATERIALIZED (
 SELECT progress.* FROM partnerships.joint_bidders_triple_batch_progress progress,input
 WHERE progress.run_id=input.run_id AND progress.year=input.target_year AND progress.month=input.target_month
   AND NOT EXISTS(SELECT 1 FROM progress_seed)
 UNION ALL SELECT seed.* FROM progress_seed seed
), next_anchor AS MATERIALIZED (
 SELECT progress.current_anchor_bin anchor_bin FROM progress WHERE NOT progress.completed AND progress.current_anchor_bin IS NOT NULL AND NOT EXISTS(SELECT 1 FROM progress_seed)
 UNION ALL
 SELECT selected.anchor_bin FROM progress
 CROSS JOIN LATERAL(
  SELECT edge.anchor_bin
  FROM partnerships.joint_bidders_triple_anchor_edges edge
  WHERE edge.run_id=progress.run_id AND edge.year=progress.year AND edge.month=progress.month
    AND (progress.last_anchor_bin IS NULL OR edge.anchor_bin>progress.last_anchor_bin)
    AND EXISTS(SELECT 1 FROM partnerships.joint_bidders_triple_anchor_edges neighbor
      WHERE neighbor.run_id=edge.run_id AND neighbor.year=edge.year AND neighbor.month=edge.month
        AND neighbor.anchor_bin=edge.anchor_bin AND neighbor.neighbor_bin>edge.neighbor_bin)
  ORDER BY edge.anchor_bin,edge.neighbor_bin LIMIT 1
 ) selected WHERE NOT progress.completed AND progress.current_anchor_bin IS NULL AND NOT EXISTS(SELECT 1 FROM progress_seed)
 LIMIT 1
), candidate_pool AS MATERIALIZED (
 SELECT first_edge.neighbor_bin neighbor_1,second_edge.neighbor_bin neighbor_2,
   sorted.bins[1] bin1,sorted.bins[2] bin2,sorted.bins[3] bin3
 FROM input JOIN progress ON true JOIN next_anchor anchor ON true
 JOIN partnerships.joint_bidders_triple_anchor_edges first_edge ON first_edge.run_id=input.run_id AND first_edge.year=input.target_year AND first_edge.month=input.target_month AND first_edge.anchor_bin=anchor.anchor_bin
 JOIN partnerships.joint_bidders_triple_anchor_edges second_edge ON second_edge.run_id=first_edge.run_id AND second_edge.year=first_edge.year AND second_edge.month=first_edge.month AND second_edge.anchor_bin=first_edge.anchor_bin AND second_edge.neighbor_bin>first_edge.neighbor_bin
 CROSS JOIN LATERAL(SELECT ARRAY_AGG(value ORDER BY value) bins FROM unnest(ARRAY[anchor.anchor_bin,first_edge.neighbor_bin,second_edge.neighbor_bin]) value) sorted
 WHERE progress.last_neighbor_1 IS NULL OR (first_edge.neighbor_bin,second_edge.neighbor_bin)>(progress.last_neighbor_1,progress.last_neighbor_2)
 ORDER BY first_edge.neighbor_bin,second_edge.neighbor_bin LIMIT 50001
), candidates_with_fanout AS MATERIALIZED (
 SELECT candidate.*,LEAST(total1.total_tenders,total2.total_tenders,total3.total_tenders)::bigint input_fanout,
  CASE LEAST(total1.total_tenders,total2.total_tenders,total3.total_tenders)
   WHEN total1.total_tenders THEN candidate.bin1 WHEN total2.total_tenders THEN candidate.bin2 ELSE candidate.bin3 END driver_bin
 FROM input JOIN candidate_pool candidate ON true
 JOIN partnerships.joint_bidders_supplier_totals total1 ON total1.run_id=input.run_id AND total1.year=input.target_year AND total1.month=input.target_month AND total1.scope=3 AND total1.supplier_bin=candidate.bin1
 JOIN partnerships.joint_bidders_supplier_totals total2 ON total2.run_id=input.run_id AND total2.year=input.target_year AND total2.month=input.target_month AND total2.scope=3 AND total2.supplier_bin=candidate.bin2
 JOIN partnerships.joint_bidders_supplier_totals total3 ON total3.run_id=input.run_id AND total3.year=input.target_year AND total3.month=input.target_month AND total3.scope=3 AND total3.supplier_bin=candidate.bin3
), ranked_candidates AS MATERIALIZED (
 SELECT candidate.*,SUM(input_fanout) OVER(ORDER BY neighbor_1,neighbor_2) cumulative_fanout,
  ROW_NUMBER() OVER(ORDER BY neighbor_1,neighbor_2) candidate_number
 FROM candidates_with_fanout candidate
), packet_candidates AS MATERIALIZED (
 SELECT * FROM ranked_candidates WHERE cumulative_fanout<=50000
), high_candidate AS MATERIALIZED (
 SELECT candidate.* FROM ranked_candidates candidate
 WHERE candidate.candidate_number=1 AND candidate.input_fanout>50000 AND NOT EXISTS(SELECT 1 FROM packet_candidates)
), partial AS MATERIALIZED (
 SELECT partial.* FROM partnerships.joint_bidders_triple_partial partial,input
 WHERE partial.run_id=input.run_id AND partial.year=input.target_year AND partial.month=input.target_month
), high_driver_pool AS MATERIALIZED (
 SELECT membership.trd_buy_id,membership.tender_region_id
 FROM input JOIN high_candidate candidate ON true
 JOIN partnerships.joint_bidders_tender_membership_snapshot membership ON membership.run_id=input.run_id AND membership.year=input.target_year AND membership.month=input.target_month AND membership.supplier_bin=candidate.driver_bin
 WHERE NOT EXISTS(SELECT 1 FROM partial) OR membership.trd_buy_id>(SELECT last_tender_id FROM partial)
 ORDER BY membership.trd_buy_id LIMIT 50001
), high_driver_rows AS MATERIALIZED (
 SELECT * FROM high_driver_pool ORDER BY trd_buy_id LIMIT 50000
), high_matches AS MATERIALIZED (
 SELECT membership.trd_buy_id,MAX(membership.tender_region_id)::integer tender_region_id
 FROM input JOIN high_candidate candidate ON true
 JOIN partnerships.joint_bidders_tender_membership_snapshot membership
  ON membership.run_id=input.run_id AND membership.year=input.target_year AND membership.month=input.target_month
  AND membership.trd_buy_id<=COALESCE((SELECT MAX(trd_buy_id) FROM high_driver_rows),'-9223372036854775808'::bigint)
  AND (NOT EXISTS(SELECT 1 FROM partial) OR membership.trd_buy_id>(SELECT last_tender_id FROM partial))
  AND membership.supplier_bin IN(candidate.bin1,candidate.bin2,candidate.bin3)
 GROUP BY membership.trd_buy_id HAVING COUNT(DISTINCT membership.supplier_bin)=3
), high_chunk AS MATERIALIZED (
 SELECT COALESCE((SELECT COUNT(*) FROM high_driver_rows),0)::bigint scanned_rows,
  COALESCE((SELECT MAX(trd_buy_id) FROM high_driver_rows),0)::bigint last_tender_id,
  COALESCE((SELECT COUNT(*) FROM high_matches),0)::bigint joint_count,
  COALESCE((SELECT jsonb_object_agg(tender_region_id::text,region_count) FROM (
    SELECT tender_region_id,COUNT(*)::bigint region_count FROM high_matches GROUP BY tender_region_id
  ) region_counts),'{}'::jsonb) region_counts,
  (SELECT COUNT(*)>50000 FROM high_driver_pool) has_more
 FROM input,high_candidate candidate
), normal_stats AS MATERIALIZED (
 SELECT candidate.*,stats.joint_count,stats.region_counts
 FROM input JOIN packet_candidates candidate ON true
 CROSS JOIN LATERAL(
  SELECT COALESCE(SUM(region_count),0)::bigint joint_count,COALESCE(jsonb_object_agg(tender_region_id::text,region_count),'{}'::jsonb) region_counts
  FROM (
   SELECT membership.tender_region_id,COUNT(*)::bigint region_count
   FROM partnerships.joint_bidders_tender_membership_snapshot membership
   WHERE membership.run_id=input.run_id AND membership.year=input.target_year AND membership.month=input.target_month AND membership.supplier_bin=candidate.driver_bin
    AND EXISTS(SELECT 1 FROM partnerships.joint_bidders_tender_membership_snapshot member1
     WHERE member1.run_id=input.run_id AND member1.year=input.target_year AND member1.month=input.target_month AND member1.trd_buy_id=membership.trd_buy_id AND member1.supplier_bin=candidate.bin1)
    AND EXISTS(SELECT 1 FROM partnerships.joint_bidders_tender_membership_snapshot member2
     WHERE member2.run_id=input.run_id AND member2.year=input.target_year AND member2.month=input.target_month AND member2.trd_buy_id=membership.trd_buy_id AND member2.supplier_bin=candidate.bin2)
    AND EXISTS(SELECT 1 FROM partnerships.joint_bidders_tender_membership_snapshot member3
     WHERE member3.run_id=input.run_id AND member3.year=input.target_year AND member3.month=input.target_month AND member3.trd_buy_id=membership.trd_buy_id AND member3.supplier_bin=candidate.bin3)
   GROUP BY membership.tender_region_id
  ) region_counts
 ) stats
), partial_upserted AS (
 INSERT INTO partnerships.joint_bidders_triple_partial(run_id,year,month,anchor_bin,neighbor_1,neighbor_2,bin_1,bin_2,bin_3,driver_bin,last_tender_id,scanned_rows,joint_tender_count,region_counts)
 SELECT input.run_id,input.target_year,input.target_month,anchor.anchor_bin,candidate.neighbor_1,candidate.neighbor_2,candidate.bin1,candidate.bin2,candidate.bin3,candidate.driver_bin,
  chunk.last_tender_id,chunk.scanned_rows,chunk.joint_count,chunk.region_counts
 FROM input,next_anchor anchor,high_candidate candidate,high_chunk chunk WHERE chunk.has_more
 ON CONFLICT(run_id,year,month) DO UPDATE SET last_tender_id=EXCLUDED.last_tender_id,
  scanned_rows=partnerships.joint_bidders_triple_partial.scanned_rows+EXCLUDED.scanned_rows,
  joint_tender_count=partnerships.joint_bidders_triple_partial.joint_tender_count+EXCLUDED.joint_tender_count,
  region_counts=partnerships.joint_bidders_merge_counts(partnerships.joint_bidders_triple_partial.region_counts,EXCLUDED.region_counts)
 RETURNING run_id
), high_complete AS MATERIALIZED (
 SELECT candidate.*,COALESCE(partial.joint_tender_count,0)+chunk.joint_count joint_count,
  partnerships.joint_bidders_merge_counts(COALESCE(partial.region_counts,'{}'::jsonb),chunk.region_counts) region_counts
 FROM high_candidate candidate CROSS JOIN high_chunk chunk LEFT JOIN partial ON true WHERE NOT chunk.has_more
), completed_stats AS MATERIALIZED (
 SELECT neighbor_1,neighbor_2,bin1,bin2,bin3,joint_count,region_counts FROM normal_stats
 UNION ALL SELECT neighbor_1,neighbor_2,bin1,bin2,bin3,joint_count,region_counts FROM high_complete
), computed AS MATERIALIZED (
 SELECT input.run_id,stats.*,input.target_year AS output_year,input.target_month AS output_month,total1.total_tenders total1,total2.total_tenders total2,total3.total_tenders total3,
  ROUND(stats.joint_count::numeric/total1.total_tenders*100,1) pct1,ROUND(stats.joint_count::numeric/total2.total_tenders*100,1) pct2,ROUND(stats.joint_count::numeric/total3.total_tenders*100,1) pct3,
  region_mode.region_id
 FROM input JOIN completed_stats stats ON true
 JOIN partnerships.joint_bidders_supplier_totals total1 ON total1.run_id=input.run_id AND total1.year=input.target_year AND total1.month=input.target_month AND total1.scope=3 AND total1.supplier_bin=stats.bin1
 JOIN partnerships.joint_bidders_supplier_totals total2 ON total2.run_id=input.run_id AND total2.year=input.target_year AND total2.month=input.target_month AND total2.scope=3 AND total2.supplier_bin=stats.bin2
 JOIN partnerships.joint_bidders_supplier_totals total3 ON total3.run_id=input.run_id AND total3.year=input.target_year AND total3.month=input.target_month AND total3.scope=3 AND total3.supplier_bin=stats.bin3
 CROSS JOIN LATERAL(SELECT key::integer region_id FROM jsonb_each_text(stats.region_counts) ORDER BY value::bigint DESC,key::integer LIMIT 1) region_mode
 WHERE stats.joint_count>=3 AND GREATEST(ROUND(stats.joint_count::numeric/total1.total_tenders*100,1),ROUND(stats.joint_count::numeric/total2.total_tenders*100,1),ROUND(stats.joint_count::numeric/total3.total_tenders*100,1))>=input.threshold
), upserted AS (
 INSERT INTO partnerships.joint_bidders_3_shadow(run_id,participant_bin_1,participant_bin_2,participant_bin_3,year,month,joint_tender_count,participant_1_total,participant_2_total,participant_3_total,participant_1_percentage,participant_2_percentage,participant_3_percentage,max_percentage,region_id)
 SELECT run_id,bin1,bin2,bin3,output_year,output_month,joint_count,total1,total2,total3,pct1,pct2,pct3,GREATEST(pct1,pct2,pct3),region_id FROM computed
 ON CONFLICT(run_id,participant_bin_1,participant_bin_2,participant_bin_3,year,month) DO UPDATE SET
  joint_tender_count=EXCLUDED.joint_tender_count,participant_1_total=EXCLUDED.participant_1_total,participant_2_total=EXCLUDED.participant_2_total,participant_3_total=EXCLUDED.participant_3_total,
  participant_1_percentage=EXCLUDED.participant_1_percentage,participant_2_percentage=EXCLUDED.participant_2_percentage,participant_3_percentage=EXCLUDED.participant_3_percentage,max_percentage=EXCLUDED.max_percentage,region_id=EXCLUDED.region_id
 WHERE (partnerships.joint_bidders_3_shadow.joint_tender_count,partnerships.joint_bidders_3_shadow.participant_1_total,partnerships.joint_bidders_3_shadow.participant_2_total,
  partnerships.joint_bidders_3_shadow.participant_3_total,partnerships.joint_bidders_3_shadow.participant_1_percentage,partnerships.joint_bidders_3_shadow.participant_2_percentage,
  partnerships.joint_bidders_3_shadow.participant_3_percentage,partnerships.joint_bidders_3_shadow.max_percentage,partnerships.joint_bidders_3_shadow.region_id)
 IS DISTINCT FROM(EXCLUDED.joint_tender_count,EXCLUDED.participant_1_total,EXCLUDED.participant_2_total,EXCLUDED.participant_3_total,
  EXCLUDED.participant_1_percentage,EXCLUDED.participant_2_percentage,EXCLUDED.participant_3_percentage,EXCLUDED.max_percentage,EXCLUDED.region_id)
 RETURNING *
), packet_value AS MATERIALIZED (
 SELECT COALESCE((SELECT COUNT(*) FROM completed_stats),0)::bigint candidate_count,
  CASE WHEN EXISTS(SELECT 1 FROM high_candidate) THEN (SELECT COUNT(*) FROM high_driver_rows) ELSE COALESCE((SELECT SUM(input_fanout) FROM packet_candidates),0) END::bigint input_row_count,
  COALESCE((SELECT bit_xor(hashtextextended(concat_ws('|',bin1,bin2,bin3),0)) FROM completed_stats),0)::bigint candidate_checksum,
  (SELECT COUNT(*) FROM computed)::bigint output_row_count,
  COALESCE((SELECT bit_xor(hashtextextended(concat_ws('|',bin1,bin2,bin3,output_year,output_month,joint_count,total1,total2,total3,pct1,pct2,pct3,GREATEST(pct1,pct2,pct3),region_id),0)) FROM computed),0)::bigint output_checksum
), packet_inserted AS (
 INSERT INTO partnerships.joint_bidders_triple_packets_20260723010000(run_id,year,month,packet_number,anchor_bin,first_neighbor_1,first_neighbor_2,last_neighbor_1,last_neighbor_2,subrange_last_tender_id,candidate_count,input_row_count,candidate_checksum,output_row_count,output_checksum)
 SELECT input.run_id,input.target_year,input.target_month,progress.packet_count+1,anchor.anchor_bin,
  COALESCE((SELECT neighbor_1 FROM ranked_candidates ORDER BY neighbor_1,neighbor_2 LIMIT 1),progress.last_neighbor_1),COALESCE((SELECT neighbor_2 FROM ranked_candidates ORDER BY neighbor_1,neighbor_2 LIMIT 1),progress.last_neighbor_2),
  COALESCE((SELECT neighbor_1 FROM completed_stats ORDER BY neighbor_1 DESC,neighbor_2 DESC LIMIT 1),COALESCE(progress.last_neighbor_1,(SELECT neighbor_1 FROM high_candidate))),
  COALESCE((SELECT neighbor_2 FROM completed_stats ORDER BY neighbor_1 DESC,neighbor_2 DESC LIMIT 1),COALESCE(progress.last_neighbor_2,(SELECT neighbor_2 FROM high_candidate))),
  (SELECT last_tender_id FROM high_chunk),value.candidate_count,value.input_row_count,value.candidate_checksum,value.output_row_count,value.output_checksum
 FROM input,progress,next_anchor anchor,packet_value value
 WHERE EXISTS(SELECT 1 FROM packet_candidates) OR EXISTS(SELECT 1 FROM high_candidate)
 RETURNING run_id
), partial_deleted AS (
 DELETE FROM partnerships.joint_bidders_triple_partial partial USING high_complete,input
 WHERE partial.run_id=input.run_id AND partial.year=input.target_year AND partial.month=input.target_month RETURNING partial.run_id
), progress_advanced AS (
 UPDATE partnerships.joint_bidders_triple_batch_progress target SET
  current_anchor_bin=anchor.anchor_bin,
  last_neighbor_1=CASE WHEN EXISTS(SELECT 1 FROM completed_stats) THEN (SELECT neighbor_1 FROM completed_stats ORDER BY neighbor_1 DESC,neighbor_2 DESC LIMIT 1) ELSE target.last_neighbor_1 END,
  last_neighbor_2=CASE WHEN EXISTS(SELECT 1 FROM completed_stats) THEN (SELECT neighbor_2 FROM completed_stats ORDER BY neighbor_1 DESC,neighbor_2 DESC LIMIT 1) ELSE target.last_neighbor_2 END,
  packet_count=target.packet_count+1,candidate_count=target.candidate_count+value.candidate_count,
  candidate_checksum=target.candidate_checksum#value.candidate_checksum,output_row_count=target.output_row_count+value.output_row_count,
  output_checksum=target.output_checksum#value.output_checksum,updated_at=NOW()
 FROM progress,next_anchor anchor,packet_value value,packet_inserted
 WHERE target.run_id=progress.run_id AND target.year=progress.year AND target.month=progress.month RETURNING target.*
), anchor_finished AS (
 UPDATE partnerships.joint_bidders_triple_batch_progress target SET last_anchor_bin=anchor.anchor_bin,current_anchor_bin=NULL,last_neighbor_1=NULL,last_neighbor_2=NULL,updated_at=NOW()
 FROM progress,next_anchor anchor WHERE target.run_id=progress.run_id AND target.year=progress.year AND target.month=progress.month
  AND NOT EXISTS(SELECT 1 FROM candidate_pool) RETURNING target.*
), all_anchors_done AS (
 UPDATE partnerships.joint_bidders_triple_batch_progress target SET completed=true,updated_at=NOW()
 FROM progress WHERE target.run_id=progress.run_id AND target.year=progress.year AND target.month=progress.month
  AND NOT progress.completed AND NOT EXISTS(SELECT 1 FROM next_anchor) RETURNING target.*
), finalized_progress AS MATERIALIZED (
 SELECT * FROM progress WHERE progress.completed UNION ALL SELECT * FROM all_anchors_done
), last_finalize AS MATERIALIZED (
 SELECT finalize.* FROM partnerships.joint_bidders_triple_finalize_batches finalize,finalized_progress progress
 WHERE finalize.run_id=progress.run_id AND finalize.year=progress.year AND finalize.month=progress.month ORDER BY finalize.batch_number DESC LIMIT 1
), finalize_rows AS MATERIALIZED (
 SELECT shadow.* FROM partnerships.joint_bidders_3_shadow shadow,finalized_progress progress
 WHERE shadow.run_id=progress.run_id AND shadow.year=progress.year AND shadow.month=progress.month
  AND (NOT EXISTS(SELECT 1 FROM last_finalize) OR (shadow.participant_bin_1,shadow.participant_bin_2,shadow.participant_bin_3)>((SELECT last_bin_1 FROM last_finalize),(SELECT last_bin_2 FROM last_finalize),(SELECT last_bin_3 FROM last_finalize)))
 ORDER BY shadow.participant_bin_1,shadow.participant_bin_2,shadow.participant_bin_3 LIMIT 50000
), finalize_value AS MATERIALIZED (
 SELECT COUNT(*)::bigint row_count,COALESCE(SUM(pg_column_size(finalize_rows)),0)::bigint byte_count,
  COALESCE(bit_xor(hashtextextended(concat_ws('|',participant_bin_1,participant_bin_2,participant_bin_3,year,month,joint_tender_count,participant_1_total,participant_2_total,participant_3_total,participant_1_percentage,participant_2_percentage,participant_3_percentage,max_percentage,region_id),0)),0)::bigint checksum,
  (ARRAY_AGG(participant_bin_1 ORDER BY participant_bin_1 DESC,participant_bin_2 DESC,participant_bin_3 DESC))[1] last_bin_1,
  (ARRAY_AGG(participant_bin_2 ORDER BY participant_bin_1 DESC,participant_bin_2 DESC,participant_bin_3 DESC))[1] last_bin_2,
  (ARRAY_AGG(participant_bin_3 ORDER BY participant_bin_1 DESC,participant_bin_2 DESC,participant_bin_3 DESC))[1] last_bin_3 FROM finalize_rows
), finalize_inserted AS (
 INSERT INTO partnerships.joint_bidders_triple_finalize_batches(run_id,year,month,batch_number,row_count,byte_count,checksum,last_bin_1,last_bin_2,last_bin_3)
 SELECT progress.run_id,progress.year,progress.month,COALESCE(last_finalize.batch_number,0)+1,value.row_count,value.byte_count,value.checksum,value.last_bin_1,value.last_bin_2,value.last_bin_3
 FROM finalized_progress progress CROSS JOIN finalize_value value LEFT JOIN last_finalize ON true WHERE value.row_count>0 ON CONFLICT DO NOTHING RETURNING run_id
), batch_value AS MATERIALIZED (
 SELECT progress.run_id,progress.year,progress.month,progress.candidate_count,
  COALESCE((SELECT SUM(row_count) FROM partnerships.joint_bidders_triple_finalize_batches finalize WHERE finalize.run_id=progress.run_id AND finalize.year=progress.year AND finalize.month=progress.month),0)::bigint row_count,
  COALESCE((SELECT SUM(byte_count) FROM partnerships.joint_bidders_triple_finalize_batches finalize WHERE finalize.run_id=progress.run_id AND finalize.year=progress.year AND finalize.month=progress.month),0)::bigint byte_count,
  COALESCE((SELECT bit_xor(checksum) FROM partnerships.joint_bidders_triple_finalize_batches finalize WHERE finalize.run_id=progress.run_id AND finalize.year=progress.year AND finalize.month=progress.month),0)::bigint checksum
 FROM finalized_progress progress
), completed AS (
 INSERT INTO partnerships.joint_bidders_recalculation_batches(run_id,combination_size,year,month,candidate_count,row_count,byte_count,checksum)
 SELECT value.run_id,3,value.year,value.month,value.candidate_count,value.row_count,value.byte_count,value.checksum FROM batch_value value,finalize_value WHERE finalize_value.row_count=0 ON CONFLICT DO NOTHING RETURNING run_id
)
SELECT 0::integer removed_count,(SELECT COUNT(*) FROM upserted)::integer upserted_count,
 COALESCE(EXISTS(SELECT 1 FROM completed) OR EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_batches batch WHERE batch.run_id=sqlc.arg('run_id')::bigint AND batch.combination_size=3 AND batch.year=sqlc.arg('year')::integer AND batch.month=sqlc.arg('month')::integer),false)::boolean completed,
 GREATEST(COALESCE((SELECT input_row_count FROM packet_value),0),COALESCE((SELECT candidate_count FROM packet_value),0),CASE WHEN EXISTS(SELECT 1 FROM progress_seed) OR EXISTS(SELECT 1 FROM anchor_finished) OR EXISTS(SELECT 1 FROM all_anchors_done) THEN 1 ELSE 0 END,COALESCE((SELECT row_count FROM finalize_value),0))::integer processed_candidates;

-- name: PublishJointBiddersRecalculation :one
WITH lock_acquired AS MATERIALIZED (SELECT pg_advisory_xact_lock(4724891851170)),
run AS MATERIALIZED (
 SELECT run.* FROM partnerships.joint_bidders_recalculation_runs run CROSS JOIN lock_acquired
 WHERE run.id=sqlc.arg('run_id')::bigint AND run.status='building' FOR UPDATE OF run
), packet_to_validate AS MATERIALIZED (
 SELECT packet.* FROM partnerships.joint_bidders_triple_packets_20260723010000 packet,run
 WHERE packet.run_id=run.id AND NOT packet.publication_validated
   AND (SELECT COUNT(*) FROM partnerships.joint_bidders_snapshot_batches snapshot WHERE snapshot.run_id=run.id)=((run.through_year-2016+1)*13)
   AND (SELECT COUNT(*) FROM partnerships.joint_bidders_recalculation_batches batch WHERE batch.run_id=run.id)=((run.through_year-2016+1)*26)
 ORDER BY packet.year,packet.month,packet.packet_number LIMIT 256
), packet_validated AS (
 UPDATE partnerships.joint_bidders_triple_packets_20260723010000 packet SET publication_validated=true
 FROM packet_to_validate target
 WHERE (packet.run_id,packet.year,packet.month,packet.packet_number)=(target.run_id,target.year,target.month,target.packet_number)
   AND target.candidate_count BETWEEN 0 AND 50000 AND target.input_row_count BETWEEN 0 AND 50000
 RETURNING packet.run_id
), needs_validation AS MATERIALIZED (
 SELECT * FROM run WHERE publication_validated_at IS NULL AND NOT EXISTS(SELECT 1 FROM packet_to_validate)
), expected AS MATERIALIZED (
 SELECT run.id run_id,size::smallint combination_size,year_value::integer expected_year,month_value::integer expected_month
 FROM needs_validation run CROSS JOIN generate_series(2,3) size
 CROSS JOIN generate_series(2016,run.through_year) year_value CROSS JOIN generate_series(0,12) month_value
), snapshot_expected AS MATERIALIZED (
 SELECT run.id run_id,year_value::integer expected_year,month_value::integer expected_month FROM needs_validation run
 CROSS JOIN generate_series(2016,run.through_year) year_value CROSS JOIN generate_series(0,12) month_value
), snapshot_packet_metadata AS MATERIALIZED (
 SELECT packet.run_id,packet.year,packet.month,SUM(packet.row_count)::bigint row_count,
  COALESCE(bit_xor(packet.checksum),0)::bigint checksum,
  BOOL_AND(packet.tender_count<=500 AND packet.input_row_count<=20000) bounded
 FROM partnerships.joint_bidders_snapshot_packets packet,needs_validation run WHERE packet.run_id=run.id
 GROUP BY packet.run_id,packet.year,packet.month
), pair_packet_metadata AS MATERIALIZED (
 SELECT packet.run_id,packet.year,packet.month,SUM(packet.candidate_count)::bigint candidate_count,
  COALESCE(bit_xor(packet.candidate_checksum),0)::bigint candidate_checksum,
  SUM(packet.output_row_count)::bigint output_row_count,COALESCE(bit_xor(packet.output_checksum),0)::bigint output_checksum,
  BOOL_AND(packet.member_count<=200 AND packet.candidate_count<=19900 AND
           packet.output_row_count<=packet.candidate_count*2 AND packet.output_row_count<=100000) bounded
 FROM partnerships.joint_bidders_pair_packets_20260723010000 packet,needs_validation run WHERE packet.run_id=run.id
 GROUP BY packet.run_id,packet.year,packet.month
), triple_packet_metadata AS MATERIALIZED (
 SELECT packet.run_id,packet.year,packet.month,COUNT(*)::bigint packet_count,SUM(packet.candidate_count)::bigint candidate_count,
  COALESCE(bit_xor(packet.candidate_checksum),0)::bigint candidate_checksum,
  SUM(packet.output_row_count)::bigint output_row_count,COALESCE(bit_xor(packet.output_checksum),0)::bigint output_checksum,
  BOOL_AND(packet.publication_validated AND packet.candidate_count<=50000 AND packet.input_row_count<=50000) bounded
 FROM partnerships.joint_bidders_triple_packets_20260723010000 packet,needs_validation run WHERE packet.run_id=run.id
 GROUP BY packet.run_id,packet.year,packet.month
), triple_finalize_metadata AS MATERIALIZED (
 SELECT finalize.run_id,finalize.year,finalize.month,SUM(finalize.row_count)::bigint row_count,
  COALESCE(bit_xor(finalize.checksum),0)::bigint checksum,BOOL_AND(finalize.row_count<=50000) bounded
 FROM partnerships.joint_bidders_triple_finalize_batches finalize,needs_validation run WHERE finalize.run_id=run.id
 GROUP BY finalize.run_id,finalize.year,finalize.month
), validated AS (
 UPDATE partnerships.joint_bidders_recalculation_runs target SET publication_validated_at=NOW(),updated_at=NOW()
 FROM needs_validation run WHERE target.id=run.id AND run.snapshot_completed_at IS NOT NULL
 AND NOT EXISTS(SELECT run_id,expected_year,expected_month FROM snapshot_expected EXCEPT SELECT run_id,year,month FROM partnerships.joint_bidders_snapshot_batches WHERE run_id=run.id)
 AND NOT EXISTS(SELECT run_id,year,month FROM partnerships.joint_bidders_snapshot_batches WHERE run_id=run.id EXCEPT SELECT run_id,expected_year,expected_month FROM snapshot_expected)
 AND NOT EXISTS(SELECT run_id,combination_size,expected_year,expected_month FROM expected EXCEPT SELECT run_id,combination_size,year,month FROM partnerships.joint_bidders_recalculation_batches WHERE run_id=run.id)
 AND NOT EXISTS(SELECT run_id,combination_size,year,month FROM partnerships.joint_bidders_recalculation_batches WHERE run_id=run.id EXCEPT SELECT run_id,combination_size,expected_year,expected_month FROM expected)
 AND NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_snapshot_batches batch LEFT JOIN snapshot_packet_metadata metadata USING(run_id,year,month)
  WHERE batch.run_id=run.id AND (batch.membership_count,batch.checksum,true) IS DISTINCT FROM(COALESCE(metadata.row_count,0),COALESCE(metadata.checksum,0),COALESCE(metadata.bounded,true)))
 AND NOT EXISTS(
  SELECT 1 FROM partnerships.joint_bidders_pair_packets_20260723010000 packet
  WHERE packet.run_id=run.id GROUP BY packet.run_id,packet.year,packet.month,packet.packet_number
  HAVING SUM(packet.candidate_count)>50000 OR SUM(packet.output_row_count)>100000
 )
 AND NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_pair_finalize finalize
  LEFT JOIN pair_packet_metadata metadata USING(run_id,year,month)
  JOIN partnerships.joint_bidders_recalculation_batches batch ON batch.run_id=finalize.run_id AND batch.year=finalize.year AND batch.month=finalize.month AND batch.combination_size=2
  WHERE finalize.run_id=run.id AND
   (finalize.packet_candidate_count,finalize.packet_candidate_checksum,finalize.packet_output_row_count,finalize.packet_output_checksum,
    finalize.pair_row_count,finalize.pair_checksum,true) IS DISTINCT FROM
   (COALESCE(metadata.candidate_count,0),COALESCE(metadata.candidate_checksum,0),COALESCE(metadata.output_row_count,0),COALESCE(metadata.output_checksum,0),batch.row_count,batch.checksum,COALESCE(metadata.bounded,true)))
 AND NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_triple_batch_progress progress
  LEFT JOIN triple_packet_metadata packets ON packets.run_id=progress.run_id AND packets.year=progress.year AND packets.month=progress.month
  JOIN partnerships.joint_bidders_recalculation_batches batch ON batch.run_id=progress.run_id AND batch.year=progress.year AND batch.month=progress.month AND batch.combination_size=3
  LEFT JOIN triple_finalize_metadata finalize ON finalize.run_id=progress.run_id AND finalize.year=progress.year AND finalize.month=progress.month
  WHERE progress.run_id=run.id AND
   (progress.completed,progress.packet_count,progress.candidate_count,progress.candidate_checksum,progress.output_row_count,progress.output_checksum,
    batch.row_count,batch.checksum,true,true) IS DISTINCT FROM
   (true,COALESCE(packets.packet_count,0),COALESCE(packets.candidate_count,0),COALESCE(packets.candidate_checksum,0),COALESCE(packets.output_row_count,0),COALESCE(packets.output_checksum,0),
    COALESCE(finalize.row_count,0),COALESCE(finalize.checksum,0),COALESCE(packets.bounded,true),COALESCE(finalize.bounded,true)))
 AND EXISTS(SELECT 1 FROM service_config config WHERE config.key='frequent_cobidders_threshold'
   AND CASE WHEN config.value~'^([0-9]+([.][0-9]+)?|[.][0-9]+)$' THEN config.value::numeric ELSE NULL END IN(50,run.target_threshold))
 RETURNING target.*
), active_run AS MATERIALIZED (
 SELECT * FROM run WHERE publication_validated_at IS NOT NULL
 UNION ALL SELECT * FROM validated
), internal_write AS MATERIALIZED (
 SELECT set_config('adalqarau.joint_bidders_internal_write',active_run.id::text,true)
 FROM active_run
), progress_seed AS (
 INSERT INTO partnerships.joint_bidders_publication_progress(run_id,combination_size,year,month)
 SELECT active_run.id,size::smallint,y::integer,m::integer FROM active_run
 CROSS JOIN internal_write
 CROSS JOIN generate_series(2,3) size CROSS JOIN generate_series(2016,active_run.through_year)y
 CROSS JOIN generate_series(0,12)m ON CONFLICT DO NOTHING RETURNING run_id
), target_progress AS MATERIALIZED (
 SELECT progress.* FROM partnerships.joint_bidders_publication_progress progress,active_run
 WHERE progress.run_id=active_run.id AND NOT progress.completed
   AND (SELECT COUNT(*) FROM progress_seed)>=0
   AND (SELECT COUNT(*) FROM internal_write)=1
 ORDER BY progress.combination_size,progress.year,progress.month LIMIT 1 FOR UPDATE OF progress
), pair_candidate_keys AS MATERIALIZED (
 SELECT 2::smallint AS combination_size,shadow.participant_bin_1 AS bin1,
        shadow.participant_bin_2 AS bin2,NULL::text AS bin3
 FROM target_progress progress
 JOIN partnerships.joint_bidders_2_shadow shadow ON shadow.run_id=progress.run_id
   AND shadow.year=progress.year AND shadow.month=progress.month
 WHERE progress.combination_size=2 AND (progress.packet_count=0 OR
   (shadow.participant_bin_1,shadow.participant_bin_2)>(progress.last_bin_1,progress.last_bin_2))
 ORDER BY shadow.participant_bin_1,shadow.participant_bin_2
 LIMIT 5001
), triple_candidate_keys AS MATERIALIZED (
 SELECT 3::smallint AS combination_size,shadow.participant_bin_1 AS bin1,
        shadow.participant_bin_2 AS bin2,shadow.participant_bin_3 AS bin3
 FROM target_progress progress
 JOIN partnerships.joint_bidders_3_shadow shadow ON shadow.run_id=progress.run_id
   AND shadow.year=progress.year AND shadow.month=progress.month
 WHERE progress.combination_size=3 AND (progress.packet_count=0 OR
   (shadow.participant_bin_1,shadow.participant_bin_2,shadow.participant_bin_3)>
   (progress.last_bin_1,progress.last_bin_2,progress.last_bin_3))
 ORDER BY shadow.participant_bin_1,shadow.participant_bin_2,shadow.participant_bin_3
 LIMIT 5001
), candidate_keys AS MATERIALIZED (
 SELECT * FROM pair_candidate_keys
 UNION ALL
 SELECT * FROM triple_candidate_keys
), packet_keys AS MATERIALIZED (
 SELECT * FROM candidate_keys ORDER BY bin1,bin2,bin3 NULLS FIRST LIMIT 5000
), pair_identities AS (
 INSERT INTO partnerships.joint_bidders_2_identity(participant_bin_1,participant_bin_2,year,month,last_region_id)
 SELECT shadow.participant_bin_1,shadow.participant_bin_2,shadow.year,shadow.month,shadow.region_id
 FROM packet_keys key CROSS JOIN target_progress progress
 JOIN partnerships.joint_bidders_2_shadow shadow ON shadow.run_id=progress.run_id AND shadow.year=progress.year AND shadow.month=progress.month
  AND shadow.participant_bin_1=key.bin1 AND shadow.participant_bin_2=key.bin2 WHERE key.combination_size=2
 ON CONFLICT(participant_bin_1,participant_bin_2,year,month) DO UPDATE SET last_region_id=EXCLUDED.last_region_id RETURNING *
), triple_identities AS (
 INSERT INTO partnerships.joint_bidders_3_identity(participant_bin_1,participant_bin_2,participant_bin_3,year,month,last_region_id)
 SELECT shadow.participant_bin_1,shadow.participant_bin_2,shadow.participant_bin_3,shadow.year,shadow.month,shadow.region_id
 FROM packet_keys key CROSS JOIN target_progress progress
 JOIN partnerships.joint_bidders_3_shadow shadow ON shadow.run_id=progress.run_id AND shadow.year=progress.year AND shadow.month=progress.month
  AND (shadow.participant_bin_1,shadow.participant_bin_2,shadow.participant_bin_3)=(key.bin1,key.bin2,key.bin3) WHERE key.combination_size=3
 ON CONFLICT(participant_bin_1,participant_bin_2,participant_bin_3,year,month) DO UPDATE SET last_region_id=EXCLUDED.last_region_id RETURNING *
), hidden_pairs AS (
 SELECT NULL::bigint AS id WHERE false
), upserted_pairs AS (
 INSERT INTO partnerships.joint_bidders_2_years(id,generation,participant_bin_1,participant_bin_2,year,month,joint_tender_count,
  participant_1_total,participant_2_total,participant_1_percentage,participant_2_percentage,max_percentage,region_id)
 SELECT identity.id,run.generation,shadow.participant_bin_1,shadow.participant_bin_2,shadow.year,shadow.month,shadow.joint_tender_count,
  shadow.participant_1_total,shadow.participant_2_total,shadow.participant_1_percentage,shadow.participant_2_percentage,shadow.max_percentage,shadow.region_id
 FROM packet_keys key CROSS JOIN target_progress progress CROSS JOIN active_run run
 JOIN partnerships.joint_bidders_2_shadow shadow ON shadow.run_id=progress.run_id AND shadow.year=progress.year AND shadow.month=progress.month AND shadow.participant_bin_1=key.bin1 AND shadow.participant_bin_2=key.bin2
 JOIN pair_identities identity ON (identity.participant_bin_1,identity.participant_bin_2,identity.year,identity.month)=(shadow.participant_bin_1,shadow.participant_bin_2,shadow.year,shadow.month)
 WHERE key.combination_size=2
 ON CONFLICT(generation,participant_bin_1,participant_bin_2,year,month) DO UPDATE SET
  joint_tender_count=EXCLUDED.joint_tender_count,participant_1_total=EXCLUDED.participant_1_total,participant_2_total=EXCLUDED.participant_2_total,
  participant_1_percentage=EXCLUDED.participant_1_percentage,participant_2_percentage=EXCLUDED.participant_2_percentage,max_percentage=EXCLUDED.max_percentage,region_id=EXCLUDED.region_id,updated_at=NOW()
 WHERE (partnerships.joint_bidders_2_years.joint_tender_count,partnerships.joint_bidders_2_years.participant_1_total,partnerships.joint_bidders_2_years.participant_2_total,
  partnerships.joint_bidders_2_years.participant_1_percentage,partnerships.joint_bidders_2_years.participant_2_percentage,partnerships.joint_bidders_2_years.max_percentage,partnerships.joint_bidders_2_years.region_id)
 IS DISTINCT FROM(EXCLUDED.joint_tender_count,EXCLUDED.participant_1_total,EXCLUDED.participant_2_total,EXCLUDED.participant_1_percentage,EXCLUDED.participant_2_percentage,EXCLUDED.max_percentage,EXCLUDED.region_id)
 RETURNING id
), hidden_triples AS (
 SELECT NULL::bigint AS id WHERE false
), upserted_triples AS (
 INSERT INTO partnerships.joint_bidders_3_years(id,generation,participant_bin_1,participant_bin_2,participant_bin_3,year,month,joint_tender_count,
  participant_1_total,participant_2_total,participant_3_total,participant_1_percentage,participant_2_percentage,participant_3_percentage,max_percentage,region_id)
 SELECT identity.id,run.generation,shadow.participant_bin_1,shadow.participant_bin_2,shadow.participant_bin_3,shadow.year,shadow.month,shadow.joint_tender_count,
  shadow.participant_1_total,shadow.participant_2_total,shadow.participant_3_total,shadow.participant_1_percentage,shadow.participant_2_percentage,shadow.participant_3_percentage,shadow.max_percentage,shadow.region_id
 FROM packet_keys key CROSS JOIN target_progress progress CROSS JOIN active_run run
 JOIN partnerships.joint_bidders_3_shadow shadow ON shadow.run_id=progress.run_id AND shadow.year=progress.year AND shadow.month=progress.month
  AND (shadow.participant_bin_1,shadow.participant_bin_2,shadow.participant_bin_3)=(key.bin1,key.bin2,key.bin3)
 JOIN triple_identities identity ON (identity.participant_bin_1,identity.participant_bin_2,identity.participant_bin_3,identity.year,identity.month)=(shadow.participant_bin_1,shadow.participant_bin_2,shadow.participant_bin_3,shadow.year,shadow.month)
 WHERE key.combination_size=3
 ON CONFLICT(generation,participant_bin_1,participant_bin_2,participant_bin_3,year,month) DO UPDATE SET
  joint_tender_count=EXCLUDED.joint_tender_count,participant_1_total=EXCLUDED.participant_1_total,participant_2_total=EXCLUDED.participant_2_total,participant_3_total=EXCLUDED.participant_3_total,
  participant_1_percentage=EXCLUDED.participant_1_percentage,participant_2_percentage=EXCLUDED.participant_2_percentage,participant_3_percentage=EXCLUDED.participant_3_percentage,
  max_percentage=EXCLUDED.max_percentage,region_id=EXCLUDED.region_id,updated_at=NOW()
 WHERE (partnerships.joint_bidders_3_years.joint_tender_count,partnerships.joint_bidders_3_years.participant_1_total,partnerships.joint_bidders_3_years.participant_2_total,
  partnerships.joint_bidders_3_years.participant_3_total,partnerships.joint_bidders_3_years.participant_1_percentage,partnerships.joint_bidders_3_years.participant_2_percentage,
  partnerships.joint_bidders_3_years.participant_3_percentage,partnerships.joint_bidders_3_years.max_percentage,partnerships.joint_bidders_3_years.region_id)
 IS DISTINCT FROM(EXCLUDED.joint_tender_count,EXCLUDED.participant_1_total,EXCLUDED.participant_2_total,EXCLUDED.participant_3_total,EXCLUDED.participant_1_percentage,
  EXCLUDED.participant_2_percentage,EXCLUDED.participant_3_percentage,EXCLUDED.max_percentage,EXCLUDED.region_id)
 RETURNING id
), packet_value AS MATERIALIZED (
 SELECT COUNT(*)::bigint row_count,COALESCE(bit_xor(checksum),0)::bigint checksum,
  MAX(bin1) FILTER(WHERE ordinal=total) last_bin1,MAX(bin2) FILTER(WHERE ordinal=total) last_bin2,MAX(bin3) FILTER(WHERE ordinal=total) last_bin3
 FROM (
  SELECT values_to_publish.*,ROW_NUMBER() OVER(ORDER BY bin1,bin2,bin3 NULLS FIRST) ordinal,COUNT(*) OVER() total
  FROM (
   SELECT key.bin1,key.bin2,key.bin3,hashtextextended(concat_ws('|',shadow.participant_bin_1,shadow.participant_bin_2,shadow.year,shadow.month,
    shadow.joint_tender_count,shadow.participant_1_total,shadow.participant_2_total,shadow.participant_1_percentage,shadow.participant_2_percentage,shadow.max_percentage,shadow.region_id),0) checksum
   FROM packet_keys key CROSS JOIN target_progress progress JOIN partnerships.joint_bidders_2_shadow shadow ON key.combination_size=2 AND shadow.run_id=progress.run_id AND shadow.year=progress.year AND shadow.month=progress.month AND shadow.participant_bin_1=key.bin1 AND shadow.participant_bin_2=key.bin2
   UNION ALL
   SELECT key.bin1,key.bin2,key.bin3,hashtextextended(concat_ws('|',shadow.participant_bin_1,shadow.participant_bin_2,shadow.participant_bin_3,shadow.year,shadow.month,
    shadow.joint_tender_count,shadow.participant_1_total,shadow.participant_2_total,shadow.participant_3_total,shadow.participant_1_percentage,shadow.participant_2_percentage,
    shadow.participant_3_percentage,shadow.max_percentage,shadow.region_id),0)
   FROM packet_keys key CROSS JOIN target_progress progress JOIN partnerships.joint_bidders_3_shadow shadow ON key.combination_size=3 AND shadow.run_id=progress.run_id AND shadow.year=progress.year AND shadow.month=progress.month AND (shadow.participant_bin_1,shadow.participant_bin_2,shadow.participant_bin_3)=(key.bin1,key.bin2,key.bin3)
  ) values_to_publish
 ) ordered
), progress_updated AS (
 UPDATE partnerships.joint_bidders_publication_progress progress
 SET last_bin_1=COALESCE(packet_value.last_bin1,progress.last_bin_1),last_bin_2=COALESCE(packet_value.last_bin2,progress.last_bin_2),
     last_bin_3=CASE WHEN progress.combination_size=3 THEN COALESCE(packet_value.last_bin3,progress.last_bin_3) ELSE NULL END,
     packet_count=progress.packet_count+1,processed_key_count=progress.processed_key_count+packet_value.row_count,
     checksum=progress.checksum#packet_value.checksum,completed=(SELECT COUNT(*)<=5000 FROM candidate_keys),updated_at=NOW()
 FROM target_progress,packet_value
 WHERE progress.run_id=target_progress.run_id AND progress.combination_size=target_progress.combination_size
   AND progress.year=target_progress.year AND progress.month=target_progress.month
 RETURNING progress.*
), final_ready AS MATERIALIZED (
 SELECT active_run.* FROM active_run,progress_updated
 WHERE progress_updated.completed AND NOT EXISTS(
   SELECT 1 FROM partnerships.joint_bidders_publication_progress other
   WHERE other.run_id=active_run.id AND NOT other.completed
     AND (other.combination_size,other.year,other.month)<>(progress_updated.combination_size,progress_updated.year,progress_updated.month))
 AND NOT EXISTS(
   SELECT 1 FROM partnerships.joint_bidders_publication_progress publication
   JOIN partnerships.joint_bidders_recalculation_batches batch USING(run_id,combination_size,year,month)
   WHERE publication.run_id=active_run.id
     AND (publication.combination_size,publication.year,publication.month)<>
       (progress_updated.combination_size,progress_updated.year,progress_updated.month)
     AND (publication.completed,publication.processed_key_count,publication.checksum)
       IS DISTINCT FROM (true,batch.row_count,batch.checksum)
 )
 AND EXISTS(
   SELECT 1 FROM partnerships.joint_bidders_recalculation_batches batch
   WHERE (batch.run_id,batch.combination_size,batch.year,batch.month)=
     (progress_updated.run_id,progress_updated.combination_size,progress_updated.year,progress_updated.month)
     AND (progress_updated.completed,progress_updated.processed_key_count,progress_updated.checksum)=
       (true,batch.row_count,batch.checksum)
 )
), config_updated AS (
 UPDATE service_config config SET value=final_ready.target_threshold::text,value_type='float',updated_at=NOW() FROM final_ready
 WHERE config.key='frequent_cobidders_threshold' AND (config.value,config.value_type) IS DISTINCT FROM(final_ready.target_threshold::text,'float') RETURNING config.key
), request_updated AS (
 UPDATE partnerships.joint_bidders_recalculation_request request
 SET published_generation=final_ready.generation,
     active_serving_generation=final_ready.generation,
     active_serving_through_year=final_ready.through_year,published_at=NOW()
 FROM final_ready
 WHERE request.singleton AND (request.published_generation,request.active_serving_generation,
   request.active_serving_through_year)
   IS DISTINCT FROM (final_ready.generation,final_ready.generation,final_ready.through_year)
 RETURNING request.singleton
), published AS (
 UPDATE partnerships.joint_bidders_recalculation_runs target SET status='published',published_at=NOW(),retained_until=NOW()+INTERVAL '7 days',updated_at=NOW()
 FROM final_ready WHERE target.id=final_ready.id AND (EXISTS(SELECT 1 FROM request_updated) OR
   (SELECT published_generation FROM partnerships.joint_bidders_recalculation_request WHERE singleton)=final_ready.generation) RETURNING target.id
)
SELECT EXISTS(SELECT 1 FROM published) AS published,
 COALESCE(EXISTS(SELECT 1 FROM packet_validated) OR EXISTS(SELECT 1 FROM progress_seed) OR EXISTS(SELECT 1 FROM progress_updated),false)::boolean AS progressed,
 (SELECT COUNT(*) FROM hidden_pairs)::integer AS hidden_pairs,
 (SELECT COUNT(*) FROM upserted_pairs)::integer AS upserted_pairs,
 (SELECT COUNT(*) FROM hidden_triples)::integer AS hidden_triples,
 (SELECT COUNT(*) FROM upserted_triples)::integer AS upserted_triples;

-- name: CleanupRetainedJointBiddersRecalculations :exec
WITH lock_acquired AS MATERIALIZED (SELECT pg_advisory_xact_lock(4724891851170)),
nonactive_terminal AS MATERIALIZED (
 SELECT run.id,run.generation,run.retained_until,
  ROW_NUMBER() OVER(ORDER BY run.id DESC) retention_rank
 FROM partnerships.joint_bidders_recalculation_runs run
 CROSS JOIN partnerships.joint_bidders_recalculation_request request
 CROSS JOIN lock_acquired
 WHERE request.singleton AND run.status IN('published','failed','aborted')
   AND run.generation<>request.active_serving_generation
), obsolete AS MATERIALIZED (
 SELECT id,generation FROM nonactive_terminal
 WHERE retention_rank>1 AND retained_until<NOW()
), removed_pairs AS (
 DELETE FROM partnerships.joint_bidders_2_years live USING obsolete
 WHERE live.generation=obsolete.generation AND live.generation>0 RETURNING live.id
), removed_triples AS (
 DELETE FROM partnerships.joint_bidders_3_years live USING obsolete
 WHERE live.generation=obsolete.generation AND live.generation>0 RETURNING live.id
), removed_collusion AS (
 DELETE FROM partnerships.joint_bidders_collusion_years live USING obsolete
 WHERE live.generation=obsolete.generation AND live.generation>0 RETURNING live.generation
)
DELETE FROM partnerships.joint_bidders_recalculation_runs run USING obsolete
WHERE run.id=obsolete.id AND (SELECT COUNT(*) FROM removed_pairs)>=0
 AND (SELECT COUNT(*) FROM removed_triples)>=0 AND (SELECT COUNT(*) FROM removed_collusion)>=0;

-- name: ListJointBiddersPairsExportBatch :many
WITH cursor AS (
    SELECT COALESCE(max_percentage, '-Infinity'::numeric) AS max_percentage, id
    FROM partnerships.joint_bidders_2_active
    WHERE id = sqlc.arg('after_id')
)
SELECT
    fc.id, fc.participant_bin_1, fc.participant_bin_2, fc.joint_tender_count,
    fc.participant_1_total, fc.participant_2_total, fc.participant_1_percentage,
    fc.participant_2_percentage, fc.max_percentage, fc.region_id, fc.year, fc.month,
    collusion.distinct_winner_count AS collusion_distinct_winner_count,
    collusion.winner_switch_count AS collusion_winner_switch_count,
    collusion.distinct_customer_count AS collusion_distinct_customer_count,
    collusion.single_customer AS collusion_single_customer,
    collusion.market_enstru_family AS collusion_market_enstru_family,
    collusion.market_tender_count AS collusion_market_tender_count,
    collusion.market_supplier_count AS collusion_market_supplier_count
FROM partnerships.joint_bidders_2_active fc
LEFT JOIN partnerships.joint_bidders_collusion_active collusion
  ON collusion.participant_count = 2
 AND collusion.participant_bin_1 = fc.participant_bin_1
 AND collusion.participant_bin_2 = fc.participant_bin_2
 AND collusion.participant_bin_3 = ''
WHERE (sqlc.arg('after_id')::bigint = 0 OR
        COALESCE(fc.max_percentage, '-Infinity'::numeric) < (SELECT max_percentage FROM cursor) OR
        (COALESCE(fc.max_percentage, '-Infinity'::numeric) = (SELECT max_percentage FROM cursor) AND fc.id > (SELECT id FROM cursor)))
    AND fc.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR fc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR fc.month = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR fc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (sqlc.arg('participant_count')::int = 0 OR sqlc.arg('participant_count')::int = 2)
    AND (sqlc.arg('minimum_joint_tender_count')::int = 0 OR fc.joint_tender_count >= sqlc.arg('minimum_joint_tender_count')::int)
    AND (COALESCE(cardinality(sqlc.arg('filter_bins')::text[]), 0) = 0 OR NOT EXISTS (SELECT 1 FROM unnest(sqlc.arg('filter_bins')::text[]) requested(bin) WHERE requested.bin <> ALL(ARRAY[fc.participant_bin_1, fc.participant_bin_2])))
    AND (sqlc.narg('customer_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%' OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2]) AND c.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2]) AND c.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR fc.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL OR CAST(fc.id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1 AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[])
    ))
ORDER BY fc.max_percentage DESC NULLS LAST, fc.id ASC
LIMIT sqlc.arg('limit_count');

-- name: ListJointBiddersTriplesExportBatch :many
WITH cursor AS (
    SELECT COALESCE(max_percentage, '-Infinity'::numeric) AS max_percentage, id
    FROM partnerships.joint_bidders_3_active
    WHERE id = sqlc.arg('after_id')
)
SELECT
    fc.id, fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3,
    fc.joint_tender_count, fc.participant_1_total, fc.participant_2_total,
    fc.participant_3_total, fc.participant_1_percentage, fc.participant_2_percentage,
    fc.participant_3_percentage, fc.max_percentage, fc.region_id, fc.year, fc.month,
    collusion.distinct_winner_count AS collusion_distinct_winner_count,
    collusion.winner_switch_count AS collusion_winner_switch_count,
    collusion.distinct_customer_count AS collusion_distinct_customer_count,
    collusion.single_customer AS collusion_single_customer,
    collusion.market_enstru_family AS collusion_market_enstru_family,
    collusion.market_tender_count AS collusion_market_tender_count,
    collusion.market_supplier_count AS collusion_market_supplier_count
FROM partnerships.joint_bidders_3_active fc
LEFT JOIN partnerships.joint_bidders_collusion_active collusion
  ON collusion.participant_count = 3
 AND collusion.participant_bin_1 = fc.participant_bin_1
 AND collusion.participant_bin_2 = fc.participant_bin_2
 AND collusion.participant_bin_3 = fc.participant_bin_3
WHERE (sqlc.arg('after_id')::bigint = 0 OR
        COALESCE(fc.max_percentage, '-Infinity'::numeric) < (SELECT max_percentage FROM cursor) OR
        (COALESCE(fc.max_percentage, '-Infinity'::numeric) = (SELECT max_percentage FROM cursor) AND fc.id > (SELECT id FROM cursor)))
    AND fc.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR fc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR fc.month = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR fc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (sqlc.arg('participant_count')::int = 0 OR sqlc.arg('participant_count')::int = 3)
    AND (sqlc.arg('minimum_joint_tender_count')::int = 0 OR fc.joint_tender_count >= sqlc.arg('minimum_joint_tender_count')::int)
    AND (COALESCE(cardinality(sqlc.arg('filter_bins')::text[]), 0) = 0 OR NOT EXISTS (SELECT 1 FROM unnest(sqlc.arg('filter_bins')::text[]) requested(bin) WHERE requested.bin <> ALL(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3])))
    AND (sqlc.narg('customer_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%' OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('customer_search') || '%' OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3]) AND c.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('supplier_search') || '%' OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ANY(ARRAY[fc.participant_bin_1, fc.participant_bin_2, fc.participant_bin_3]) AND c.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR fc.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL OR CAST(fc.id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_3)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM tender_participants tp INNER JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE tp.supplier_bin = fc.participant_bin_1
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_2)
            AND EXISTS (SELECT 1 FROM tender_participants peer WHERE peer.trd_buy_id = tp.trd_buy_id AND peer.supplier_bin = fc.participant_bin_3)
            AND c.fin_year = fc.year AND EXTRACT(MONTH FROM c.crdate)::int = fc.month
            AND c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[])
    ))
ORDER BY fc.max_percentage DESC NULLS LAST, fc.id ASC
LIMIT sqlc.arg('limit_count');
