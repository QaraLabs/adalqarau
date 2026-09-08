-- name: GetAvailableYearsContractFragmentation :many
SELECT fin_year
FROM analytics_indicators_by_year
WHERE indicator = sqlc.arg('indicator')
    AND pending_count > 0
ORDER BY fin_year DESC;

-- name: GetContractFragmentations :many
SELECT
    cf.id,
    cf.customer_bin,
    cf.supplier_bin,
    cf.ref_enstru_code,
    cf.ref_enstru_name,
    cf.ref_enstru_desc,
    cf.ref_enstru_extra_desc,
    cf.fakt_trade_name,
    cf.region_id,
    cf.year,
    cf.month_start,
    cf.month_end,
    cf.total_sum,
    cf.avg_month_sum,
    cf.months_count,
    cf.contract_count,
    cf.month_sums
FROM indicators.contract_fragmentation cf
WHERE cf.hidden = false
    AND (sqlc.narg('exact_id')::bigint IS NULL OR cf.id = sqlc.narg('exact_id'))
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR cf.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM unnest(sqlc.arg('month_ids')::int[]) AS requested(month)
        WHERE requested.month BETWEEN cf.month_start AND cf.month_end
    ))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR cf.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR cf.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('tru_code')::text IS NULL
        OR cf.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cf.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (
            SELECT 1 FROM company co
            WHERE co.bin = cf.customer_bin
                AND (co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'
                    OR co.full_name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
        ))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cf.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (
            SELECT 1 FROM company co
            WHERE co.bin = cf.supplier_bin
                AND (co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'
                    OR co.full_name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
        ))
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cf.id AS TEXT) ILIKE sqlc.narg('id_search') || '%'
        OR EXISTS (
            SELECT 1
            FROM jsonb_array_elements(COALESCE(cf.contracts, '[]'::jsonb)) AS contract
            WHERE contract ->> 'id' ILIKE sqlc.narg('id_search') || '%'
        ))
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(cf.contracts, '[]'::jsonb)) AS contract
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = contract->>'id'
        WHERE CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
            OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%'
    ))
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_sum' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.total_sum END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_sum' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.total_sum END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'months_count' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.months_count END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'months_count' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.months_count END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'contract_count' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.contract_count END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'contract_count' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.contract_count END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.year END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.year END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.region_id END DESC NULLS LAST,
    cf.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetContractFragmentationsDefault :many
SELECT
    cf.id,
    cf.customer_bin,
    cf.supplier_bin,
    cf.ref_enstru_code,
    cf.ref_enstru_name,
    cf.ref_enstru_desc,
    cf.ref_enstru_extra_desc,
    cf.fakt_trade_name,
    cf.region_id,
    cf.year,
    cf.month_start,
    cf.month_end,
    cf.total_sum,
    cf.avg_month_sum,
    cf.months_count,
    cf.contract_count,
    cf.month_sums
FROM indicators.contract_fragmentation cf
WHERE cf.hidden = false
    AND cf.year = sqlc.arg('year_id')::int
ORDER BY cf.total_sum DESC, cf.id
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetContractFragmentationsAll :many
SELECT
    cf.id,
    cf.customer_bin,
    cf.supplier_bin,
    cf.ref_enstru_code,
    cf.ref_enstru_name,
    cf.ref_enstru_desc,
    cf.ref_enstru_extra_desc,
    cf.fakt_trade_name,
    cf.region_id,
    cf.year,
    cf.month_start,
    cf.month_end,
    cf.total_sum,
    cf.avg_month_sum,
    cf.months_count,
    cf.contract_count,
    cf.month_sums
