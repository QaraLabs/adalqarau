-- name: ListPartnershipIntensityYears :many
SELECT DISTINCT year
FROM partnerships.partnership_intensity_years
WHERE hidden = false
ORDER BY year DESC;

-- name: ListPartnershipIntensities :many
SELECT
    csp.id,
    csp.customer_bin,
    csp.supplier_bin,
    COALESCE(csp.count, 0)::int AS count,
    COALESCE(csp.customer_percentage, 0)::double precision AS customer_percentage,
    COALESCE(csp.supplier_percentage, 0)::double precision AS supplier_percentage,
    csp.year,
    csp.region_id
FROM partnerships.partnership_intensity_years csp
WHERE csp.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR csp.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR csp.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR csp.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = csp.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR csp.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = csp.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR csp.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL
        OR CAST(csp.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%')
ORDER BY
    CASE WHEN sqlc.arg('sort_field')::text = 'missing_bins' AND sqlc.arg('sort_asc')::bool IS TRUE
        THEN CASE WHEN csp.customer_bin IS NULL OR TRIM(csp.customer_bin) = ''
            OR csp.supplier_bin IS NULL OR TRIM(csp.supplier_bin) = '' THEN 1 ELSE 0 END
    END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.id END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_bin' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_bin' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_bin' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_bin' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'count' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.count END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'count' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_percentage' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.customer_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_percentage' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.customer_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_percentage' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.supplier_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_percentage' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.supplier_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'year' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.year END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'year' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.year END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'region_id' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'region_id' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.region_id END DESC NULLS LAST,
    csp.customer_percentage DESC,
    csp.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListPartnershipIntensitiesDefault :many
SELECT
    csp.id,
    csp.customer_bin,
    csp.supplier_bin,
    COALESCE(csp.count, 0)::int AS count,
    COALESCE(csp.customer_percentage, 0)::double precision AS customer_percentage,
    COALESCE(csp.supplier_percentage, 0)::double precision AS supplier_percentage,
    csp.year,
    csp.region_id
FROM partnerships.partnership_intensity_years csp
WHERE csp.hidden = false
    AND csp.year = sqlc.arg('year_id')::int
ORDER BY csp.customer_percentage DESC, csp.id
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListPartnershipIntensitiesAll :many
SELECT
    csp.id,
    csp.customer_bin,
    csp.supplier_bin,
    COALESCE(csp.count, 0)::int AS count,
    COALESCE(csp.customer_percentage, 0)::double precision AS customer_percentage,
    COALESCE(csp.supplier_percentage, 0)::double precision AS supplier_percentage,
    csp.year,
    csp.region_id
FROM partnerships.partnership_intensity_years csp
WHERE csp.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR csp.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR csp.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR csp.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = csp.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR csp.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = csp.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR csp.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL
        OR CAST(csp.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%')
ORDER BY
    CASE WHEN sqlc.arg('sort_field')::text = 'missing_bins' AND sqlc.arg('sort_asc')::bool IS TRUE
        THEN CASE WHEN csp.customer_bin IS NULL OR TRIM(csp.customer_bin) = ''
            OR csp.supplier_bin IS NULL OR TRIM(csp.supplier_bin) = '' THEN 1 ELSE 0 END
    END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.id END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_bin' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_bin' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_bin' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_bin' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'count' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.count END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'count' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_percentage' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.customer_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_percentage' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.customer_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_percentage' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.supplier_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_percentage' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.supplier_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'year' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.year END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'year' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.year END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'region_id' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'region_id' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.region_id END DESC NULLS LAST,
    csp.customer_percentage DESC,
    csp.id ASC;

-- name: ListPartnershipIntensitiesExportBatch :many
SELECT
    csp.id,
    csp.customer_bin,
    csp.supplier_bin,
    COALESCE(csp.count, 0)::int AS count,
    COALESCE(csp.customer_percentage, 0)::double precision AS customer_percentage,
    COALESCE(csp.supplier_percentage, 0)::double precision AS supplier_percentage,
    csp.year,
    csp.region_id
FROM partnerships.partnership_intensity_years csp
WHERE csp.id > sqlc.arg('after_id')
    AND csp.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR csp.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR csp.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR csp.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = csp.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR csp.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = csp.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR csp.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL
        OR CAST(csp.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%')
ORDER BY csp.id ASC
LIMIT sqlc.arg('limit_count');

-- name: CountPartnershipIntensities :one
SELECT COUNT(*)
FROM partnerships.partnership_intensity_years csp
WHERE csp.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR csp.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR csp.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR csp.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = csp.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR csp.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = csp.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR csp.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL
        OR CAST(csp.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%');

-- name: ListPartnershipContracts :many
SELECT
    id,
    contract_sum,
    fakt_sum,
    root_id,
    parent_id,
    customer_bin,
    supplier_bin,
    COALESCE(crdate::text, '')::text AS crdate,
    COALESCE(last_update_date::text, '')::text AS last_update_date,
    fin_year,
    fakt_trade_name
FROM contracts
WHERE customer_bin = sqlc.arg('customer_bin')::text
    AND supplier_bin = sqlc.arg('supplier_bin')::text
    AND id = root_id
    AND parent_id = 0
    AND fin_year = sqlc.arg('year')::int
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR region_id = ANY(sqlc.arg('region_ids')::int[]))
ORDER BY crdate DESC NULLS LAST, id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountPartnershipContracts :one
SELECT COUNT(*)
FROM contracts
WHERE customer_bin = sqlc.arg('customer_bin')::text
    AND supplier_bin = sqlc.arg('supplier_bin')::text
    AND id = root_id
    AND parent_id = 0
    AND fin_year = sqlc.arg('year')::int
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR region_id = ANY(sqlc.arg('region_ids')::int[]));

-- name: ProcessPartnershipIntensityBasePairsByYear :exec
INSERT INTO partnerships.partnership_intensity_years (
    customer_bin, supplier_bin, count, supplier_percentage, customer_percentage, hidden, region_id, year
)
SELECT
    customer_bin,
    supplier_bin,
    COUNT(*),
    0,
    0,
    false,
    MODE() WITHIN GROUP (ORDER BY region_id),
    fin_year
FROM contracts
WHERE id = root_id
    AND parent_id = 0
    AND ref_contract_year_type_id = 1
    AND ref_contract_type_id = 1
    AND customer_bin IS NOT NULL
    AND supplier_bin IS NOT NULL
    AND fin_year >= 2016
GROUP BY customer_bin, supplier_bin, fin_year
ON CONFLICT (customer_bin, supplier_bin, year) DO UPDATE SET
    count = EXCLUDED.count,
    region_id = EXCLUDED.region_id;

-- name: UpdatePartnershipIntensitySupplierPercentageByYear :exec
WITH supplier_totals AS (
    SELECT supplier_bin, year, SUM(count) AS total
    FROM partnerships.partnership_intensity_years
    WHERE year > 0
    GROUP BY supplier_bin, year
)
UPDATE partnerships.partnership_intensity_years csp
SET supplier_percentage = csp.count * 1.0 / st.total
FROM supplier_totals st
WHERE csp.supplier_bin = st.supplier_bin
    AND csp.year = st.year
    AND csp.year > 0;

-- name: UpdatePartnershipIntensityCustomerPercentageByYear :exec
WITH customer_totals AS (
    SELECT customer_bin, year, SUM(count) AS total
    FROM partnerships.partnership_intensity_years
    WHERE year > 0
    GROUP BY customer_bin, year
)
UPDATE partnerships.partnership_intensity_years csp
SET customer_percentage = csp.count * 1.0 / ct.total
FROM customer_totals ct
WHERE csp.customer_bin = ct.customer_bin
    AND csp.year = ct.year
    AND csp.year > 0;

-- name: UpdatePartnershipIntensityHiddenByYear :exec
UPDATE partnerships.partnership_intensity_years
SET hidden = (
    count < sqlc.arg('min_count')::integer
    OR (supplier_percentage < sqlc.arg('threshold') AND customer_percentage < sqlc.arg('threshold'))
)
WHERE year > 0;
