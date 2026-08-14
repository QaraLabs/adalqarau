-- name: ProcessDirectAwardConcentration :one
WITH plan_items AS MATERIALIZED (
    SELECT
        c.id AS contract_id,
        c.customer_bin,
        c.supplier_bin,
        c.fin_year,
        c.fakt_trade_name,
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
    WHERE s.supplier_contract_count >= 3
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
            'ref_enstru_prefix', v.ref_enstru_prefix,
            'methods', jsonb_agg(DISTINCT p.fakt_trade_name ORDER BY p.fakt_trade_name),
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
    GROUP BY v.evidence_key, v.ref_enstru_prefix, v.direct_amount, v.category_direct_amount,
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
        c.region_id,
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
        customer_bin, supplier_bin, fin_year, region_id, crdate, contract_id,
        ref_enstru_code, ref_units_code, normalized_description, quantity, allocated_sum
    FROM plan_items
    WHERE normalized_description <> ''
    GROUP BY customer_bin, supplier_bin, fin_year, region_id, crdate, contract_id,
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
        a.region_id,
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
        ARRAY_REMOVE(ARRAY_REMOVE(
            ARRAY[a.supplier_bin] || ARRAY_AGG(DISTINCT p.supplier_bin ORDER BY p.supplier_bin),
            ''
        ), NULL) AS supplier_bins,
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
        AND p.fin_year = a.fin_year
        AND p.normalized_description = a.normalized_description
        AND p.quantity IS NOT DISTINCT FROM a.quantity
        AND p.allocated_sum = a.allocated_sum
        AND p.contract_id <> a.contract_id
        AND p.crdate >= a.crdate - INTERVAL '90 days'
        AND (p.crdate, p.contract_id) < (a.crdate, a.contract_id)
    GROUP BY a.customer_bin, a.ref_enstru_code, a.ref_units_code,
        a.normalized_description, a.quantity, a.allocated_sum, a.fin_year, a.region_id,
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
        evidence_key, evidence, contract_ids, supplier_bins, customer_bin, ref_enstru_code, ref_units_code,
        normalized_description, quantity, allocated_sum, year, region_id, anchor_contract_id,
        anchor_contract_date, contract_count, supplier_count, hidden, calculated_at
    )
    SELECT
        evidence_key, evidence, contract_ids, supplier_bins, customer_bin, ref_enstru_code, ref_units_code,
        normalized_description, quantity, allocated_sum, fin_year, region_id, anchor_contract_id,
        anchor_contract_date, contract_count, supplier_count, false, NOW()
    FROM valid
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        contract_ids = EXCLUDED.contract_ids,
        supplier_bins = EXCLUDED.supplier_bins,
        quantity = EXCLUDED.quantity,
        allocated_sum = EXCLUDED.allocated_sum,
        region_id = EXCLUDED.region_id,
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
WITH eligible_contracts AS MATERIALIZED (
    SELECT
        c.id, c.customer_bin, c.supplier_bin, c.region_id, c.fakt_trade_name,
        c.contract_number_sys, c.crdate, c.contract_sum, c.fakt_sum
    FROM contracts c
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND c.fakt_trade_name = ANY(sqlc.arg('trade_names')::text[])
        AND (
            c.contract_sum BETWEEN sqlc.arg('min_sum') AND sqlc.arg('max_sum')
            OR c.fakt_sum BETWEEN sqlc.arg('min_sum') AND sqlc.arg('max_sum')
        )
),
base AS MATERIALIZED (
    SELECT
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        EXTRACT(YEAR FROM c.crdate)::integer AS year,
        c.fakt_trade_name,
        cp.ref_enstru_code,
        COALESCE(cp.ref_units_code, '') AS ref_units_code,
        CASE
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL
                AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL THEN TRIM(cp.desc_ru)
            WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL THEN TRIM(cp.extra_desc_ru)
            ELSE ''
        END AS ref_enstru_name,
        NULLIF(TRIM(cp.desc_ru), '') AS ref_enstru_desc,
        NULLIF(TRIM(cp.extra_desc_ru), '') AS ref_enstru_extra_desc,
        LOWER(REGEXP_REPLACE(TRIM(CONCAT_WS(' ', cp.desc_ru, cp.extra_desc_ru)), '\s+', ' ', 'g')) AS normalized_description,
        c.id AS contract_id,
        c.contract_number_sys,
        c.crdate,
        c.contract_sum,
        c.fakt_sum,
        SUM(COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count, 0)) AS amount
    FROM eligible_contracts c
    INNER JOIN contract_plans cp ON cp.contract_id = c.id
    WHERE cp.ref_enstru_code IS NOT NULL
        AND TRIM(cp.ref_enstru_code) <> ''
        AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count, 0) > 0
    GROUP BY c.customer_bin, c.supplier_bin, c.region_id, c.crdate,
        c.fakt_trade_name, cp.ref_enstru_code, cp.ref_units_code, cp.desc_ru, cp.extra_desc_ru,
        c.id, c.contract_number_sys, c.contract_sum, c.fakt_sum
),
candidate_groups AS MATERIALIZED (
    SELECT
        customer_bin, region_id, fakt_trade_name, ref_enstru_code,
        ref_units_code, normalized_description
    FROM base
    GROUP BY customer_bin, region_id, fakt_trade_name, ref_enstru_code,
        ref_units_code, normalized_description
    HAVING COUNT(DISTINCT contract_id) >= 3
        OR COUNT(DISTINCT NULLIF(supplier_bin, '')) >= 2
),
anchor_windows AS MATERIALIZED (
    SELECT DISTINCT
        b.customer_bin,
        b.region_id,
        b.year,
        b.fakt_trade_name,
        b.ref_enstru_code,
        b.ref_units_code,
        b.normalized_description,
        b.crdate::date - INTERVAL '29 days' AS window_start,
        b.crdate::date AS window_end
    FROM base b
    INNER JOIN candidate_groups g USING (
        customer_bin, region_id, fakt_trade_name, ref_enstru_code,
        ref_units_code, normalized_description
    )
),
window_rows AS MATERIALIZED (
    SELECT
        anchor.customer_bin,
        anchor.region_id,
        anchor.year,
        anchor.fakt_trade_name,
        anchor.ref_enstru_code,
        anchor.ref_units_code,
        anchor.normalized_description,
        anchor.window_start,
        anchor.window_end,
        member.supplier_bin,
        member.ref_enstru_name,
        member.ref_enstru_desc,
        member.ref_enstru_extra_desc,
        member.contract_id,
        member.contract_number_sys,
        member.crdate,
        member.contract_sum,
        member.fakt_sum,
        member.amount
    FROM anchor_windows anchor
    INNER JOIN base member
        ON member.customer_bin = anchor.customer_bin
        AND member.region_id = anchor.region_id
        AND member.fakt_trade_name = anchor.fakt_trade_name
        AND member.ref_enstru_code = anchor.ref_enstru_code
        AND member.ref_units_code = anchor.ref_units_code
        AND member.normalized_description = anchor.normalized_description
        AND member.crdate >= anchor.window_start
        AND member.crdate < anchor.window_end + INTERVAL '1 day'
),
valid AS (
    SELECT
        md5(CONCAT_WS('|', customer_bin, region_id, year, fakt_trade_name,
            ref_enstru_code, ref_units_code, normalized_description, window_end)) AS evidence_key,
        customer_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        ref_units_code,
        normalized_description,
        EXTRACT(MONTH FROM window_start)::integer AS month_start,
        EXTRACT(MONTH FROM window_end)::integer AS month_end,
        SUM(amount) AS total_sum,
        AVG(amount) AS avg_month_sum,
        COUNT(DISTINCT DATE_TRUNC('month', crdate))::integer AS months_count,
        jsonb_build_object(
            'window_start', MIN(window_start)::date,
            'window_end', MAX(window_end)::date,
            'window_days', 30
        ) AS month_sums,
        COUNT(DISTINCT contract_id)::integer AS contract_count,
        COUNT(DISTINCT NULLIF(supplier_bin, ''))::integer AS supplier_count,
        ARRAY_AGG(DISTINCT contract_id ORDER BY contract_id) AS contract_ids,
        jsonb_agg(DISTINCT
            jsonb_build_object(
                'id', contract_id,
                'contract_number_sys', COALESCE(contract_number_sys, ''),
                'supplier_bin', supplier_bin,
                'contract_date', COALESCE(crdate::text, ''),
                'contract_sum', COALESCE(contract_sum, 0),
                'fakt_sum', COALESCE(fakt_sum, 0),
                'plan_sum', COALESCE(amount, 0)
            )
        ) AS contracts,
        MAX(ref_enstru_name) AS ref_enstru_name,
        MAX(ref_enstru_desc) AS ref_enstru_desc,
        MAX(ref_enstru_extra_desc) AS ref_enstru_extra_desc
    FROM window_rows
    GROUP BY customer_bin, region_id, year, fakt_trade_name, ref_enstru_code,
        ref_units_code, normalized_description, window_start, window_end
    HAVING SUM(amount) >= sqlc.arg('min_sum')
        AND (
            COUNT(DISTINCT contract_id) >= 3
            OR COUNT(DISTINCT NULLIF(supplier_bin, '')) >= 2
        )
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
        evidence_key, evidence, contract_ids, customer_bin, ref_enstru_code, ref_units_code, ref_enstru_name,
        ref_enstru_desc, ref_enstru_extra_desc, normalized_description,
        fakt_trade_name, region_id, year, month_start, month_end, total_sum,
        avg_month_sum, months_count, contract_count, supplier_count, month_sums,
        hidden, calculated_at
    )
    SELECT
        v.evidence_key,
        jsonb_build_object('contracts', COALESCE(v.contracts, '[]'::jsonb), 'normalized_description', v.normalized_description),
        COALESCE(v.contract_ids, '{}'::bigint[]),
        v.customer_bin, v.ref_enstru_code, v.ref_units_code, v.ref_enstru_name, v.ref_enstru_desc,
        v.ref_enstru_extra_desc, v.normalized_description, v.fakt_trade_name,
        v.region_id, v.year, v.month_start, v.month_end, v.total_sum, v.avg_month_sum,
        v.months_count, v.contract_count, v.supplier_count, v.month_sums, false, NOW()
    FROM valid v
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        contract_ids = EXCLUDED.contract_ids,
        ref_units_code = EXCLUDED.ref_units_code,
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