FROM indicators.contract_fragmentation cf
WHERE cf.hidden = false
    AND (sqlc.narg('exact_id')::bigint IS NULL OR cf.id = sqlc.narg('exact_id'))
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR cf.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM unnest(sqlc.arg('month_ids')::int[]) AS requested(month)
        WHERE requested.month BETWEEN cf.month_start AND cf.month_end
    ))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR cf.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR cf.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('tru_code')::text IS NULL
        OR cf.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cf.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (
            SELECT 1 FROM company co
            WHERE co.bin = cf.customer_bin
                AND (co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'
                    OR co.full_name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
        ))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cf.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (
            SELECT 1 FROM company co
            WHERE co.bin = cf.supplier_bin
                AND (co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'
                    OR co.full_name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
        ))
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cf.id AS TEXT) ILIKE sqlc.narg('id_search') || '%'
        OR EXISTS (
            SELECT 1
            FROM jsonb_array_elements(COALESCE(cf.contracts, '[]'::jsonb)) AS contract
            WHERE contract ->> 'id' ILIKE sqlc.narg('id_search') || '%'
        ))
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(cf.contracts, '[]'::jsonb)) AS contract
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = contract->>'id'
        WHERE CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
            OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%'
    ))
ORDER BY cf.id ASC;

-- name: CountContractFragmentations :one
SELECT COUNT(*)
FROM indicators.contract_fragmentation cf
WHERE cf.hidden = false
    AND (sqlc.narg('exact_id')::bigint IS NULL OR cf.id = sqlc.narg('exact_id'))
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR cf.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM unnest(sqlc.arg('month_ids')::int[]) AS requested(month)
        WHERE requested.month BETWEEN cf.month_start AND cf.month_end
    ))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR cf.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR cf.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('tru_code')::text IS NULL
        OR cf.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cf.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (
            SELECT 1 FROM company co
            WHERE co.bin = cf.customer_bin
                AND (co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'
                    OR co.full_name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
        ))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cf.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (
            SELECT 1 FROM company co
            WHERE co.bin = cf.supplier_bin
                AND (co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'
                    OR co.full_name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
        ))
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cf.id AS TEXT) ILIKE sqlc.narg('id_search') || '%'
        OR EXISTS (
            SELECT 1
            FROM jsonb_array_elements(COALESCE(cf.contracts, '[]'::jsonb)) AS contract
            WHERE contract ->> 'id' ILIKE sqlc.narg('id_search') || '%'
        ))
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(cf.contracts, '[]'::jsonb)) AS contract
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = contract->>'id'
        WHERE CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
            OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%'
    ));

-- name: GetMaxContractID :one
SELECT COALESCE(MAX(id), 0)::bigint
FROM contracts;

-- name: ListContractFragmentationContracts :many
SELECT
    id,
    COALESCE(contracts, '[]'::jsonb) AS contracts
FROM indicators.contract_fragmentation
WHERE id = ANY(sqlc.arg('ids')::bigint[])
ORDER BY id;

