-- name: GetAvailableYearsMinimalDumping :many
SELECT DISTINCT year
FROM indicators.minimal_dumping
WHERE hidden = false
ORDER BY year DESC;

-- name: GetAvailableTradeMethodsMinimalDumping :many
SELECT DISTINCT fakt_trade_name
FROM indicators.minimal_dumping
WHERE hidden = false AND fakt_trade_name <> ''
ORDER BY fakt_trade_name;

-- name: GetMinimalDumpingContracts :many
SELECT
    mdc.id,
    mdc.dumping_percentage,
    mdc.total_planned_sum,
    mdc.total_contract_sum,
    mdc.fakt_trade_name,
    mdc.customer_bin,
    mdc.supplier_bin,
    mdc.region_id,
    mdc.year,
    mdc.created_at,
    COALESCE(mdc.last_contract_date::text, '')::text AS last_contract_date,
    COALESCE(customer.name_ru, '') AS customer_name,
    COALESCE(supplier.name_ru, '') AS supplier_name
FROM indicators.minimal_dumping mdc
LEFT JOIN company customer ON customer.bin = mdc.customer_bin
LEFT JOIN company supplier ON supplier.bin = mdc.supplier_bin
WHERE mdc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR mdc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM mdc.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR mdc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR mdc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR mdc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR mdc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR customer.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR mdc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR supplier.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR mdc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(mdc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (SELECT 1 FROM contracts c WHERE c.id = mdc.id AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')))
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'dumping_percentage' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.dumping_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'dumping_percentage' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.dumping_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_planned_sum' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.total_planned_sum END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_planned_sum' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.total_planned_sum END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_contract_sum' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.total_contract_sum END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_contract_sum' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.total_contract_sum END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.year END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.year END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.region_id END DESC NULLS LAST,
    mdc.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetMinimalDumpingContractsAll :many
SELECT
    mdc.id,
    mdc.dumping_percentage,
    mdc.total_planned_sum,
    mdc.total_contract_sum,
    mdc.fakt_trade_name,
    mdc.customer_bin,
    mdc.supplier_bin,
    mdc.region_id,
    mdc.year,
    mdc.created_at,
    COALESCE(mdc.last_contract_date::text, '')::text AS last_contract_date,
    COALESCE(customer.name_ru, '') AS customer_name,
    COALESCE(supplier.name_ru, '') AS supplier_name
FROM indicators.minimal_dumping mdc
LEFT JOIN company customer ON customer.bin = mdc.customer_bin
LEFT JOIN company supplier ON supplier.bin = mdc.supplier_bin
WHERE mdc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR mdc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM mdc.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR mdc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR mdc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR mdc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR mdc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR customer.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR mdc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR supplier.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR mdc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(mdc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (SELECT 1 FROM contracts c WHERE c.id = mdc.id AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')))
ORDER BY mdc.id ASC;

-- name: ListMinimalDumpingContractsExportBatch :many
SELECT
    mdc.id,
    mdc.dumping_percentage,
    mdc.total_planned_sum,
    mdc.total_contract_sum,
    mdc.fakt_trade_name,
    mdc.customer_bin,
    mdc.supplier_bin,
    mdc.region_id,
    mdc.year,
    mdc.created_at,
    COALESCE(mdc.last_contract_date::text, '')::text AS last_contract_date,
    COALESCE(customer.name_ru, '') AS customer_name,
    COALESCE(supplier.name_ru, '') AS supplier_name
FROM indicators.minimal_dumping mdc
LEFT JOIN company customer ON customer.bin = mdc.customer_bin
LEFT JOIN company supplier ON supplier.bin = mdc.supplier_bin
WHERE mdc.id > sqlc.arg('after_id')
    AND mdc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR mdc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM mdc.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR mdc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR mdc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR mdc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR mdc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR customer.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR mdc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR supplier.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR mdc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(mdc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (SELECT 1 FROM contracts c WHERE c.id = mdc.id AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')))
ORDER BY mdc.id ASC
LIMIT sqlc.arg('limit_count');

-- name: CountMinimalDumpingContracts :one
SELECT COUNT(*)
FROM indicators.minimal_dumping mdc
WHERE mdc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR mdc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM mdc.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR mdc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR mdc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR mdc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR mdc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = mdc.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR mdc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = mdc.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR mdc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(mdc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (SELECT 1 FROM contracts c WHERE c.id = mdc.id AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')));

-- name: ProcessMinimalDumpingContracts :one
WITH valid_contracts AS (
    SELECT
        c.id,
        ((p.total_planned - c.contract_sum) * 100.0) / p.total_planned AS dumping_percentage,
        p.total_planned,
        c.contract_sum,
        c.crdate::date AS last_contract_date,
        c.fakt_trade_name,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year
    FROM contracts c
    INNER JOIN LATERAL (
        SELECT SUM(amount) AS total_planned
        FROM contract_plans cp
        WHERE cp.contract_id = c.id AND cp.amount > 0
            AND COALESCE(cp.is_deleted, 0) = 0
            AND COALESCE(cp.is_active, 1) <> 0
    ) p ON p.total_planned IS NOT NULL
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.deleted = 0
        AND c.fakt_trade_name = ANY(sqlc.arg('competitive_trade_methods')::text[])
        AND (c.contract_sum >= sqlc.arg('sum_threshold') OR c.fakt_sum >= sqlc.arg('sum_threshold'))
        AND c.contract_sum > 0
        AND p.total_planned > c.contract_sum
        AND c.contract_sum >= (p.total_planned * (100.0 - sqlc.arg('percentage_threshold')::numeric) / 100.0)
        AND ((p.total_planned - c.contract_sum) * 100.0) / p.total_planned < sqlc.arg('percentage_threshold')::numeric
),
hidden AS (
    UPDATE indicators.minimal_dumping mdc
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (SELECT 1 FROM valid_contracts vc WHERE vc.id = mdc.id)
    RETURNING mdc.id
),
inserted AS (
    INSERT INTO indicators.minimal_dumping (
        id, dumping_percentage, total_planned_sum, total_contract_sum,
        last_contract_date, fakt_trade_name, customer_bin, supplier_bin, region_id, year, hidden
    )
    SELECT
        id, dumping_percentage, total_planned, contract_sum,
        last_contract_date, fakt_trade_name, customer_bin, supplier_bin, region_id, fin_year, false
    FROM valid_contracts
    ON CONFLICT (id) DO UPDATE SET
        dumping_percentage = EXCLUDED.dumping_percentage,
        total_planned_sum = EXCLUDED.total_planned_sum,
        total_contract_sum = EXCLUDED.total_contract_sum,
        last_contract_date = EXCLUDED.last_contract_date,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        region_id = EXCLUDED.region_id,
        year = EXCLUDED.year,
        hidden = false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;
