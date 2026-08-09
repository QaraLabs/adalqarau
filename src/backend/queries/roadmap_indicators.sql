-- name: ProcessDirectAwardConcentration :one
WITH plan_items AS MATERIALIZED (
    SELECT
        c.id AS contract_id,
        c.customer_bin,
        c.supplier_bin,
        c.fin_year,
        LEFT(TRIM(cp.ref_enstru_code), 4) AS ref_enstru_prefix,
        COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) AS plan_amount,
        c.fakt_trade_name = ANY(sqlc.arg('direct_award_methods')::text[]) AS is_direct
    FROM contracts c
    INNER JOIN contract_plans cp ON cp.contract_id = c.id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND cp.ref_enstru_code IS NOT NULL
        AND TRIM(cp.ref_enstru_code) <> ''
        AND COALESCE(cp.is_deleted, 0) = 0
        AND COALESCE(cp.is_active, 1) <> 0
        AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) > 0
),
category_totals AS (
    SELECT
        customer_bin,
        fin_year,
        ref_enstru_prefix,
        SUM(plan_amount) AS category_total_amount,
        SUM(plan_amount) FILTER (WHERE is_direct) AS category_direct_amount,
        COUNT(DISTINCT contract_id) FILTER (WHERE is_direct)::integer AS direct_contract_count
    FROM plan_items
    GROUP BY customer_bin, fin_year, ref_enstru_prefix
),
supplier_totals AS (
    SELECT
        customer_bin,
        supplier_bin,
        fin_year,
        ref_enstru_prefix,
        SUM(plan_amount) AS direct_amount,
        COUNT(DISTINCT contract_id)::integer AS supplier_contract_count
    FROM plan_items
    WHERE is_direct
    GROUP BY customer_bin, supplier_bin, fin_year, ref_enstru_prefix
),
supplier_counts AS (
    SELECT customer_bin, fin_year, ref_enstru_prefix, COUNT(*)::integer AS supplier_count
    FROM supplier_totals
    WHERE supplier_bin <> ''
    GROUP BY customer_bin, fin_year, ref_enstru_prefix
),
valid AS (
    SELECT
        md5(CONCAT_WS('|', s.customer_bin, s.supplier_bin, s.fin_year, s.ref_enstru_prefix)) AS evidence_key,
        s.customer_bin,
        s.supplier_bin,
        s.ref_enstru_prefix,
        s.fin_year,
        s.direct_amount,
        c.category_direct_amount,
        c.category_total_amount,
        s.direct_amount / NULLIF(c.category_direct_amount, 0) AS supplier_share,
        c.category_direct_amount / NULLIF(c.category_total_amount, 0) AS strict_direct_share,
        s.supplier_contract_count,
        c.direct_contract_count,
        COALESCE(sc.supplier_count, 0) AS supplier_count
    FROM supplier_totals s
    INNER JOIN category_totals c
        ON c.customer_bin = s.customer_bin
        AND c.fin_year = s.fin_year
        AND c.ref_enstru_prefix = s.ref_enstru_prefix
    LEFT JOIN supplier_counts sc
        ON sc.customer_bin = s.customer_bin
        AND sc.fin_year = s.fin_year
        AND sc.ref_enstru_prefix = s.ref_enstru_prefix
    WHERE c.direct_contract_count >= 3
        AND c.category_direct_amount >= 10000000
        AND c.category_direct_amount / NULLIF(c.category_total_amount, 0) >= 0.7
        AND s.direct_amount / NULLIF(c.category_direct_amount, 0) >= 0.6
        AND NULLIF(s.supplier_bin, '') IS NOT NULL
),
evidence AS (
    SELECT
        v.evidence_key,
        ARRAY_AGG(DISTINCT p.contract_id ORDER BY p.contract_id) AS contract_ids,
        jsonb_build_object(
            'contract_ids', jsonb_agg(DISTINCT p.contract_id ORDER BY p.contract_id),
            'direct_amount', v.direct_amount,
            'category_direct_amount', v.category_direct_amount,
            'category_total_amount', v.category_total_amount,
            'supplier_share', v.supplier_share,
            'strict_direct_share', v.strict_direct_share
        ) AS value
    FROM valid v
    INNER JOIN plan_items p
        ON p.customer_bin = v.customer_bin
        AND p.supplier_bin = v.supplier_bin
        AND p.fin_year = v.fin_year
        AND p.ref_enstru_prefix = v.ref_enstru_prefix
        AND p.is_direct
    GROUP BY v.evidence_key, v.direct_amount, v.category_direct_amount,
        v.category_total_amount, v.supplier_share, v.strict_direct_share
),
hidden AS (
    UPDATE indicators.direct_award_concentration d
    SET hidden = true
    WHERE d.hidden = false
        AND NOT EXISTS (SELECT 1 FROM valid v WHERE v.evidence_key = d.evidence_key)
    RETURNING d.id
),
inserted AS (
    INSERT INTO indicators.direct_award_concentration (
        evidence_key, evidence, contract_ids, customer_bin, supplier_bin, ref_enstru_prefix,
        fin_year, direct_amount, category_direct_amount, category_total_amount,
        supplier_share, strict_direct_share, supplier_contract_count,
        direct_contract_count, supplier_count, hidden, calculated_at
    )
    SELECT
        v.evidence_key, COALESCE(e.value, '{}'::jsonb), COALESCE(e.contract_ids, '{}'::bigint[]),
        v.customer_bin, v.supplier_bin,
        v.ref_enstru_prefix, v.fin_year, v.direct_amount, v.category_direct_amount,
        v.category_total_amount, v.supplier_share, v.strict_direct_share,
        v.supplier_contract_count, v.direct_contract_count, v.supplier_count, false, NOW()
    FROM valid v
    LEFT JOIN evidence e ON e.evidence_key = v.evidence_key
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        contract_ids = EXCLUDED.contract_ids,
        direct_amount = EXCLUDED.direct_amount,
        category_direct_amount = EXCLUDED.category_direct_amount,
        category_total_amount = EXCLUDED.category_total_amount,
        supplier_share = EXCLUDED.supplier_share,
        strict_direct_share = EXCLUDED.strict_direct_share,
        supplier_contract_count = EXCLUDED.supplier_contract_count,
        direct_contract_count = EXCLUDED.direct_contract_count,
        supplier_count = EXCLUDED.supplier_count,
        hidden = false,
        calculated_at = EXCLUDED.calculated_at
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM valid)::bigint AS processed_count,
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: ProcessRepeatedNeeds :one
WITH plan_items AS MATERIALIZED (
    SELECT
        c.id AS contract_id,
        c.customer_bin,
        c.supplier_bin,
        c.fin_year,
        c.crdate,
        cp.ref_enstru_code,
        COALESCE(cp.ref_units_code, '') AS ref_units_code,
        LOWER(REGEXP_REPLACE(TRIM(CONCAT_WS(' ', cp.desc_ru, cp.extra_desc_ru)), '\s+', ' ', 'g')) AS normalized_description,
        ROUND(cp.count::numeric, 6) AS quantity,
        ROUND(COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0), 2) AS allocated_sum
    FROM contracts c
    INNER JOIN contract_plans cp ON cp.contract_id = c.id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.crdate IS NOT NULL
        AND COALESCE(cp.ref_enstru_code, '') <> ''
        AND COALESCE(cp.is_deleted, 0) = 0
        AND COALESCE(cp.is_active, 1) <> 0
        AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) > 0
        AND EXISTS (
            SELECT 1
            FROM contract_payments p
            WHERE p.contract_id = c.id
                AND p.pay_date IS NOT NULL
                AND p.pay_sum > 0
        )
),
distinct_items AS (
    SELECT
        customer_bin, supplier_bin, fin_year, crdate, contract_id,
        ref_enstru_code, ref_units_code, normalized_description, quantity, allocated_sum
    FROM plan_items
    WHERE normalized_description <> ''
    GROUP BY customer_bin, supplier_bin, fin_year, crdate, contract_id,
        ref_enstru_code, ref_units_code, normalized_description, quantity, allocated_sum
),
valid AS (
    SELECT
        md5(CONCAT_WS('|', a.contract_id, a.customer_bin, a.ref_enstru_code,
            a.ref_units_code, a.normalized_description, a.quantity, a.allocated_sum)) AS evidence_key,
        a.customer_bin,
        a.ref_enstru_code,
        a.ref_units_code,
        a.normalized_description,
        a.quantity,
        a.allocated_sum,
        a.fin_year,
        a.contract_id AS anchor_contract_id,
        a.crdate AS anchor_contract_date,
        COUNT(DISTINCT p.contract_id)::integer + 1 AS contract_count,
        COUNT(DISTINCT NULLIF(p.supplier_bin, ''))::integer
            + CASE
                WHEN NULLIF(a.supplier_bin, '') IS NOT NULL
                    AND NOT BOOL_OR(p.supplier_bin = a.supplier_bin)
                    THEN 1
                ELSE 0
            END AS supplier_count,
        ARRAY[a.contract_id] || ARRAY_AGG(DISTINCT p.contract_id ORDER BY p.contract_id)
            AS contract_ids,
        jsonb_build_object(
            'anchor_contract_id', a.contract_id,
            'contract_ids', jsonb_build_array(a.contract_id)
                || jsonb_agg(DISTINCT p.contract_id ORDER BY p.contract_id),
            'suppliers', jsonb_build_array(a.supplier_bin)
                || jsonb_agg(DISTINCT p.supplier_bin ORDER BY p.supplier_bin),
            'quantity', a.quantity,
            'allocated_sum', a.allocated_sum,
            'window_days', 90
        ) AS evidence
    FROM distinct_items a
    INNER JOIN distinct_items p
        ON p.customer_bin = a.customer_bin
        AND p.ref_enstru_code = a.ref_enstru_code
        AND p.ref_units_code = a.ref_units_code
        AND p.normalized_description = a.normalized_description
        AND p.quantity IS NOT DISTINCT FROM a.quantity
        AND p.allocated_sum = a.allocated_sum
        AND p.contract_id <> a.contract_id
        AND p.crdate >= a.crdate - INTERVAL '90 days'
        AND (p.crdate, p.contract_id) < (a.crdate, a.contract_id)
    GROUP BY a.customer_bin, a.ref_enstru_code, a.ref_units_code,
        a.normalized_description, a.quantity, a.allocated_sum, a.fin_year,
        a.contract_id, a.crdate, a.supplier_bin
),
hidden AS (
    UPDATE indicators.repeated_need d
    SET hidden = true
    WHERE d.hidden = false
        AND NOT EXISTS (SELECT 1 FROM valid v WHERE v.evidence_key = d.evidence_key)
    RETURNING d.id
),
inserted AS (
    INSERT INTO indicators.repeated_need (
        evidence_key, evidence, contract_ids, customer_bin, ref_enstru_code, ref_units_code,
        normalized_description, quantity, allocated_sum, year, anchor_contract_id,
        anchor_contract_date, contract_count, supplier_count, hidden, calculated_at
    )
    SELECT
        evidence_key, evidence, contract_ids, customer_bin, ref_enstru_code, ref_units_code,
        normalized_description, quantity, allocated_sum, fin_year, anchor_contract_id,
        anchor_contract_date, contract_count, supplier_count, false, NOW()
    FROM valid
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        contract_ids = EXCLUDED.contract_ids,
        quantity = EXCLUDED.quantity,
        allocated_sum = EXCLUDED.allocated_sum,
        contract_count = EXCLUDED.contract_count,
        supplier_count = EXCLUDED.supplier_count,
        hidden = false,
        calculated_at = EXCLUDED.calculated_at
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM valid)::bigint AS processed_count,
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: ProcessMultiSupplierFragmentation :one
WITH plan_items AS MATERIALIZED (
    SELECT
        cp.contract_id,
        cp.ref_enstru_code,
        NULLIF(TRIM(cp.desc_ru), '') AS ref_enstru_desc,
        NULLIF(TRIM(cp.extra_desc_ru), '') AS ref_enstru_extra_desc,
        LOWER(REGEXP_REPLACE(TRIM(CONCAT_WS(' ', cp.desc_ru, cp.extra_desc_ru)), '\s+', ' ', 'g')) AS normalized_description,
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
plan_totals AS (
    SELECT contract_id, SUM(plan_amount) AS total_plan_amount
    FROM plan_items
    GROUP BY contract_id
),
payments AS (
    SELECT contract_id, pay_date, pay_sum
    FROM contract_payments
    WHERE pay_date IS NOT NULL AND pay_sum > 0
),
base AS MATERIALIZED (
    SELECT
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        EXTRACT(YEAR FROM c.crdate)::integer AS year,
        c.fakt_trade_name,
        pi.ref_enstru_code,
        pi.ref_enstru_name,
        pi.ref_enstru_desc,
        pi.ref_enstru_extra_desc,
        pi.normalized_description,
        EXTRACT(MONTH FROM p.pay_date)::integer AS month,
        c.id AS contract_id,
        c.contract_number_sys,
        c.crdate,
        c.contract_sum,
        c.fakt_sum,
        p.pay_date::date AS pay_date,
        p.pay_sum * (pi.plan_amount / pt.total_plan_amount) AS amount
    FROM contracts c
    INNER JOIN payments p ON p.contract_id = c.id
    INNER JOIN plan_items pi ON pi.contract_id = c.id
    INNER JOIN plan_totals pt ON pt.contract_id = c.id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND c.fakt_trade_name = ANY(sqlc.arg('trade_names')::text[])
        AND (
            c.contract_sum BETWEEN sqlc.arg('min_sum') AND sqlc.arg('max_sum')
            OR c.fakt_sum BETWEEN sqlc.arg('min_sum') AND sqlc.arg('max_sum')
        )
        AND pt.total_plan_amount > 0
),
monthly AS (
    SELECT
        customer_bin, region_id, year, fakt_trade_name, ref_enstru_code,
        normalized_description, month, SUM(amount) AS month_sum
    FROM base
    WHERE month BETWEEN 1 AND 12
    GROUP BY customer_bin, region_id, year, fakt_trade_name, ref_enstru_code,
        normalized_description, month
),
monthly_ranges AS (
    SELECT
        customer_bin, region_id, year, fakt_trade_name, ref_enstru_code,
        normalized_description, month, month_sum,
        ((month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer + 1 AS month_start,
        LEAST(
            ((month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer
                + sqlc.arg('month_range')::integer,
            12
        ) AS month_end
    FROM monthly
),
aggregated AS (
    SELECT
        customer_bin, region_id, year, fakt_trade_name, ref_enstru_code,
        normalized_description, month_start, month_end,
        SUM(month_sum) AS total_sum,
        AVG(month_sum) AS avg_month_sum,
        COUNT(*)::integer AS months_count,
        jsonb_object_agg(month, month_sum ORDER BY month) AS month_sums
    FROM monthly_ranges
    GROUP BY customer_bin, region_id, year, fakt_trade_name, ref_enstru_code,
        normalized_description, month_start, month_end
),
contract_groups AS (
    SELECT
        customer_bin, region_id, year, fakt_trade_name, ref_enstru_code,
        normalized_description, month_start, month_end,
        COUNT(DISTINCT contract_id)::integer AS contract_count,
        COUNT(DISTINCT NULLIF(supplier_bin, ''))::integer AS supplier_count
    FROM (
        SELECT
            b.customer_bin, b.supplier_bin, b.region_id, b.year, b.fakt_trade_name,
            b.ref_enstru_code, b.normalized_description, b.contract_id, b.month,
            ((b.month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer + 1 AS month_start,
            LEAST(
                ((b.month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer
                    + sqlc.arg('month_range')::integer,
                12
            ) AS month_end
        FROM base b
        WHERE b.month BETWEEN 1 AND 12
    ) grouped
    GROUP BY customer_bin, region_id, year, fakt_trade_name, ref_enstru_code,
        normalized_description, month_start, month_end
),
contract_rows AS (
    SELECT
        b.customer_bin, b.region_id, b.year, b.fakt_trade_name, b.ref_enstru_code,
        b.normalized_description,
        ((b.month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer + 1 AS month_start,
        LEAST(
            ((b.month - 1) / sqlc.arg('month_range')::integer) * sqlc.arg('month_range')::integer
                + sqlc.arg('month_range')::integer,
            12
        ) AS month_end,
        b.contract_id,
        MAX(b.supplier_bin) AS supplier_bin,
        MAX(b.contract_number_sys) AS contract_number_sys,
        MAX(b.crdate) AS crdate,
        MAX(b.contract_sum) AS contract_sum,
        MAX(b.fakt_sum) AS fakt_sum,
        SUM(b.amount) AS pay_sum
    FROM base b
    WHERE b.month BETWEEN 1 AND 12
    GROUP BY b.customer_bin, b.region_id, b.year, b.fakt_trade_name, b.ref_enstru_code,
        b.normalized_description, month_start, month_end, b.contract_id
),
contract_evidence AS (
    SELECT
        b.customer_bin, b.region_id, b.year, b.fakt_trade_name, b.ref_enstru_code,
        b.normalized_description,
        b.month_start,
        b.month_end,
        ARRAY_AGG(b.contract_id ORDER BY b.contract_id) AS contract_ids,
        jsonb_agg(
            jsonb_build_object(
                'id', b.contract_id,
                'contract_number_sys', COALESCE(b.contract_number_sys, ''),
                'supplier_bin', b.supplier_bin,
                'contract_date', COALESCE(b.crdate::text, ''),
                'contract_sum', COALESCE(b.contract_sum, 0),
                'fakt_sum', COALESCE(b.fakt_sum, 0),
                'pay_sum', COALESCE(b.pay_sum, 0)
            )
            ORDER BY b.contract_id
        ) AS contracts
    FROM contract_rows b
    GROUP BY b.customer_bin, b.region_id, b.year, b.fakt_trade_name, b.ref_enstru_code,
        b.normalized_description, b.month_start, b.month_end
),
valid AS (
    SELECT
        md5(CONCAT_WS('|', a.customer_bin, a.region_id, a.year, a.fakt_trade_name,
            a.ref_enstru_code, a.normalized_description, a.month_start, a.month_end)) AS evidence_key,
        a.customer_bin, a.region_id, a.year, a.fakt_trade_name, a.ref_enstru_code,
        a.normalized_description, a.month_start, a.month_end, a.total_sum,
        a.avg_month_sum, a.months_count, a.month_sums,
        cg.contract_count, cg.supplier_count, ce.contract_ids, ce.contracts,
        en.ref_enstru_name, en.ref_enstru_desc, en.ref_enstru_extra_desc
    FROM aggregated a
    INNER JOIN contract_groups cg
        ON cg.customer_bin = a.customer_bin
        AND cg.region_id = a.region_id
        AND cg.year = a.year
        AND cg.fakt_trade_name = a.fakt_trade_name
        AND cg.ref_enstru_code = a.ref_enstru_code
        AND cg.normalized_description = a.normalized_description
        AND cg.month_start = a.month_start
        AND cg.month_end = a.month_end
    INNER JOIN contract_evidence ce
        ON ce.customer_bin = a.customer_bin
        AND ce.region_id = a.region_id
        AND ce.year = a.year
        AND ce.fakt_trade_name = a.fakt_trade_name
        AND ce.ref_enstru_code = a.ref_enstru_code
        AND ce.normalized_description = a.normalized_description
        AND ce.month_start = a.month_start
        AND ce.month_end = a.month_end
    LEFT JOIN LATERAL (
        SELECT DISTINCT ON (ref_enstru_code)
            ref_enstru_name, ref_enstru_desc, ref_enstru_extra_desc
        FROM plan_items
        WHERE ref_enstru_code = a.ref_enstru_code
            AND ref_enstru_name <> ''
        ORDER BY ref_enstru_code, LENGTH(ref_enstru_name) DESC
    ) en ON true
    WHERE a.total_sum >= sqlc.arg('min_sum')
        AND (cg.contract_count >= 3 OR cg.supplier_count >= 2)
),
hidden AS (
    UPDATE indicators.multi_supplier_fragmentation d
    SET hidden = true
    WHERE d.hidden = false
        AND NOT EXISTS (SELECT 1 FROM valid v WHERE v.evidence_key = d.evidence_key)
    RETURNING d.id
),
inserted AS (
    INSERT INTO indicators.multi_supplier_fragmentation (
        evidence_key, evidence, contract_ids, customer_bin, ref_enstru_code, ref_enstru_name,
        ref_enstru_desc, ref_enstru_extra_desc, normalized_description,
        fakt_trade_name, region_id, year, month_start, month_end, total_sum,
        avg_month_sum, months_count, contract_count, supplier_count, month_sums,
        hidden, calculated_at
    )
    SELECT
        v.evidence_key,
        jsonb_build_object('contracts', COALESCE(v.contracts, '[]'::jsonb), 'normalized_description', v.normalized_description),
        COALESCE(v.contract_ids, '{}'::bigint[]),
        v.customer_bin, v.ref_enstru_code, v.ref_enstru_name, v.ref_enstru_desc,
        v.ref_enstru_extra_desc, v.normalized_description, v.fakt_trade_name,
        v.region_id, v.year, v.month_start, v.month_end, v.total_sum, v.avg_month_sum,
        v.months_count, v.contract_count, v.supplier_count, v.month_sums, false, NOW()
    FROM valid v
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        contract_ids = EXCLUDED.contract_ids,
        ref_enstru_name = EXCLUDED.ref_enstru_name,
        ref_enstru_desc = EXCLUDED.ref_enstru_desc,
        ref_enstru_extra_desc = EXCLUDED.ref_enstru_extra_desc,
        total_sum = EXCLUDED.total_sum,
        avg_month_sum = EXCLUDED.avg_month_sum,
        months_count = EXCLUDED.months_count,
        contract_count = EXCLUDED.contract_count,
        supplier_count = EXCLUDED.supplier_count,
        month_sums = EXCLUDED.month_sums,
        hidden = false,
        calculated_at = EXCLUDED.calculated_at
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM valid)::bigint AS processed_count,
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: GetDirectAwardConcentrationLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.direct_award_concentration
WHERE hidden = false;

-- name: GetRepeatedNeedLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.repeated_need
WHERE hidden = false;

-- name: GetMultiSupplierFragmentationLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.multi_supplier_fragmentation
WHERE hidden = false;