-- name: ProcessContractFragmentations :one
WITH plan_items AS (
    SELECT
        cp.contract_id,
        cp.ref_enstru_code,
        NULLIF(TRIM(cp.desc_ru), '') AS ref_enstru_desc,
        NULLIF(TRIM(cp.extra_desc_ru), '') AS ref_enstru_extra_desc,
        CASE
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL
                AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL THEN TRIM(cp.desc_ru)
            WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL THEN TRIM(cp.extra_desc_ru)
            ELSE ''
        END AS ref_enstru_name,
        COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count, 0) AS plan_amount
    FROM contract_plans cp
    WHERE cp.ref_enstru_code IS NOT NULL
        AND TRIM(cp.ref_enstru_code) <> ''
        AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count, 0) > 0
),
enstru_names AS (
    SELECT DISTINCT ON (ref_enstru_code)
        ref_enstru_code,
        ref_enstru_name,
        ref_enstru_desc,
        ref_enstru_extra_desc
    FROM plan_items
    WHERE ref_enstru_name <> ''
    ORDER BY ref_enstru_code, LENGTH(ref_enstru_name) DESC
),
plan_totals AS (
    SELECT contract_id, SUM(plan_amount) AS total_plan_amount
    FROM plan_items
    GROUP BY contract_id
),
payments AS (
    SELECT contract_id, pay_date, pay_sum
    FROM contract_payments
    WHERE pay_date IS NOT NULL
        AND pay_sum > 0
),
base AS (
    SELECT
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        EXTRACT(YEAR FROM c.crdate)::INTEGER AS year,
        c.fakt_trade_name,
        pi.ref_enstru_code,
        EXTRACT(MONTH FROM p.pay_date)::INTEGER AS month,
        c.id AS contract_id,
        c.contract_number_sys,
        c.crdate,
        c.contract_sum,
        c.fakt_sum,
        p.pay_date::date AS pay_date,
        (p.pay_sum * (pi.plan_amount / pt.total_plan_amount)) AS amount
    FROM contracts c
    INNER JOIN payments p ON p.contract_id = c.id
    INNER JOIN plan_items pi ON pi.contract_id = c.id
    INNER JOIN plan_totals pt ON pt.contract_id = c.id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND (
            c.contract_sum BETWEEN sqlc.arg('min_sum') AND sqlc.arg('max_sum')
            OR c.fakt_sum BETWEEN sqlc.arg('min_sum') AND sqlc.arg('max_sum')
        )
        AND c.fakt_trade_name = ANY(sqlc.arg('trade_names')::text[])
        AND pt.total_plan_amount > 0
),
monthly AS (
    SELECT
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        month,
        SUM(amount) AS month_sum
    FROM base
    WHERE month BETWEEN 1 AND 12
    GROUP BY customer_bin, supplier_bin, region_id, year, fakt_trade_name, ref_enstru_code, month
),
monthly_ranges AS (
    SELECT
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        month,
        month_sum,
        ((month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer + 1
            AS month_start,
        LEAST(
            ((month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer
                + sqlc.arg('month_range')::integer,
            12
        ) AS month_end
    FROM monthly
),
aggregated AS (
    SELECT
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        month_start,
        month_end,
        SUM(month_sum) AS total_sum,
        AVG(month_sum) AS avg_month_sum,
        COUNT(*) AS months_count,
        jsonb_object_agg(month, month_sum ORDER BY month) AS month_sums
    FROM monthly_ranges
    GROUP BY customer_bin, supplier_bin, region_id, year, fakt_trade_name, ref_enstru_code, month_start, month_end
),
contract_counts AS (
    SELECT
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        ((month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer + 1
            AS month_start,
        LEAST(
            ((month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer
                + sqlc.arg('month_range')::integer,
            12
        ) AS month_end,
        COUNT(DISTINCT contract_id) AS contract_count
    FROM base
    WHERE month BETWEEN 1 AND 12
    GROUP BY customer_bin, supplier_bin, region_id, year, fakt_trade_name, ref_enstru_code, month_start, month_end
),
merged AS (
    SELECT
        ag.customer_bin,
        ag.supplier_bin,
        ag.region_id,
        ag.year,
        ag.fakt_trade_name,
        ag.ref_enstru_code,
        COALESCE(en.ref_enstru_name, '') AS ref_enstru_name,
        en.ref_enstru_desc,
        en.ref_enstru_extra_desc,
        ag.month_start,
        ag.month_end,
        ag.total_sum,
        ag.avg_month_sum,
        ag.months_count,
        cc.contract_count,
        ag.month_sums
    FROM aggregated ag
    INNER JOIN contract_counts cc
        ON ag.customer_bin = cc.customer_bin
        AND ag.supplier_bin = cc.supplier_bin
        AND ag.region_id = cc.region_id
        AND ag.year = cc.year
        AND ag.fakt_trade_name = cc.fakt_trade_name
        AND ag.ref_enstru_code = cc.ref_enstru_code
        AND ag.month_start = cc.month_start
        AND ag.month_end = cc.month_end
    LEFT JOIN enstru_names en ON en.ref_enstru_code = ag.ref_enstru_code
    WHERE cc.contract_count >= 2
),
contract_payments AS (
    SELECT
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        ((month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer + 1
            AS month_start,
        LEAST(
            ((month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer
                + sqlc.arg('month_range')::integer,
            12
        ) AS month_end,
        contract_id,
        MAX(contract_number_sys) AS contract_number_sys,
        MAX(crdate)::date AS contract_date,
        MAX(contract_sum) AS contract_sum,
        MAX(fakt_sum) AS fakt_sum,
        pay_date AS pay_date,
        SUM(amount) AS pay_sum
    FROM base
    WHERE month BETWEEN 1 AND 12
    GROUP BY
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        month_start,
        month_end,
        contract_id,
        pay_date
),
contract_agg AS (
    SELECT
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        month_start,
        month_end,
        contract_id,
        MAX(contract_number_sys) AS contract_number_sys,
        MAX(contract_date) AS contract_date,
        MAX(contract_sum) AS contract_sum,
        MAX(fakt_sum) AS fakt_sum,
        SUM(pay_sum) AS pay_sum,
        MAX(pay_date) AS pay_date,
        jsonb_agg(
            jsonb_build_object(
                'pay_date', pay_date::text,
                'pay_sum', pay_sum
            )
            ORDER BY pay_date
        ) AS payments
    FROM contract_payments
    GROUP BY
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        month_start,
        month_end,
        contract_id
),
contracts_json AS (
    SELECT
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        month_start,
        month_end,
        jsonb_agg(
            jsonb_build_object(
                'id', contract_id,
                'contract_number_sys', COALESCE(contract_number_sys, ''),
                'contract_date', COALESCE(contract_date::text, ''),
                'contract_sum', COALESCE(contract_sum, 0),
                'fakt_sum', COALESCE(fakt_sum, 0),
                'pay_sum', COALESCE(pay_sum, 0),
                'pay_date', COALESCE(pay_date::text, ''),
                'payments', COALESCE(payments, '[]'::jsonb)
            )
            ORDER BY contract_id
        ) AS contracts
    FROM contract_agg
    GROUP BY
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        month_start,
        month_end
),
hidden AS (
    UPDATE indicators.contract_fragmentation cf
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (
            SELECT 1 FROM merged m
            WHERE m.customer_bin = cf.customer_bin
                AND m.supplier_bin = cf.supplier_bin
                AND m.region_id = cf.region_id
                AND m.year = cf.year
                AND m.fakt_trade_name = cf.fakt_trade_name
                AND m.ref_enstru_code = cf.ref_enstru_code
                AND m.month_start = cf.month_start
                AND m.month_end = cf.month_end
        )
    RETURNING cf.id
),
unhidden AS (
    UPDATE indicators.contract_fragmentation cf
    SET hidden = false
    WHERE hidden = true
        AND EXISTS (
            SELECT 1 FROM merged m
            WHERE m.customer_bin = cf.customer_bin
                AND m.supplier_bin = cf.supplier_bin
                AND m.region_id = cf.region_id
                AND m.year = cf.year
                AND m.fakt_trade_name = cf.fakt_trade_name
                AND m.ref_enstru_code = cf.ref_enstru_code
                AND m.month_start = cf.month_start
                AND m.month_end = cf.month_end
        )
    RETURNING cf.id
),
inserted AS (
    INSERT INTO indicators.contract_fragmentation (
        customer_bin, supplier_bin, ref_enstru_code, ref_enstru_name,
        ref_enstru_desc, ref_enstru_extra_desc, fakt_trade_name,
        region_id, year, month_start, month_end,
        total_sum, avg_month_sum, months_count, contract_count,
        month_sums, contracts, calculated_at, hidden
    )
    SELECT
        m.customer_bin,
        m.supplier_bin,
        m.ref_enstru_code,
        m.ref_enstru_name,
        m.ref_enstru_desc,
        m.ref_enstru_extra_desc,
        m.fakt_trade_name,
        m.region_id,
        m.year,
        m.month_start,
        m.month_end,
        m.total_sum,
        m.avg_month_sum,
        m.months_count,
        m.contract_count,
        m.month_sums,
        COALESCE(cj.contracts, '[]'::jsonb),
        NOW(),
        false
    FROM merged m
    LEFT JOIN contracts_json cj
        ON cj.customer_bin = m.customer_bin
        AND cj.supplier_bin = m.supplier_bin
        AND cj.region_id = m.region_id
        AND cj.year = m.year
        AND cj.fakt_trade_name = m.fakt_trade_name
        AND cj.ref_enstru_code = m.ref_enstru_code
        AND cj.month_start = m.month_start
        AND cj.month_end = m.month_end
    ON CONFLICT (customer_bin, supplier_bin, ref_enstru_code, region_id, year, month_start, month_end, fakt_trade_name)
    DO UPDATE SET
        ref_enstru_name = EXCLUDED.ref_enstru_name,
        ref_enstru_desc = EXCLUDED.ref_enstru_desc,
        ref_enstru_extra_desc = EXCLUDED.ref_enstru_extra_desc,
        total_sum = EXCLUDED.total_sum,
        avg_month_sum = EXCLUDED.avg_month_sum,
        months_count = EXCLUDED.months_count,
        contract_count = EXCLUDED.contract_count,
        month_sums = EXCLUDED.month_sums,
        contracts = EXCLUDED.contracts,
        calculated_at = EXCLUDED.calculated_at,
        hidden = false
    WHERE
        indicators.contract_fragmentation.ref_enstru_name IS DISTINCT FROM EXCLUDED.ref_enstru_name OR
        indicators.contract_fragmentation.ref_enstru_desc IS DISTINCT FROM EXCLUDED.ref_enstru_desc OR
        indicators.contract_fragmentation.ref_enstru_extra_desc IS DISTINCT FROM EXCLUDED.ref_enstru_extra_desc OR
        indicators.contract_fragmentation.total_sum IS DISTINCT FROM EXCLUDED.total_sum OR
        indicators.contract_fragmentation.avg_month_sum IS DISTINCT FROM EXCLUDED.avg_month_sum OR
        indicators.contract_fragmentation.months_count IS DISTINCT FROM EXCLUDED.months_count OR
        indicators.contract_fragmentation.contract_count IS DISTINCT FROM EXCLUDED.contract_count OR
        indicators.contract_fragmentation.month_sums IS DISTINCT FROM EXCLUDED.month_sums OR
        indicators.contract_fragmentation.contracts IS DISTINCT FROM EXCLUDED.contracts OR
        indicators.contract_fragmentation.hidden IS DISTINCT FROM false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: ListContractFragmentationsExportBatch :many
SELECT
    cf.id, cf.customer_bin, cf.supplier_bin, cf.ref_enstru_code, cf.ref_enstru_name,
    cf.ref_enstru_desc, cf.ref_enstru_extra_desc, cf.fakt_trade_name, cf.region_id,
    cf.year, cf.month_start, cf.month_end, cf.total_sum, cf.avg_month_sum,
    cf.months_count, cf.contract_count, cf.month_sums
FROM indicators.contract_fragmentation cf
WHERE cf.id > sqlc.arg('after_id')
    AND cf.hidden = false
    AND (sqlc.narg('exact_id')::bigint IS NULL OR cf.id = sqlc.narg('exact_id'))
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR cf.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM unnest(sqlc.arg('month_ids')::int[]) AS requested(month)
        WHERE requested.month BETWEEN cf.month_start AND cf.month_end
    ))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR cf.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR cf.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('tru_code')::text IS NULL OR cf.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cf.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (
            SELECT 1 FROM company co
            WHERE co.bin = cf.customer_bin
                AND (co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'
                    OR co.full_name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
        ))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cf.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (
            SELECT 1 FROM company co
            WHERE co.bin = cf.supplier_bin
                AND (co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'
                    OR co.full_name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
        ))
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cf.id AS TEXT) ILIKE sqlc.narg('id_search') || '%'
        OR EXISTS (
            SELECT 1
            FROM jsonb_array_elements(COALESCE(cf.contracts, '[]'::jsonb)) AS contract
            WHERE contract ->> 'id' ILIKE sqlc.narg('id_search') || '%'
        ))
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(cf.contracts, '[]'::jsonb)) AS contract
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = contract->>'id'
        WHERE CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
            OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%'
    ))
ORDER BY cf.id ASC
LIMIT sqlc.arg('limit_count');
