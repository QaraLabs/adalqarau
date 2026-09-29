-- name: GetAvailableYearsAcceleratedPayments :many
SELECT DISTINCT year
FROM indicators.accelerated_payments
WHERE hidden = false
ORDER BY year DESC;

-- name: GetAvailableTradeMethodsAcceleratedPayments :many
SELECT DISTINCT fakt_trade_name
FROM indicators.accelerated_payments
WHERE hidden = false AND fakt_trade_name <> ''
ORDER BY fakt_trade_name;

-- name: GetProblematicContracts :many
SELECT
    pc.id,
    pc.contract_number_sys,
    pc.crdate::text,
    pc.pay_date::text,
    pc.pay_sum,
    COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types,
    pc.customer_bin,
    pc.supplier_bin,
    pc.fakt_trade_name,
    pc.region_id,
    pc.year,
    COALESCE(c.crdate::text, '')::text AS last_contract_date
FROM indicators.accelerated_payments pc
LEFT JOIN contracts c ON pc.id = c.id
WHERE pc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR pc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM pc.pay_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR pc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR pc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR pc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR pc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = pc.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR pc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = pc.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR pc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(pc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM contracts c WHERE c.id = pc.id
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
                OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'contract_number_sys' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.contract_number_sys END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'contract_number_sys' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.contract_number_sys END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'crdate' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.crdate END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'crdate' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.crdate END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'pay_date' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.pay_date END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'pay_date' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.pay_date END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'pay_sum' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.pay_sum END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'pay_sum' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.pay_sum END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.year END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.year END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.region_id END DESC NULLS LAST,
    pc.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetProblematicContractsDefault :many
WITH paged_ids AS MATERIALIZED (
    SELECT pc.id
    FROM indicators.accelerated_payments pc
    WHERE pc.hidden = false
        AND pc.year = sqlc.arg('year_id')::int
    ORDER BY pc.id
    LIMIT sqlc.arg('limit_count')
    OFFSET sqlc.arg('offset_count')
)
SELECT
    pc.id,
    pc.contract_number_sys,
    pc.crdate::text,
    pc.pay_date::text,
    pc.pay_sum,
    COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types,
    pc.customer_bin,
    pc.supplier_bin,
    pc.fakt_trade_name,
    pc.region_id,
    pc.year,
    COALESCE(c.crdate::text, '')::text AS last_contract_date
FROM paged_ids page
INNER JOIN indicators.accelerated_payments pc ON pc.id = page.id
LEFT JOIN contracts c ON c.id = pc.id
ORDER BY pc.id;

-- name: GetProblematicContractsAll :many
SELECT
    pc.id,
    pc.contract_number_sys,
    pc.crdate::text,
    pc.pay_date::text,
    pc.pay_sum,
    COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types,
    pc.customer_bin,
    pc.supplier_bin,
    pc.fakt_trade_name,
    pc.region_id,
    pc.year,
    COALESCE(c.crdate::text, '')::text AS last_contract_date
FROM indicators.accelerated_payments pc
LEFT JOIN contracts c ON pc.id = c.id
WHERE pc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR pc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM pc.pay_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR pc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR pc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR pc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR pc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = pc.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR pc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = pc.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR pc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(pc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM contracts c WHERE c.id = pc.id
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
                OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
ORDER BY pc.id ASC;

-- name: ListProblematicContractsExportBatch :many
SELECT
    pc.id,
    pc.contract_number_sys,
    pc.crdate::text,
    pc.pay_date::text,
    pc.pay_sum,
    COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types,
    pc.customer_bin,
    pc.supplier_bin,
    pc.fakt_trade_name,
    pc.region_id,
    pc.year,
    COALESCE(c.crdate::text, '')::text AS last_contract_date
FROM indicators.accelerated_payments pc
LEFT JOIN contracts c ON pc.id = c.id
WHERE pc.id > sqlc.arg('after_id')
    AND pc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR pc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM pc.pay_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR pc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR pc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR pc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR pc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = pc.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR pc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = pc.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR pc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(pc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM contracts c WHERE c.id = pc.id
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
                OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
ORDER BY pc.id ASC
LIMIT sqlc.arg('limit_count');

-- name: CountProblematicContracts :one
SELECT COUNT(*)
FROM indicators.accelerated_payments pc
WHERE pc.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR pc.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM pc.pay_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR pc.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR pc.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR pc.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR pc.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = pc.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR pc.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = pc.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR pc.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(pc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM contracts c WHERE c.id = pc.id
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
                OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ));

-- name: ProcessProblematicContracts :one
WITH valid_contracts AS (
    SELECT
        c.id,
        c.contract_number_sys,
        COALESCE(c.sign_date, c.crdate) AS crdate,
        cp.pay_date,
        cp.pay_sum,
        COALESCE(array_agg(a.type_act::text) FILTER (WHERE a.type_act IS NOT NULL), ARRAY[]::text[]) AS act_types,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year,
        c.fakt_trade_name
    FROM contracts c
    INNER JOIN LATERAL (
        SELECT cp.pay_date, cp.pay_sum
        FROM contract_payments cp
        WHERE cp.contract_id = c.id
            AND cp.pay_sum > 0
            AND cp.pay_date >= COALESCE(c.sign_date, c.crdate)
            AND cp.pay_date < COALESCE(c.sign_date, c.crdate)
                + make_interval(days => sqlc.arg('payment_days')::int)
        ORDER BY cp.pay_date ASC
        LIMIT 1
    ) cp ON TRUE
    LEFT JOIN acts a ON a.contract_id = c.id AND a.is_deleted = 0
    WHERE c.ref_contract_status_id = sqlc.arg('contract_status_id')::int
        AND c.deleted = 0
        AND c.ref_contract_year_type_id = sqlc.arg('contract_year_type_id')::int
        AND c.ref_contract_type_id = sqlc.arg('contract_type_id')::int
        AND c.organizer = false
        AND c.ref_subject_type_id IN (
            sqlc.arg('subject_type_customer')::int,
            sqlc.arg('subject_type_supplier')::int
        )
        AND (c.contract_sum >= sqlc.arg('sum_threshold') OR c.fakt_sum >= sqlc.arg('sum_threshold'))
    GROUP BY c.id, c.contract_number_sys, c.crdate, cp.pay_date, cp.pay_sum
),
deleted AS (
    DELETE FROM indicators.accelerated_payments pc
    WHERE NOT EXISTS (
        SELECT 1 FROM valid_contracts vc
        WHERE vc.contract_number_sys = pc.contract_number_sys
    )
    RETURNING pc.id
),
inserted AS (
    INSERT INTO indicators.accelerated_payments (
        id, contract_number_sys, crdate, pay_date, act_types, pay_sum,
        customer_bin, supplier_bin, year, region_id, fakt_trade_name
    )
    SELECT
        id, contract_number_sys, crdate, pay_date, act_types, pay_sum,
        customer_bin, supplier_bin, fin_year, region_id, fakt_trade_name
    FROM valid_contracts
    ON CONFLICT (contract_number_sys) DO UPDATE SET
        id = EXCLUDED.id,
        crdate = EXCLUDED.crdate,
        pay_date = EXCLUDED.pay_date,
        act_types = EXCLUDED.act_types,
        pay_sum = EXCLUDED.pay_sum,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        year = EXCLUDED.year,
        region_id = EXCLUDED.region_id,
        fakt_trade_name = EXCLUDED.fakt_trade_name
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM deleted)::bigint AS deleted_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;
