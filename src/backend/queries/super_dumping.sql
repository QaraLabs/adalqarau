-- name: GetAvailableYearsSuperDumping :many
SELECT DISTINCT year
FROM indicators.super_dumping
WHERE hidden = false
ORDER BY year DESC;

-- name: GetAvailableTradeMethodsSuperDumping :many
SELECT DISTINCT fakt_trade_name
FROM indicators.super_dumping
WHERE hidden = false AND fakt_trade_name <> ''
ORDER BY fakt_trade_name;

-- name: GetDumpingContracts :many
SELECT
    dc.id,
    dc.dumping_percentage,
    dc.total_planned_sum,
    dc.total_contract_sum,
    dc.fakt_trade_name,
    dc.customer_bin,
    dc.supplier_bin,
    dc.region_id,
    dc.year,
    COALESCE(dc.last_contract_date::text, '')::text AS last_contract_date
FROM indicators.super_dumping dc
WHERE dc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR dc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM dc.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR dc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR dc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR dc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR dc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = dc.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR dc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = dc.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR dc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(dc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (SELECT 1 FROM contracts c WHERE c.id = dc.id AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')))
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'dumping_percentage' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.dumping_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'dumping_percentage' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.dumping_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_planned_sum' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.total_planned_sum END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_planned_sum' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.total_planned_sum END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_contract_sum' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.total_contract_sum END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_contract_sum' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.total_contract_sum END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.year END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.year END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.region_id END DESC NULLS LAST,
    dc.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetDumpingContractsAll :many
SELECT
    dc.id,
    dc.dumping_percentage,
    dc.total_planned_sum,
    dc.total_contract_sum,
    dc.fakt_trade_name,
    dc.customer_bin,
    dc.supplier_bin,
    dc.region_id,
    dc.year,
    COALESCE(dc.last_contract_date::text, '')::text AS last_contract_date
FROM indicators.super_dumping dc
WHERE dc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR dc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM dc.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR dc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR dc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR dc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR dc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = dc.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR dc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = dc.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR dc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(dc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (SELECT 1 FROM contracts c WHERE c.id = dc.id AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')))
ORDER BY dc.id ASC;

-- name: ListDumpingContractsExportBatch :many
SELECT
    dc.id,
    dc.dumping_percentage,
    dc.total_planned_sum,
    dc.total_contract_sum,
    dc.fakt_trade_name,
    dc.customer_bin,
    dc.supplier_bin,
    dc.region_id,
    dc.year,
    COALESCE(dc.last_contract_date::text, '')::text AS last_contract_date
FROM indicators.super_dumping dc
WHERE dc.id > sqlc.arg('after_id')
    AND dc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR dc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM dc.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR dc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR dc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR dc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR dc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = dc.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR dc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = dc.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR dc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(dc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (SELECT 1 FROM contracts c WHERE c.id = dc.id AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')))
ORDER BY dc.id ASC
LIMIT sqlc.arg('limit_count');

-- name: CountDumpingContracts :one
SELECT COUNT(*)
FROM indicators.super_dumping dc
WHERE dc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR dc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM dc.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR dc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR dc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR dc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR dc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = dc.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR dc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = dc.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR dc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(dc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (SELECT 1 FROM contracts c WHERE c.id = dc.id AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search') OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')));

-- name: ProcessDumpingContracts :one
WITH valid_contracts_base (
    id,
    calculated_dumping_percentage,
    total_planned,
    contract_sum,
    last_contract_date,
    fakt_trade_name,
    customer_bin,
    supplier_bin,
    region_id,
    fin_year
) AS (
    SELECT
        c.id,
        (((SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) - c.contract_sum) * 100.0)
            / (SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) AS calculated_dumping_percentage,
        (SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) AS total_planned,
        c.contract_sum,
        c.crdate::date AS last_contract_date,
        c.fakt_trade_name,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year
    FROM contracts c
    WHERE c.id = c.root_id
        AND (c.contract_sum >= sqlc.arg('sum_threshold') OR c.fakt_sum >= sqlc.arg('sum_threshold'))
        AND c.contract_sum > 0
        AND (SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) > c.contract_sum
        AND (((SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) - c.contract_sum) * 100.0)
            / (SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) >= sqlc.arg('percentage_threshold')::numeric
),
valid_contracts AS (
    SELECT
        id,
        calculated_dumping_percentage AS dumping_percentage,
        total_planned,
        contract_sum,
        last_contract_date,
        fakt_trade_name,
        customer_bin,
        supplier_bin,
        region_id,
        fin_year
    FROM valid_contracts_base
),
hidden AS (
    UPDATE indicators.super_dumping dc
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (SELECT 1 FROM valid_contracts vc WHERE vc.id = dc.id)
    RETURNING dc.id
),
unhidden AS (
    UPDATE indicators.super_dumping dc
    SET hidden = false
    WHERE hidden = true
        AND EXISTS (SELECT 1 FROM valid_contracts vc WHERE vc.id = dc.id)
    RETURNING dc.id
),
inserted AS (
    INSERT INTO indicators.super_dumping (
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
