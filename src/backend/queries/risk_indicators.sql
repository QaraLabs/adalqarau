-- name: ListIndicatorAccessFlags :many
SELECT indicator, enabled, allowed_role_ids, description, updated_at
FROM indicator_access_flags
ORDER BY indicator;

-- name: UpdateIndicatorAccessFlag :one
UPDATE indicator_access_flags
SET enabled = sqlc.arg('enabled')::boolean,
    allowed_role_ids = sqlc.arg('allowed_role_ids')::integer[],
    description = sqlc.arg('description')::text,
    updated_at = NOW()
WHERE indicator = sqlc.arg('indicator')::text
RETURNING indicator, enabled, allowed_role_ids, description, updated_at;

-- name: CanAccessIndicator :one
SELECT COALESCE(
    (
        SELECT enabled
            AND (
                CARDINALITY(allowed_role_ids) = 0
                OR allowed_role_ids && COALESCE(sqlc.arg('role_ids')::integer[], '{}'::integer[])
            )
        FROM indicator_access_flags
        WHERE indicator = sqlc.arg('indicator')::text
    ),
    false
)::boolean;

-- name: CheckIndicatorAccessFlags :many
SELECT
    indicator,
    enabled,
    allowed_role_ids,
    description,
    updated_at,
    (
        enabled
        AND (
            CARDINALITY(allowed_role_ids) = 0
            OR allowed_role_ids && COALESCE(sqlc.arg('role_ids')::integer[], '{}'::integer[])
        )
    )::boolean AS accessible
FROM indicator_access_flags
ORDER BY indicator;

-- name: ListSeasonalYearEndSpikeYears :many
SELECT DISTINCT year
FROM indicators.seasonal_year_end_spike
WHERE hidden = false
ORDER BY year DESC;

-- name: ListRoadmapSignalYears :many
SELECT DISTINCT available.year
FROM (
    SELECT d.fin_year AS year
    FROM indicators.direct_award_concentration d
    WHERE sqlc.arg(indicator)::text = 'direct_award_concentration' AND d.hidden = false
    UNION ALL
    SELECT r.year FROM indicators.repeated_need r
    WHERE sqlc.arg(indicator)::text = 'repeated_need' AND r.hidden = false
    UNION ALL
    SELECT m.year FROM indicators.multi_supplier_fragmentation m
    WHERE sqlc.arg(indicator)::text = 'multi_supplier_fragmentation' AND m.hidden = false
    UNION ALL
    SELECT p.fin_year FROM indicators.payment_without_act p
    WHERE sqlc.arg(indicator)::text = 'payment_without_act' AND p.hidden = false
    UNION ALL
    SELECT dimensions.year
    FROM indicators.shared_supplier_contact_dimensions dimensions
    WHERE sqlc.arg(indicator)::text = 'shared_supplier_contacts'
    UNION ALL
    SELECT a.fin_year FROM indicators.anomalous_prepayment a
    WHERE sqlc.arg(indicator)::text = 'anomalous_prepayment' AND a.hidden = false
) available
WHERE available.year > 0
ORDER BY available.year DESC;

-- name: ListDirectAwardConcentrationSignals :one
WITH selected AS NOT MATERIALIZED (
    SELECT 'direct_award_concentration'::text indicator, d.id, d.customer_bin,
        ARRAY_REMOVE(ARRAY[d.supplier_bin], '')::text[] supplier_bins,
        d.fin_year AS year, COALESCE((
            SELECT CASE WHEN COUNT(DISTINCT c.region_id) = 1 THEN MIN(c.region_id) ELSE 0 END
            FROM contracts c WHERE c.id = ANY(d.contract_ids)
        ), 0)::int region_id, d.contract_ids, '{}'::bigint[] contract_plan_ids,
        d.ref_enstru_prefix AS ref_enstru_code, ''::text ref_enstru_name,
        ''::text ref_units_code, ''::text trade_method,
        jsonb_build_object('direct_amount', d.direct_amount,
            'category_direct_amount', d.category_direct_amount,
            'category_total_amount', d.category_total_amount) amount_metrics,
        jsonb_build_object('supplier_share', d.supplier_share,
            'strict_direct_share', d.strict_direct_share) share_metrics,
        jsonb_build_object('supplier_contract_count', d.supplier_contract_count,
            'direct_contract_count', d.direct_contract_count,
            'supplier_count', d.supplier_count) count_metrics,
        d.direct_amount amount_sort, d.supplier_share share_sort,
        d.direct_contract_count::numeric count_sort
    FROM indicators.direct_award_concentration d
    WHERE d.hidden = false
), eligible AS NOT MATERIALIZED (
    SELECT s.* FROM selected s
    WHERE (COALESCE(CARDINALITY(sqlc.arg(year_ids)::int[]), 0) = 0
            OR s.year = ANY(sqlc.arg(year_ids)::int[]))
        AND (COALESCE(CARDINALITY(sqlc.arg(region_ids)::int[]), 0) = 0
            OR EXISTS (
                SELECT 1 FROM contracts c
                WHERE c.id = ANY(s.contract_ids)
                    AND c.region_id = ANY(sqlc.arg(region_ids)::int[])))
        AND (COALESCE(CARDINALITY(sqlc.arg(trade_method_names)::text[]), 0) = 0
        )
        AND (sqlc.narg(tru_code)::text IS NULL OR s.ref_enstru_code ILIKE sqlc.narg(tru_code) || '%')
        AND (sqlc.narg(customer_search)::text IS NULL
            OR s.customer_bin ILIKE '%' || sqlc.narg(customer_search) || '%'
            OR EXISTS (SELECT 1 FROM company co WHERE co.bin = s.customer_bin
                AND co.name_ru ILIKE '%' || sqlc.narg(customer_search) || '%'))
        AND (sqlc.narg(supplier_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM unnest(s.supplier_bins) supplier_bin
            WHERE supplier_bin ILIKE '%' || sqlc.narg(supplier_search) || '%'
                OR EXISTS (SELECT 1 FROM company co WHERE co.bin = supplier_bin
                    AND co.name_ru ILIKE '%' || sqlc.narg(supplier_search) || '%')))
        AND (sqlc.narg(id_search)::text IS NULL
            OR CAST(s.id AS text) ILIKE sqlc.narg(id_search) || '%')
        AND (sqlc.narg(contract_id_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM unnest(s.contract_ids) contract_id
            WHERE CAST(contract_id AS text) = sqlc.narg(contract_id_search)))
        AND (COALESCE(CARDINALITY(sqlc.arg(month_ids)::int[]), 0) = 0
            OR EXISTS (
            SELECT 1 FROM contracts c
            WHERE c.id = ANY(s.contract_ids)
                AND EXTRACT(MONTH FROM c.crdate)::int = ANY(sqlc.arg(month_ids)::int[])))
        AND (sqlc.narg(tender_id_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM contracts c WHERE c.id = ANY(s.contract_ids)
                AND (CAST(c.trd_buy_id AS text) = sqlc.narg(tender_id_search)
                    OR c.trd_buy_number_anno ILIKE sqlc.narg(tender_id_search) || '%')))
), paged AS MATERIALIZED (
    SELECT e.*, ROW_NUMBER() OVER (ORDER BY
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND sqlc.narg(sort_asc)::boolean THEN e.id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND NOT sqlc.narg(sort_asc)::boolean THEN e.id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND sqlc.narg(sort_asc)::boolean THEN e.year END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND NOT sqlc.narg(sort_asc)::boolean THEN e.year END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND sqlc.narg(sort_asc)::boolean THEN e.region_id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND NOT sqlc.narg(sort_asc)::boolean THEN e.region_id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND sqlc.narg(sort_asc)::boolean THEN e.amount_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.amount_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND sqlc.narg(sort_asc)::boolean THEN e.share_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND NOT sqlc.narg(sort_asc)::boolean THEN e.share_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND sqlc.narg(sort_asc)::boolean THEN e.count_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.count_sort END DESC,
        e.year DESC, e.region_id DESC, e.id DESC) ordinal
    FROM eligible e
    ORDER BY ordinal
    LIMIT sqlc.arg(limit_count)::bigint OFFSET sqlc.arg(offset_count)::bigint
), enriched AS (
    SELECT p.*, CASE WHEN p.customer_bin = '' THEN NULL ELSE jsonb_build_object(
            'BIN', p.customer_bin, 'Name', COALESCE(customer_company.name_ru, ''),
            'FullName', COALESCE(customer_company.full_name_ru, ''),
            'NameKK', COALESCE(customer_company.name_kk, ''),
            'FullNameKK', COALESCE(customer_company.full_name_kk, '')) END customer,
        COALESCE(supplier_companies.suppliers, '[]'::jsonb) suppliers
    FROM paged p
    LEFT JOIN LATERAL (
        SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
        WHERE bin = p.customer_bin
        ORDER BY (year = p.year) DESC, year DESC, pid DESC LIMIT 1
    ) customer_company ON true
    LEFT JOIN LATERAL (
        SELECT jsonb_agg(jsonb_build_object(
            'BIN', supplier_bin, 'Name', COALESCE(supplier_company.name_ru, ''),
            'FullName', COALESCE(supplier_company.full_name_ru, ''),
            'NameKK', COALESCE(supplier_company.name_kk, ''),
            'FullNameKK', COALESCE(supplier_company.full_name_kk, ''))
            ORDER BY supplier_bin) suppliers
        FROM unnest(p.supplier_bins) supplier_bin
        LEFT JOIN LATERAL (
            SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
            WHERE bin = supplier_bin
            ORDER BY (year = p.year) DESC, year DESC, pid DESC LIMIT 1
        ) supplier_company ON true
    ) supplier_companies ON true
)
SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'indicator', p.indicator, 'id', p.id, 'customer', p.customer,
        'suppliers', p.suppliers, 'year', p.year, 'region_id', p.region_id,
        'contract_ids', p.contract_ids, 'contract_plan_ids', p.contract_plan_ids,
        'ref_enstru_code', p.ref_enstru_code, 'ref_enstru_name', p.ref_enstru_name,
        'ref_units_code', p.ref_units_code, 'amount_metrics', p.amount_metrics,
        'share_metrics', p.share_metrics, 'count_metrics', p.count_metrics
    ) ORDER BY p.ordinal), '[]'::jsonb)::text signals,
    (SELECT COUNT(*) FROM eligible)::bigint total_count
FROM enriched p;

-- name: ListSharedSupplierContactSignals :one
WITH eligible AS NOT MATERIALIZED (
    SELECT s.id, d.year, d.region_id,
        0::numeric amount_sort, 0::numeric share_sort, s.group_size::numeric count_sort
    FROM indicators.shared_supplier_contact_dimensions d
    INNER JOIN indicators.shared_supplier_contacts s ON s.id = d.signal_id
    WHERE s.hidden = false
        AND (COALESCE(CARDINALITY(sqlc.arg(year_ids)::int[]), 0) = 0
            OR d.year = ANY(sqlc.arg(year_ids)::int[]))
        AND (COALESCE(CARDINALITY(sqlc.arg(region_ids)::int[]), 0) = 0
            OR d.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND sqlc.narg(tru_code)::text IS NULL
        AND sqlc.narg(customer_search)::text IS NULL
        AND (sqlc.narg(supplier_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM unnest(s.supplier_bins) supplier_bin
            WHERE supplier_bin ILIKE '%' || sqlc.narg(supplier_search) || '%'
                OR EXISTS (SELECT 1 FROM company co WHERE co.bin = supplier_bin
                    AND co.name_ru ILIKE '%' || sqlc.narg(supplier_search) || '%')))
        AND (sqlc.narg(id_search)::text IS NULL
            OR CAST(s.id AS text) ILIKE sqlc.narg(id_search) || '%')
        AND (sqlc.narg(contract_id_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM unnest(d.contract_ids) contract_id
            WHERE CAST(contract_id AS text) = sqlc.narg(contract_id_search)))
        AND ((COALESCE(CARDINALITY(sqlc.arg(trade_method_names)::text[]), 0) = 0
                AND COALESCE(CARDINALITY(sqlc.arg(month_ids)::int[]), 0) = 0)
            OR EXISTS (
                SELECT 1 FROM jsonb_array_elements(d.method_month_pairs) pair
                WHERE (COALESCE(CARDINALITY(sqlc.arg(trade_method_names)::text[]), 0) = 0
                        OR pair->>0 = ANY(sqlc.arg(trade_method_names)::text[]))
                    AND (COALESCE(CARDINALITY(sqlc.arg(month_ids)::int[]), 0) = 0
                        OR (pair->>1)::int = ANY(sqlc.arg(month_ids)::int[]))))
        AND (sqlc.narg(tender_id_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM contracts c WHERE c.id = ANY(d.contract_ids)
                AND (CAST(c.trd_buy_id AS text) = sqlc.narg(tender_id_search)
                    OR c.trd_buy_number_anno ILIKE sqlc.narg(tender_id_search) || '%')))
), page_rows AS MATERIALIZED (
    SELECT e.*
    FROM eligible e
    ORDER BY
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND sqlc.narg(sort_asc)::boolean THEN e.id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND NOT sqlc.narg(sort_asc)::boolean THEN e.id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND sqlc.narg(sort_asc)::boolean THEN e.year END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND NOT sqlc.narg(sort_asc)::boolean THEN e.year END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND sqlc.narg(sort_asc)::boolean THEN e.region_id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND NOT sqlc.narg(sort_asc)::boolean THEN e.region_id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND sqlc.narg(sort_asc)::boolean THEN e.amount_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.amount_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND sqlc.narg(sort_asc)::boolean THEN e.share_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND NOT sqlc.narg(sort_asc)::boolean THEN e.share_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND sqlc.narg(sort_asc)::boolean THEN e.count_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.count_sort END DESC,
        e.year DESC, e.region_id DESC, e.id DESC
    LIMIT sqlc.arg(limit_count)::bigint OFFSET sqlc.arg(offset_count)::bigint
), paged AS (
    SELECT p.*, ROW_NUMBER() OVER (ORDER BY
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND sqlc.narg(sort_asc)::boolean THEN p.id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND NOT sqlc.narg(sort_asc)::boolean THEN p.id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND sqlc.narg(sort_asc)::boolean THEN p.year END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND NOT sqlc.narg(sort_asc)::boolean THEN p.year END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND sqlc.narg(sort_asc)::boolean THEN p.region_id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND NOT sqlc.narg(sort_asc)::boolean THEN p.region_id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND sqlc.narg(sort_asc)::boolean THEN p.amount_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN p.amount_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND sqlc.narg(sort_asc)::boolean THEN p.share_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND NOT sqlc.narg(sort_asc)::boolean THEN p.share_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND sqlc.narg(sort_asc)::boolean THEN p.count_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN p.count_sort END DESC,
        p.year DESC, p.region_id DESC, p.id DESC) ordinal
    FROM page_rows p
), ready AS (
    SELECT 'shared_supplier_contacts'::text indicator, p.id,
        ''::text customer_bin, s.supplier_bins, p.year, p.region_id,
        CASE WHEN CARDINALITY(d.contract_ids) = 0 THEN ARRAY(
            SELECT c.id
            FROM contracts c
            WHERE c.supplier_bin = ANY(s.supplier_bins)
                AND c.id = c.root_id
                AND c.parent_id = 0
                AND c.fin_year = p.year
                AND c.region_id = p.region_id
            ORDER BY c.id
        ) ELSE d.contract_ids END contract_ids,
        '{}'::bigint[] contract_plan_ids,
        ''::text ref_enstru_code, ''::text ref_enstru_name,
        ''::text ref_units_code, '{}'::jsonb amount_metrics,
        '{}'::jsonb share_metrics,
        jsonb_build_object('supplier_count', s.group_size) count_metrics,
        p.amount_sort, p.share_sort, p.count_sort, p.ordinal
    FROM paged p
    INNER JOIN indicators.shared_supplier_contact_dimensions d
        ON d.signal_id = p.id AND d.year = p.year AND d.region_id = p.region_id
    INNER JOIN indicators.shared_supplier_contacts s ON s.id = p.id AND s.hidden = false
), enriched AS (
    SELECT p.*, NULL::jsonb customer,
        COALESCE(supplier_companies.suppliers, '[]'::jsonb) suppliers
    FROM ready p
    LEFT JOIN LATERAL (
        SELECT jsonb_agg(jsonb_build_object('BIN', supplier_bin,
            'Name', COALESCE(supplier_company.name_ru, ''),
            'FullName', COALESCE(supplier_company.full_name_ru, ''),
            'NameKK', COALESCE(supplier_company.name_kk, ''),
            'FullNameKK', COALESCE(supplier_company.full_name_kk, ''))
            ORDER BY supplier_bin) suppliers
        FROM unnest(p.supplier_bins) supplier_bin
        LEFT JOIN LATERAL (SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
            WHERE bin = supplier_bin ORDER BY (year = p.year) DESC, year DESC, pid DESC
            LIMIT 1) supplier_company ON true
    ) supplier_companies ON true
)
SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'indicator', p.indicator, 'id', p.id, 'customer', p.customer,
        'suppliers', p.suppliers, 'year', p.year, 'region_id', p.region_id,
        'contract_ids', p.contract_ids, 'contract_plan_ids', p.contract_plan_ids,
        'ref_enstru_code', p.ref_enstru_code, 'ref_enstru_name', p.ref_enstru_name,
        'ref_units_code', p.ref_units_code, 'amount_metrics', p.amount_metrics,
        'share_metrics', p.share_metrics, 'count_metrics', p.count_metrics
    ) ORDER BY p.ordinal), '[]'::jsonb)::text signals,
    (SELECT COUNT(*) FROM eligible)::bigint total_count
FROM enriched p;

-- name: ListAnomalousPrepaymentSignals :one
WITH eligible AS NOT MATERIALIZED (
    SELECT 'anomalous_prepayment'::text indicator, a.id, a.customer_bin,
        ARRAY_REMOVE(ARRAY[a.supplier_bin], '')::text[] supplier_bins,
        a.fin_year AS year, a.region_id, ARRAY[a.contract_id]::bigint[] contract_ids,
        ARRAY[a.contract_plan_id]::bigint[] contract_plan_ids, a.contract_plan_id,
        a.ref_enstru_code, a.ref_units_code,
        jsonb_build_object('plan_amount', a.plan_amount) amount_metrics,
        jsonb_build_object('prepayment_percentage', a.prepayment_percentage,
            'group_max_prepayment', a.group_max_prepayment,
            'group_median_prepayment', a.group_median_prepayment,
            'robust_deviation', a.robust_deviation) share_metrics,
        jsonb_build_object('group_size', a.group_size) count_metrics,
        a.plan_amount amount_sort, a.prepayment_percentage share_sort,
        a.group_size::numeric count_sort
    FROM indicators.anomalous_prepayment a
    WHERE a.hidden = false
        AND (COALESCE(CARDINALITY(sqlc.arg(year_ids)::int[]), 0) = 0
            OR a.fin_year = ANY(sqlc.arg(year_ids)::int[]))
        AND (COALESCE(CARDINALITY(sqlc.arg(region_ids)::int[]), 0) = 0
            OR a.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (COALESCE(CARDINALITY(sqlc.arg(trade_method_names)::text[]), 0) = 0
            OR a.fakt_trade_name = ANY(sqlc.arg(trade_method_names)::text[]))
        AND (sqlc.narg(tru_code)::text IS NULL
            OR a.ref_enstru_code ILIKE sqlc.narg(tru_code) || '%')
        AND (sqlc.narg(customer_search)::text IS NULL
            OR a.customer_bin ILIKE '%' || sqlc.narg(customer_search) || '%'
            OR EXISTS (SELECT 1 FROM company co WHERE co.bin = a.customer_bin
                AND co.name_ru ILIKE '%' || sqlc.narg(customer_search) || '%'))
        AND (sqlc.narg(supplier_search)::text IS NULL
            OR a.supplier_bin ILIKE '%' || sqlc.narg(supplier_search) || '%'
            OR EXISTS (SELECT 1 FROM company co WHERE co.bin = a.supplier_bin
                AND co.name_ru ILIKE '%' || sqlc.narg(supplier_search) || '%'))
        AND (sqlc.narg(id_search)::text IS NULL
            OR CAST(a.id AS text) ILIKE sqlc.narg(id_search) || '%')
        AND (sqlc.narg(contract_id_search)::text IS NULL
            OR CAST(a.contract_id AS text) = sqlc.narg(contract_id_search))
        AND (COALESCE(CARDINALITY(sqlc.arg(month_ids)::int[]), 0) = 0 OR EXISTS (
            SELECT 1 FROM contracts c WHERE c.id = a.contract_id
                AND EXTRACT(MONTH FROM c.crdate)::int = ANY(sqlc.arg(month_ids)::int[])))
        AND (sqlc.narg(tender_id_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM contracts c WHERE c.id = a.contract_id
                AND (CAST(c.trd_buy_id AS text) = sqlc.narg(tender_id_search)
                    OR c.trd_buy_number_anno ILIKE sqlc.narg(tender_id_search) || '%')))
), paged AS MATERIALIZED (
    SELECT e.*, ROW_NUMBER() OVER (ORDER BY
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND sqlc.narg(sort_asc)::boolean THEN e.id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND NOT sqlc.narg(sort_asc)::boolean THEN e.id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND sqlc.narg(sort_asc)::boolean THEN e.year END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND NOT sqlc.narg(sort_asc)::boolean THEN e.year END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND sqlc.narg(sort_asc)::boolean THEN e.region_id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND NOT sqlc.narg(sort_asc)::boolean THEN e.region_id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND sqlc.narg(sort_asc)::boolean THEN e.amount_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.amount_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND sqlc.narg(sort_asc)::boolean THEN e.share_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND NOT sqlc.narg(sort_asc)::boolean THEN e.share_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND sqlc.narg(sort_asc)::boolean THEN e.count_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.count_sort END DESC,
        e.year DESC, e.region_id DESC, e.id DESC) ordinal
    FROM eligible e ORDER BY ordinal
    LIMIT sqlc.arg(limit_count)::bigint OFFSET sqlc.arg(offset_count)::bigint
), ready AS (
    SELECT p.*, COALESCE(NULLIF(cp.desc_ru, ''), NULLIF(cp.extra_desc_ru, ''), '') ref_enstru_name
    FROM paged p LEFT JOIN contract_plans cp ON cp.id = p.contract_plan_id
), enriched AS (
    SELECT p.*, CASE WHEN p.customer_bin = '' THEN NULL ELSE jsonb_build_object(
            'BIN', p.customer_bin, 'Name', COALESCE(customer_company.name_ru, ''),
            'FullName', COALESCE(customer_company.full_name_ru, ''),
            'NameKK', COALESCE(customer_company.name_kk, ''),
            'FullNameKK', COALESCE(customer_company.full_name_kk, '')) END customer,
        COALESCE(supplier_companies.suppliers, '[]'::jsonb) suppliers
    FROM ready p
    LEFT JOIN LATERAL (SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
        WHERE bin = p.customer_bin ORDER BY (year = p.year) DESC, year DESC, pid DESC
        LIMIT 1) customer_company ON true
    LEFT JOIN LATERAL (
        SELECT jsonb_agg(jsonb_build_object('BIN', supplier_bin,
            'Name', COALESCE(supplier_company.name_ru, ''),
            'FullName', COALESCE(supplier_company.full_name_ru, ''),
            'NameKK', COALESCE(supplier_company.name_kk, ''),
            'FullNameKK', COALESCE(supplier_company.full_name_kk, ''))
            ORDER BY supplier_bin) suppliers
        FROM unnest(p.supplier_bins) supplier_bin
        LEFT JOIN LATERAL (SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
            WHERE bin = supplier_bin ORDER BY (year = p.year) DESC, year DESC, pid DESC
            LIMIT 1) supplier_company ON true
    ) supplier_companies ON true
)
SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'indicator', p.indicator, 'id', p.id, 'customer', p.customer,
        'suppliers', p.suppliers, 'year', p.year, 'region_id', p.region_id,
        'contract_ids', p.contract_ids, 'contract_plan_ids', p.contract_plan_ids,
        'ref_enstru_code', p.ref_enstru_code, 'ref_enstru_name', p.ref_enstru_name,
        'ref_units_code', p.ref_units_code, 'amount_metrics', p.amount_metrics,
        'share_metrics', p.share_metrics, 'count_metrics', p.count_metrics
    ) ORDER BY p.ordinal), '[]'::jsonb)::text signals,
    (SELECT COUNT(*) FROM eligible)::bigint total_count
FROM enriched p;

-- name: ListPaymentWithoutActSignals :one
WITH eligible AS NOT MATERIALIZED (
    SELECT 'payment_without_act'::text indicator, p.id, p.customer_bin,
        ARRAY_REMOVE(ARRAY[p.supplier_bin], '')::text[] supplier_bins,
        p.fin_year AS year, p.region_id, ARRAY[p.contract_id]::bigint[] contract_ids,
        '{}'::bigint[] contract_plan_ids, p.ref_enstru_code, p.ref_enstru_name,
        p.ref_units_code,
        jsonb_build_object('contract_sum', p.contract_sum,
            'paid_sum', p.paid_sum) amount_metrics,
        jsonb_build_object('paid_share', p.paid_share,
            'act_coverage', p.act_coverage) share_metrics,
        jsonb_build_object('coverage_contract_count', p.coverage_contract_count,
            'coverage_act_contract_count', p.coverage_act_contract_count) count_metrics,
        p.contract_sum amount_sort, p.paid_share share_sort,
        p.coverage_contract_count::numeric count_sort
    FROM indicators.payment_without_act p
    WHERE p.hidden = false
        AND (COALESCE(CARDINALITY(sqlc.arg(year_ids)::int[]), 0) = 0
            OR p.fin_year = ANY(sqlc.arg(year_ids)::int[]))
        AND (COALESCE(CARDINALITY(sqlc.arg(region_ids)::int[]), 0) = 0
            OR p.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (COALESCE(CARDINALITY(sqlc.arg(trade_method_names)::text[]), 0) = 0
            OR p.fakt_trade_name = ANY(sqlc.arg(trade_method_names)::text[]))
        AND (sqlc.narg(tru_code)::text IS NULL
            OR p.ref_enstru_code ILIKE sqlc.narg(tru_code) || '%')
        AND (sqlc.narg(customer_search)::text IS NULL
            OR p.customer_bin ILIKE '%' || sqlc.narg(customer_search) || '%'
            OR EXISTS (SELECT 1 FROM company co WHERE co.bin = p.customer_bin
                AND co.name_ru ILIKE '%' || sqlc.narg(customer_search) || '%'))
        AND (sqlc.narg(supplier_search)::text IS NULL
            OR p.supplier_bin ILIKE '%' || sqlc.narg(supplier_search) || '%'
            OR EXISTS (SELECT 1 FROM company co WHERE co.bin = p.supplier_bin
                AND co.name_ru ILIKE '%' || sqlc.narg(supplier_search) || '%'))
        AND (sqlc.narg(id_search)::text IS NULL
            OR CAST(p.id AS text) ILIKE sqlc.narg(id_search) || '%')
        AND (sqlc.narg(contract_id_search)::text IS NULL
            OR CAST(p.contract_id AS text) = sqlc.narg(contract_id_search))
        AND (COALESCE(CARDINALITY(sqlc.arg(month_ids)::int[]), 0) = 0 OR EXISTS (
            SELECT 1 FROM contracts c WHERE c.id = p.contract_id
                AND EXTRACT(MONTH FROM c.crdate)::int = ANY(sqlc.arg(month_ids)::int[])))
        AND (sqlc.narg(tender_id_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM contracts c WHERE c.id = p.contract_id
                AND (CAST(c.trd_buy_id AS text) = sqlc.narg(tender_id_search)
                    OR c.trd_buy_number_anno ILIKE sqlc.narg(tender_id_search) || '%')))
), paged AS MATERIALIZED (
    SELECT e.*, ROW_NUMBER() OVER (ORDER BY
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND sqlc.narg(sort_asc)::boolean THEN e.id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND NOT sqlc.narg(sort_asc)::boolean THEN e.id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND sqlc.narg(sort_asc)::boolean THEN e.year END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND NOT sqlc.narg(sort_asc)::boolean THEN e.year END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND sqlc.narg(sort_asc)::boolean THEN e.region_id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND NOT sqlc.narg(sort_asc)::boolean THEN e.region_id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND sqlc.narg(sort_asc)::boolean THEN e.amount_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.amount_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND sqlc.narg(sort_asc)::boolean THEN e.share_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND NOT sqlc.narg(sort_asc)::boolean THEN e.share_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND sqlc.narg(sort_asc)::boolean THEN e.count_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.count_sort END DESC,
        e.year DESC, e.region_id DESC, e.id DESC) ordinal
    FROM eligible e ORDER BY ordinal
    LIMIT sqlc.arg(limit_count)::bigint OFFSET sqlc.arg(offset_count)::bigint
), enriched AS (
    SELECT p.*, CASE WHEN p.customer_bin = '' THEN NULL ELSE jsonb_build_object(
            'BIN', p.customer_bin, 'Name', COALESCE(customer_company.name_ru, ''),
            'FullName', COALESCE(customer_company.full_name_ru, ''),
            'NameKK', COALESCE(customer_company.name_kk, ''),
            'FullNameKK', COALESCE(customer_company.full_name_kk, '')) END customer,
        COALESCE(supplier_companies.suppliers, '[]'::jsonb) suppliers
    FROM paged p
    LEFT JOIN LATERAL (SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
        WHERE bin = p.customer_bin ORDER BY (year = p.year) DESC, year DESC, pid DESC
        LIMIT 1) customer_company ON true
    LEFT JOIN LATERAL (
        SELECT jsonb_agg(jsonb_build_object('BIN', supplier_bin,
            'Name', COALESCE(supplier_company.name_ru, ''),
            'FullName', COALESCE(supplier_company.full_name_ru, ''),
            'NameKK', COALESCE(supplier_company.name_kk, ''),
            'FullNameKK', COALESCE(supplier_company.full_name_kk, ''))
            ORDER BY supplier_bin) suppliers
        FROM unnest(p.supplier_bins) supplier_bin
        LEFT JOIN LATERAL (SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
            WHERE bin = supplier_bin ORDER BY (year = p.year) DESC, year DESC, pid DESC
            LIMIT 1) supplier_company ON true
    ) supplier_companies ON true
)
SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'indicator', p.indicator, 'id', p.id, 'customer', p.customer,
        'suppliers', p.suppliers, 'year', p.year, 'region_id', p.region_id,
        'contract_ids', p.contract_ids, 'contract_plan_ids', p.contract_plan_ids,
        'ref_enstru_code', p.ref_enstru_code, 'ref_enstru_name', p.ref_enstru_name,
        'ref_units_code', p.ref_units_code, 'amount_metrics', p.amount_metrics,
        'share_metrics', p.share_metrics, 'count_metrics', p.count_metrics
    ) ORDER BY p.ordinal), '[]'::jsonb)::text signals,
    (SELECT COUNT(*) FROM eligible)::bigint total_count
FROM enriched p;

-- name: ListMultiSupplierFragmentationSignals :one
WITH eligible AS NOT MATERIALIZED (
    SELECT 'multi_supplier_fragmentation'::text indicator, m.id, m.customer_bin,
        CASE WHEN sqlc.narg(supplier_search)::text IS NULL THEN '{}'::text[] ELSE ARRAY(
            SELECT DISTINCT item->>'supplier_bin'
            FROM jsonb_array_elements(COALESCE(m.evidence->'contracts', '[]'::jsonb)) item
            WHERE COALESCE(item->>'supplier_bin', '') <> '') END supplier_bins,
        m.evidence, m.year, m.region_id, m.contract_ids,
        '{}'::bigint[] contract_plan_ids, m.ref_enstru_code,
        COALESCE(m.ref_enstru_name, '') ref_enstru_name, m.ref_units_code,
        jsonb_build_object('total_sum', m.total_sum,
            'avg_month_sum', m.avg_month_sum) amount_metrics,
        '{}'::jsonb share_metrics,
        jsonb_build_object('months_count', m.months_count,
            'contract_count', m.contract_count,
            'supplier_count', m.supplier_count) count_metrics,
        m.total_sum amount_sort, 0::numeric share_sort,
        m.contract_count::numeric count_sort
    FROM indicators.multi_supplier_fragmentation m
    WHERE m.hidden = false
        AND (COALESCE(CARDINALITY(sqlc.arg(year_ids)::int[]), 0) = 0
            OR m.year = ANY(sqlc.arg(year_ids)::int[]))
        AND (COALESCE(CARDINALITY(sqlc.arg(region_ids)::int[]), 0) = 0
            OR m.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (COALESCE(CARDINALITY(sqlc.arg(trade_method_names)::text[]), 0) = 0
            OR m.fakt_trade_name = ANY(sqlc.arg(trade_method_names)::text[]))
        AND (sqlc.narg(tru_code)::text IS NULL
            OR m.ref_enstru_code ILIKE sqlc.narg(tru_code) || '%')
        AND (sqlc.narg(customer_search)::text IS NULL
            OR m.customer_bin ILIKE '%' || sqlc.narg(customer_search) || '%'
            OR EXISTS (SELECT 1 FROM company co WHERE co.bin = m.customer_bin
                AND co.name_ru ILIKE '%' || sqlc.narg(customer_search) || '%'))
        AND (sqlc.narg(supplier_search)::text IS NULL OR EXISTS (
            SELECT 1
            FROM jsonb_array_elements(COALESCE(m.evidence->'contracts', '[]'::jsonb)) item
            LEFT JOIN company co ON co.bin = item->>'supplier_bin'
            WHERE item->>'supplier_bin' ILIKE '%' || sqlc.narg(supplier_search) || '%'
                OR co.name_ru ILIKE '%' || sqlc.narg(supplier_search) || '%'))
        AND (sqlc.narg(id_search)::text IS NULL
            OR CAST(m.id AS text) ILIKE sqlc.narg(id_search) || '%')
        AND (sqlc.narg(contract_id_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM unnest(m.contract_ids) contract_id
            WHERE CAST(contract_id AS text) = sqlc.narg(contract_id_search)))
        AND (COALESCE(CARDINALITY(sqlc.arg(month_ids)::int[]), 0) = 0 OR EXISTS (
            SELECT 1 FROM contracts c WHERE c.id = ANY(m.contract_ids)
                AND EXTRACT(MONTH FROM c.crdate)::int = ANY(sqlc.arg(month_ids)::int[])))
        AND (sqlc.narg(tender_id_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM contracts c WHERE c.id = ANY(m.contract_ids)
                AND (CAST(c.trd_buy_id AS text) = sqlc.narg(tender_id_search)
                    OR c.trd_buy_number_anno ILIKE sqlc.narg(tender_id_search) || '%')))
), paged AS MATERIALIZED (
    SELECT e.*, ROW_NUMBER() OVER (ORDER BY
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND sqlc.narg(sort_asc)::boolean THEN e.id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND NOT sqlc.narg(sort_asc)::boolean THEN e.id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND sqlc.narg(sort_asc)::boolean THEN e.year END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND NOT sqlc.narg(sort_asc)::boolean THEN e.year END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND sqlc.narg(sort_asc)::boolean THEN e.region_id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND NOT sqlc.narg(sort_asc)::boolean THEN e.region_id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND sqlc.narg(sort_asc)::boolean THEN e.amount_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.amount_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND sqlc.narg(sort_asc)::boolean THEN e.share_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND NOT sqlc.narg(sort_asc)::boolean THEN e.share_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND sqlc.narg(sort_asc)::boolean THEN e.count_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.count_sort END DESC,
        e.year DESC, e.region_id DESC, e.id DESC) ordinal
    FROM eligible e ORDER BY ordinal
    LIMIT sqlc.arg(limit_count)::bigint OFFSET sqlc.arg(offset_count)::bigint
), ready AS (
    SELECT p.*, CASE WHEN CARDINALITY(p.supplier_bins) = 0 THEN ARRAY(
        SELECT DISTINCT item->>'supplier_bin'
        FROM jsonb_array_elements(COALESCE(p.evidence->'contracts', '[]'::jsonb)) item
        WHERE COALESCE(item->>'supplier_bin', '') <> '') ELSE p.supplier_bins END actual_supplier_bins
    FROM paged p
), enriched AS (
    SELECT p.*, CASE WHEN p.customer_bin = '' THEN NULL ELSE jsonb_build_object(
            'BIN', p.customer_bin, 'Name', COALESCE(customer_company.name_ru, ''),
            'FullName', COALESCE(customer_company.full_name_ru, ''),
            'NameKK', COALESCE(customer_company.name_kk, ''),
            'FullNameKK', COALESCE(customer_company.full_name_kk, '')) END customer,
        COALESCE(supplier_companies.suppliers, '[]'::jsonb) suppliers
    FROM ready p
    LEFT JOIN LATERAL (SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
        WHERE bin = p.customer_bin ORDER BY (year = p.year) DESC, year DESC, pid DESC
        LIMIT 1) customer_company ON true
    LEFT JOIN LATERAL (
        SELECT jsonb_agg(jsonb_build_object('BIN', supplier_bin,
            'Name', COALESCE(supplier_company.name_ru, ''),
            'FullName', COALESCE(supplier_company.full_name_ru, ''),
            'NameKK', COALESCE(supplier_company.name_kk, ''),
            'FullNameKK', COALESCE(supplier_company.full_name_kk, ''))
            ORDER BY supplier_bin) suppliers
        FROM unnest(p.actual_supplier_bins) supplier_bin
        LEFT JOIN LATERAL (SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
            WHERE bin = supplier_bin ORDER BY (year = p.year) DESC, year DESC, pid DESC
            LIMIT 1) supplier_company ON true
    ) supplier_companies ON true
)
SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'indicator', p.indicator, 'id', p.id, 'customer', p.customer,
        'suppliers', p.suppliers, 'year', p.year, 'region_id', p.region_id,
        'contract_ids', p.contract_ids, 'contract_plan_ids', p.contract_plan_ids,
        'ref_enstru_code', p.ref_enstru_code, 'ref_enstru_name', p.ref_enstru_name,
        'ref_units_code', p.ref_units_code, 'amount_metrics', p.amount_metrics,
        'share_metrics', p.share_metrics, 'count_metrics', p.count_metrics
    ) ORDER BY p.ordinal), '[]'::jsonb)::text signals,
    (SELECT COUNT(*) FROM eligible)::bigint total_count
FROM enriched p;

-- name: ListRepeatedNeedSignals :one
WITH eligible AS NOT MATERIALIZED (
    SELECT 'repeated_need'::text indicator, r.id, r.customer_bin, r.supplier_bins,
        r.year, r.region_id, r.contract_ids, '{}'::bigint[] contract_plan_ids,
        r.ref_enstru_code, r.normalized_description ref_enstru_name,
        r.ref_units_code, jsonb_build_object('allocated_sum', r.allocated_sum) amount_metrics,
        '{}'::jsonb share_metrics,
        jsonb_build_object('contract_count', r.contract_count,
            'supplier_count', r.supplier_count) count_metrics,
        r.allocated_sum amount_sort, 0::numeric share_sort,
        r.contract_count::numeric count_sort
    FROM indicators.repeated_need r
    WHERE r.hidden = false
        AND (COALESCE(CARDINALITY(sqlc.arg(year_ids)::int[]), 0) = 0
            OR r.year = ANY(sqlc.arg(year_ids)::int[]))
        AND (COALESCE(CARDINALITY(sqlc.arg(region_ids)::int[]), 0) = 0
            OR r.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND COALESCE(CARDINALITY(sqlc.arg(trade_method_names)::text[]), 0) = 0
        AND (sqlc.narg(tru_code)::text IS NULL
            OR r.ref_enstru_code ILIKE sqlc.narg(tru_code) || '%')
        AND (sqlc.narg(customer_search)::text IS NULL
            OR r.customer_bin ILIKE '%' || sqlc.narg(customer_search) || '%'
            OR EXISTS (SELECT 1 FROM company co WHERE co.bin = r.customer_bin
                AND co.name_ru ILIKE '%' || sqlc.narg(customer_search) || '%'))
        AND (sqlc.narg(supplier_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM unnest(r.supplier_bins) supplier_bin
            WHERE supplier_bin ILIKE '%' || sqlc.narg(supplier_search) || '%'
                OR EXISTS (SELECT 1 FROM company co WHERE co.bin = supplier_bin
                    AND co.name_ru ILIKE '%' || sqlc.narg(supplier_search) || '%')))
        AND (sqlc.narg(id_search)::text IS NULL
            OR CAST(r.id AS text) ILIKE sqlc.narg(id_search) || '%')
        AND (sqlc.narg(contract_id_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM unnest(r.contract_ids) contract_id
            WHERE CAST(contract_id AS text) = sqlc.narg(contract_id_search)))
        AND (COALESCE(CARDINALITY(sqlc.arg(month_ids)::int[]), 0) = 0 OR EXISTS (
            SELECT 1 FROM contracts c WHERE c.id = ANY(r.contract_ids)
                AND EXTRACT(MONTH FROM c.crdate)::int = ANY(sqlc.arg(month_ids)::int[])))
        AND (sqlc.narg(tender_id_search)::text IS NULL OR EXISTS (
            SELECT 1 FROM contracts c WHERE c.id = ANY(r.contract_ids)
                AND (CAST(c.trd_buy_id AS text) = sqlc.narg(tender_id_search)
                    OR c.trd_buy_number_anno ILIKE sqlc.narg(tender_id_search) || '%')))
), paged AS MATERIALIZED (
    SELECT e.*, ROW_NUMBER() OVER (ORDER BY
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND sqlc.narg(sort_asc)::boolean THEN e.id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'ID' AND NOT sqlc.narg(sort_asc)::boolean THEN e.id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND sqlc.narg(sort_asc)::boolean THEN e.year END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'YEAR' AND NOT sqlc.narg(sort_asc)::boolean THEN e.year END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND sqlc.narg(sort_asc)::boolean THEN e.region_id END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'REGION' AND NOT sqlc.narg(sort_asc)::boolean THEN e.region_id END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND sqlc.narg(sort_asc)::boolean THEN e.amount_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'AMOUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.amount_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND sqlc.narg(sort_asc)::boolean THEN e.share_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'SHARE' AND NOT sqlc.narg(sort_asc)::boolean THEN e.share_sort END DESC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND sqlc.narg(sort_asc)::boolean THEN e.count_sort END ASC,
        CASE WHEN sqlc.narg(sort_field)::text = 'COUNT' AND NOT sqlc.narg(sort_asc)::boolean THEN e.count_sort END DESC,
        e.year DESC, e.region_id DESC, e.id DESC) ordinal
    FROM eligible e ORDER BY ordinal
    LIMIT sqlc.arg(limit_count)::bigint OFFSET sqlc.arg(offset_count)::bigint
), enriched AS (
    SELECT p.*, CASE WHEN p.customer_bin = '' THEN NULL ELSE jsonb_build_object(
            'BIN', p.customer_bin, 'Name', COALESCE(customer_company.name_ru, ''),
            'FullName', COALESCE(customer_company.full_name_ru, ''),
            'NameKK', COALESCE(customer_company.name_kk, ''),
            'FullNameKK', COALESCE(customer_company.full_name_kk, '')) END customer,
        COALESCE(supplier_companies.suppliers, '[]'::jsonb) suppliers
    FROM paged p
    LEFT JOIN LATERAL (SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
        WHERE bin = p.customer_bin ORDER BY (year = p.year) DESC, year DESC, pid DESC
        LIMIT 1) customer_company ON true
    LEFT JOIN LATERAL (
        SELECT jsonb_agg(jsonb_build_object('BIN', supplier_bin,
            'Name', COALESCE(supplier_company.name_ru, ''),
            'FullName', COALESCE(supplier_company.full_name_ru, ''),
            'NameKK', COALESCE(supplier_company.name_kk, ''),
            'FullNameKK', COALESCE(supplier_company.full_name_kk, ''))
            ORDER BY supplier_bin) suppliers
        FROM unnest(p.supplier_bins) supplier_bin
        LEFT JOIN LATERAL (SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
            WHERE bin = supplier_bin ORDER BY (year = p.year) DESC, year DESC, pid DESC
            LIMIT 1) supplier_company ON true
    ) supplier_companies ON true
)
SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'indicator', p.indicator, 'id', p.id, 'customer', p.customer,
        'suppliers', p.suppliers, 'year', p.year, 'region_id', p.region_id,
        'contract_ids', p.contract_ids, 'contract_plan_ids', p.contract_plan_ids,
        'ref_enstru_code', p.ref_enstru_code, 'ref_enstru_name', p.ref_enstru_name,
        'ref_units_code', p.ref_units_code, 'amount_metrics', p.amount_metrics,
        'share_metrics', p.share_metrics, 'count_metrics', p.count_metrics
    ) ORDER BY p.ordinal), '[]'::jsonb)::text signals,
    (SELECT COUNT(*) FROM eligible)::bigint total_count
FROM enriched p;

-- name: ListRiskIndicatorTradeMethods :many
SELECT DISTINCT available.fakt_trade_name
FROM (
    SELECT 'seasonal_year_end_spike'::text AS indicator, fakt_trade_name
    FROM indicators.seasonal_year_end_spike WHERE hidden = false
    UNION ALL
    SELECT 'duplicate_plan_costs'::text AS indicator, fakt_trade_name
    FROM indicators.duplicate_plan_costs WHERE hidden = false
    UNION ALL
    SELECT 'unit_quantity_anomalies'::text AS indicator, fakt_trade_name
    FROM indicators.unit_quantity_anomalies WHERE hidden = false
) available
WHERE available.indicator = sqlc.arg('indicator')::text
    AND TRIM(available.fakt_trade_name) <> ''
ORDER BY available.fakt_trade_name;

-- name: ListSeasonalYearEndSpikes :many
SELECT
    s.id,
    s.evidence_key,
    s.evidence,
    s.customer_bin,
    COALESCE(customer_company.name_ru, '') AS customer_name,
    COALESCE(customer_company.full_name_ru, '') AS customer_full_name,
    COALESCE(customer_company.name_kk, '') AS customer_name_kk,
    COALESCE(customer_company.full_name_kk, '') AS customer_full_name_kk,
    s.supplier_bin,
    COALESCE(supplier_company.name_ru, '') AS supplier_name,
    COALESCE(supplier_company.full_name_ru, '') AS supplier_full_name,
    COALESCE(supplier_company.name_kk, '') AS supplier_name_kk,
    COALESCE(supplier_company.full_name_kk, '') AS supplier_full_name_kk,
    s.year,
    s.region_id,
    s.fakt_trade_name,
    s.total_sum,
    s.december_sum,
    s.december_share,
    s.payment_count,
    s.december_payment_count,
    s.contract_count,
    s.calculated_at
FROM indicators.seasonal_year_end_spike s
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk
    FROM company
    WHERE bin = s.customer_bin
    ORDER BY (year = s.year) DESC, year DESC, pid DESC
    LIMIT 1
) customer_company ON true
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk
    FROM company
    WHERE bin = s.supplier_bin
    ORDER BY (year = s.year) DESC, year DESC, pid DESC
    LIMIT 1
) supplier_company ON true
WHERE s.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR s.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR 12 = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR s.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR s.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_search')::text IS NULL OR s.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%' OR customer_company.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR s.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%' OR supplier_company.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL OR CAST(s.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('contract_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM jsonb_array_elements(COALESCE(s.evidence, '[]'::jsonb)) item
        WHERE item->>'contract_id' = sqlc.narg('contract_id_search')
    ))
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(s.evidence, '[]'::jsonb)) item
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = item->>'contract_id'
        WHERE CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
            OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%'
    ))
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND sqlc.narg('sort_asc')::boolean THEN s.id END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND NOT sqlc.narg('sort_asc')::boolean THEN s.id END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_MONTH' AND sqlc.narg('sort_asc')::boolean THEN 12 END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_MONTH' AND NOT sqlc.narg('sort_asc')::boolean THEN 12 END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_MONTH_SUM' AND sqlc.narg('sort_asc')::boolean THEN s.december_sum END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_MONTH_SUM' AND NOT sqlc.narg('sort_asc')::boolean THEN s.december_sum END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'AVERAGE_MONTH_SUM' AND sqlc.narg('sort_asc')::boolean THEN (s.total_sum - s.december_sum) / 11 END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'AVERAGE_MONTH_SUM' AND NOT sqlc.narg('sort_asc')::boolean THEN (s.total_sum - s.december_sum) / 11 END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_RATIO' AND sqlc.narg('sort_asc')::boolean THEN s.december_share END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_RATIO' AND NOT sqlc.narg('sort_asc')::boolean THEN s.december_share END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'CONTRACT_COUNT' AND sqlc.narg('sort_asc')::boolean THEN s.contract_count END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'CONTRACT_COUNT' AND NOT sqlc.narg('sort_asc')::boolean THEN s.contract_count END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND sqlc.narg('sort_asc')::boolean THEN s.year END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND NOT sqlc.narg('sort_asc')::boolean THEN s.year END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND sqlc.narg('sort_asc')::boolean THEN s.region_id END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND NOT sqlc.narg('sort_asc')::boolean THEN s.region_id END DESC,
    s.december_share DESC,
    s.december_sum DESC,
    s.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountSeasonalYearEndSpikes :one
SELECT COUNT(*)
FROM indicators.seasonal_year_end_spike s
WHERE s.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR s.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR 12 = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR s.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR s.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_search')::text IS NULL OR s.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%' OR EXISTS (SELECT 1 FROM company co WHERE co.bin = s.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL OR s.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%' OR EXISTS (SELECT 1 FROM company co WHERE co.bin = s.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('id_search')::text IS NULL OR CAST(s.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('contract_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM jsonb_array_elements(COALESCE(s.evidence, '[]'::jsonb)) item
        WHERE item->>'contract_id' = sqlc.narg('contract_id_search')
    ))
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(s.evidence, '[]'::jsonb)) item
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = item->>'contract_id'
        WHERE CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
            OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%'
    ));

-- name: ProcessSeasonalYearEndSpike :one
WITH payment_base AS (
    SELECT
        c.id AS contract_id,
        c.contract_number_sys,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        EXTRACT(YEAR FROM p.pay_date AT TIME ZONE sqlc.arg('business_timezone')::text)::integer AS year,
        c.fakt_trade_name,
        p.pay_date,
        p.pay_sum
    FROM contracts c
    INNER JOIN contract_payments p ON p.contract_id = c.id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND p.pay_date >= sqlc.arg('min_payment_date')::date
        AND p.pay_date < sqlc.arg('as_of_exclusive')::timestamptz
        AND p.pay_sum > 0
),
aggregated AS (
    SELECT
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        SUM(pay_sum) AS total_sum,
        SUM(pay_sum) FILTER (
            WHERE EXTRACT(MONTH FROM pay_date AT TIME ZONE sqlc.arg('business_timezone')::text) = 12
        ) AS december_sum,
        COUNT(*)::integer AS payment_count,
        COUNT(*) FILTER (
            WHERE EXTRACT(MONTH FROM pay_date AT TIME ZONE sqlc.arg('business_timezone')::text) = 12
        )::integer AS december_payment_count,
        COUNT(DISTINCT contract_id)::integer AS contract_count
    FROM payment_base
    GROUP BY customer_bin, supplier_bin, region_id, year, fakt_trade_name
),
valid AS (
    SELECT
        md5(CONCAT_WS('|', customer_bin, supplier_bin, region_id, year, fakt_trade_name)) AS evidence_key,
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        total_sum,
        COALESCE(december_sum, 0) AS december_sum,
        COALESCE(december_sum, 0) / NULLIF(total_sum, 0) AS december_share,
        payment_count,
        december_payment_count,
        contract_count
    FROM aggregated
    WHERE total_sum >= sqlc.arg('min_total_sum')::numeric
        AND payment_count >= sqlc.arg('min_payment_count')::integer
        AND COALESCE(december_sum, 0) / NULLIF(total_sum, 0) >= sqlc.arg('december_share_threshold')::numeric
),
contract_payments AS (
    SELECT
        v.evidence_key,
        pb.contract_id,
        MAX(pb.contract_number_sys) AS contract_number_sys,
        SUM(pb.pay_sum) AS payment_sum,
        jsonb_agg(
            jsonb_build_object('sum', pb.pay_sum, 'date', pb.pay_date)
            ORDER BY pb.pay_date
        ) AS payments
    FROM valid v
    INNER JOIN payment_base pb
        ON pb.customer_bin = v.customer_bin
        AND pb.supplier_bin = v.supplier_bin
        AND pb.region_id = v.region_id
        AND pb.year = v.year
        AND pb.fakt_trade_name = v.fakt_trade_name
    GROUP BY v.evidence_key, pb.contract_id
),
contracts_json AS (
    SELECT
        evidence_key,
        jsonb_agg(
            jsonb_build_object(
                'contract_id', contract_id,
                'contract_number_sys', contract_number_sys,
                'payment_sum', payment_sum,
                'payments', payments
            )
            ORDER BY contract_id
        ) AS payments
    FROM contract_payments
    GROUP BY evidence_key
),
hidden AS (
    UPDATE indicators.seasonal_year_end_spike s
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (
            SELECT 1
            FROM valid v
            WHERE v.evidence_key = s.evidence_key
        )
    RETURNING s.id
),
inserted AS (
    INSERT INTO indicators.seasonal_year_end_spike (
        evidence_key,
        evidence,
        customer_bin,
        supplier_bin,
        year,
        region_id,
        fakt_trade_name,
        total_sum,
        december_sum,
        december_share,
        payment_count,
        december_payment_count,
        contract_count,
        hidden,
        calculated_at
    )
    SELECT
        v.evidence_key,
        COALESCE(cj.payments, '[]'::jsonb),
        v.customer_bin,
        v.supplier_bin,
        v.year,
        v.region_id,
        v.fakt_trade_name,
        v.total_sum,
        v.december_sum,
        v.december_share,
        v.payment_count,
        v.december_payment_count,
        v.contract_count,
        false,
        NOW()
    FROM valid v
    LEFT JOIN contracts_json cj ON cj.evidence_key = v.evidence_key
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        year = EXCLUDED.year,
        region_id = EXCLUDED.region_id,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        total_sum = EXCLUDED.total_sum,
        december_sum = EXCLUDED.december_sum,
        december_share = EXCLUDED.december_share,
        payment_count = EXCLUDED.payment_count,
        december_payment_count = EXCLUDED.december_payment_count,
        contract_count = EXCLUDED.contract_count,
        hidden = false,
        calculated_at = EXCLUDED.calculated_at
    WHERE indicators.seasonal_year_end_spike.evidence IS DISTINCT FROM EXCLUDED.evidence
        OR indicators.seasonal_year_end_spike.total_sum IS DISTINCT FROM EXCLUDED.total_sum
        OR indicators.seasonal_year_end_spike.december_sum IS DISTINCT FROM EXCLUDED.december_sum
        OR indicators.seasonal_year_end_spike.december_share IS DISTINCT FROM EXCLUDED.december_share
        OR indicators.seasonal_year_end_spike.payment_count IS DISTINCT FROM EXCLUDED.payment_count
        OR indicators.seasonal_year_end_spike.december_payment_count IS DISTINCT FROM EXCLUDED.december_payment_count
        OR indicators.seasonal_year_end_spike.contract_count IS DISTINCT FROM EXCLUDED.contract_count
        OR indicators.seasonal_year_end_spike.hidden IS DISTINCT FROM false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM valid)::bigint AS processed_count,
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: GetSeasonalYearEndSpikeLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.seasonal_year_end_spike
WHERE hidden = false;

-- name: ListDuplicatePlanCostYears :many
SELECT DISTINCT year
FROM indicators.duplicate_plan_costs
WHERE hidden = false
ORDER BY year DESC;

-- name: ListDuplicatePlanCosts :many
SELECT
    d.id,
    d.evidence_key,
    d.evidence,
    d.customer_bin,
    COALESCE(customer_company.name_ru, '') AS customer_name,
    COALESCE(customer_company.full_name_ru, '') AS customer_full_name,
    COALESCE(customer_company.name_kk, '') AS customer_name_kk,
    COALESCE(customer_company.full_name_kk, '') AS customer_full_name_kk,
    d.supplier_bin,
    COALESCE(supplier_company.name_ru, '') AS supplier_name,
    COALESCE(supplier_company.full_name_ru, '') AS supplier_full_name,
    COALESCE(supplier_company.name_kk, '') AS supplier_name_kk,
    COALESCE(supplier_company.full_name_kk, '') AS supplier_full_name_kk,
    d.year,
    d.region_id,
    d.fakt_trade_name,
    d.ref_enstru_code,
    d.ref_enstru_name,
    d.ref_units_code,
    d.duplicate_sum,
    d.duplicate_count,
    d.contract_count,
    d.calculated_at
FROM indicators.duplicate_plan_costs d
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = d.customer_bin
    ORDER BY (year = d.year) DESC, year DESC, pid DESC LIMIT 1
) customer_company ON true
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = d.supplier_bin
    ORDER BY (year = d.year) DESC, year DESC, pid DESC LIMIT 1
) supplier_company ON true
WHERE d.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR d.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(d.evidence, '[]'::jsonb)) item
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = item->>'contract_id'
        WHERE EXTRACT(MONTH FROM c.crdate)::int = ANY(sqlc.arg('month_ids')::int[])
    ))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR d.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR d.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('tru_code')::text IS NULL OR d.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL OR d.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%' OR customer_company.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR d.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%' OR supplier_company.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL OR CAST(d.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('contract_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM jsonb_array_elements(COALESCE(d.evidence, '[]'::jsonb)) item
        WHERE item->>'contract_id' = sqlc.narg('contract_id_search')
    ))
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(d.evidence, '[]'::jsonb)) item
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = item->>'contract_id'
        WHERE CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
            OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%'
    ))
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND sqlc.narg('sort_asc')::boolean THEN d.id END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND NOT sqlc.narg('sort_asc')::boolean THEN d.id END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND sqlc.narg('sort_asc')::boolean THEN d.ref_enstru_code END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND NOT sqlc.narg('sort_asc')::boolean THEN d.ref_enstru_code END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_PRICE' AND sqlc.narg('sort_asc')::boolean THEN d.duplicate_sum / NULLIF(d.duplicate_count, 0) END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_PRICE' AND NOT sqlc.narg('sort_asc')::boolean THEN d.duplicate_sum / NULLIF(d.duplicate_count, 0) END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_COUNT' AND sqlc.narg('sort_asc')::boolean THEN d.duplicate_count END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_COUNT' AND NOT sqlc.narg('sort_asc')::boolean THEN d.duplicate_count END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_SUM' AND sqlc.narg('sort_asc')::boolean THEN d.duplicate_sum END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_SUM' AND NOT sqlc.narg('sort_asc')::boolean THEN d.duplicate_sum END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND sqlc.narg('sort_asc')::boolean THEN d.year END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND NOT sqlc.narg('sort_asc')::boolean THEN d.year END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND sqlc.narg('sort_asc')::boolean THEN d.region_id END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND NOT sqlc.narg('sort_asc')::boolean THEN d.region_id END DESC,
    d.duplicate_count DESC,
    d.duplicate_sum DESC,
    d.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountDuplicatePlanCosts :one
SELECT COUNT(*)
FROM indicators.duplicate_plan_costs d
WHERE d.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR d.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(d.evidence, '[]'::jsonb)) item
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = item->>'contract_id'
        WHERE EXTRACT(MONTH FROM c.crdate)::int = ANY(sqlc.arg('month_ids')::int[])
    ))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR d.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR d.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('tru_code')::text IS NULL OR d.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL OR d.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%' OR EXISTS (SELECT 1 FROM company co WHERE co.bin = d.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL OR d.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%' OR EXISTS (SELECT 1 FROM company co WHERE co.bin = d.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('id_search')::text IS NULL OR CAST(d.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('contract_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM jsonb_array_elements(COALESCE(d.evidence, '[]'::jsonb)) item
        WHERE item->>'contract_id' = sqlc.narg('contract_id_search')
    ))
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(d.evidence, '[]'::jsonb)) item
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = item->>'contract_id'
        WHERE CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
            OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%'
    ));

-- name: ProcessDuplicatePlanCosts :one
WITH plan_items AS (
    SELECT
        c.id AS contract_id,
        cp.id AS contract_plan_id,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year AS year,
        c.fakt_trade_name,
        COALESCE(cp.ref_enstru_code, '') AS ref_enstru_code,
        COALESCE(cp.ref_units_code, '') AS ref_units_code,
        LOWER(REGEXP_REPLACE(TRIM(CONCAT_WS(' ', cp.desc_ru, cp.extra_desc_ru)), '\s+', ' ', 'g')) AS normalized_description,
        ROUND(cp.price::numeric, 2) AS normalized_price,
        ROUND(cp.count::numeric, 6) AS normalized_quantity,
        CASE
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL
                AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL THEN TRIM(cp.desc_ru)
            WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL THEN TRIM(cp.extra_desc_ru)
            ELSE ''
        END AS ref_enstru_name,
        COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) AS plan_sum
    FROM contract_plans cp
    INNER JOIN contracts c ON c.id = cp.contract_id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND COALESCE(cp.ref_enstru_code, '') <> ''
        AND COALESCE(cp.is_deleted, 0) = 0
        AND COALESCE(cp.is_active, 1) <> 0
        AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) > 0
),
grouped AS (
    SELECT
        contract_id,
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        ref_units_code,
        normalized_description,
        normalized_price,
        normalized_quantity,
        plan_sum AS item_sum,
        SUM(plan_sum) AS duplicate_sum,
        MAX(ref_enstru_name) AS ref_enstru_name,
        COUNT(*)::integer AS duplicate_count,
        COUNT(DISTINCT contract_id)::integer AS contract_count
    FROM plan_items
    GROUP BY
        contract_id,
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        ref_units_code,
        normalized_description,
        normalized_price,
        normalized_quantity,
        plan_sum
    HAVING COUNT(*) >= sqlc.arg('min_duplicate_count')::integer
),
valid AS (
    SELECT
        md5(CONCAT_WS('|', contract_id, ref_enstru_code, ref_units_code, normalized_description, normalized_price, normalized_quantity, item_sum)) AS evidence_key,
        contract_id,
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        ref_units_code,
        normalized_description,
        normalized_price,
        normalized_quantity,
        item_sum,
        duplicate_sum,
        ref_enstru_name,
        duplicate_count,
        contract_count
    FROM grouped
),
evidence AS (
    SELECT
        v.evidence_key,
        jsonb_agg(
            jsonb_build_object(
                'contract_id', pi.contract_id,
                'contract_plan_id', pi.contract_plan_id,
                'ref_enstru_code', pi.ref_enstru_code,
                'ref_enstru_name', pi.ref_enstru_name,
                'ref_units_code', pi.ref_units_code,
                'normalized_description', pi.normalized_description,
                'plan_price', pi.normalized_price,
                'plan_quantity', pi.normalized_quantity,
                'plan_sum', pi.plan_sum
            )
            ORDER BY pi.contract_id, pi.contract_plan_id
        ) AS plan_items
    FROM valid v
    INNER JOIN plan_items pi
        ON pi.customer_bin = v.customer_bin
        AND pi.supplier_bin = v.supplier_bin
        AND pi.contract_id = v.contract_id
        AND pi.region_id = v.region_id
        AND pi.year = v.year
        AND pi.fakt_trade_name = v.fakt_trade_name
        AND pi.ref_enstru_code = v.ref_enstru_code
        AND pi.ref_units_code = v.ref_units_code
        AND pi.normalized_description = v.normalized_description
        AND pi.normalized_price = v.normalized_price
        AND pi.normalized_quantity IS NOT DISTINCT FROM v.normalized_quantity
        AND pi.plan_sum = v.item_sum
    GROUP BY v.evidence_key
),
hidden AS (
    UPDATE indicators.duplicate_plan_costs d
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (
            SELECT 1
            FROM valid v
            WHERE v.evidence_key = d.evidence_key
        )
    RETURNING d.id
),
inserted AS (
    INSERT INTO indicators.duplicate_plan_costs (
        evidence_key,
        evidence,
        customer_bin,
        supplier_bin,
        year,
        region_id,
        fakt_trade_name,
        ref_enstru_code,
        ref_enstru_name,
        ref_units_code,
        duplicate_sum,
        duplicate_count,
        contract_count,
        hidden,
        calculated_at
    )
    SELECT
        v.evidence_key,
        COALESCE(e.plan_items, '[]'::jsonb),
        v.customer_bin,
        v.supplier_bin,
        v.year,
        v.region_id,
        v.fakt_trade_name,
        v.ref_enstru_code,
        v.ref_enstru_name,
        v.ref_units_code,
        v.duplicate_sum,
        v.duplicate_count,
        v.contract_count,
        false,
        NOW()
    FROM valid v
    LEFT JOIN evidence e ON e.evidence_key = v.evidence_key
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        year = EXCLUDED.year,
        region_id = EXCLUDED.region_id,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        ref_enstru_code = EXCLUDED.ref_enstru_code,
        ref_enstru_name = EXCLUDED.ref_enstru_name,
        ref_units_code = EXCLUDED.ref_units_code,
        duplicate_sum = EXCLUDED.duplicate_sum,
        duplicate_count = EXCLUDED.duplicate_count,
        contract_count = EXCLUDED.contract_count,
        hidden = false,
        calculated_at = EXCLUDED.calculated_at
    WHERE indicators.duplicate_plan_costs.evidence IS DISTINCT FROM EXCLUDED.evidence
        OR indicators.duplicate_plan_costs.ref_enstru_name IS DISTINCT FROM EXCLUDED.ref_enstru_name
        OR indicators.duplicate_plan_costs.duplicate_sum IS DISTINCT FROM EXCLUDED.duplicate_sum
        OR indicators.duplicate_plan_costs.duplicate_count IS DISTINCT FROM EXCLUDED.duplicate_count
        OR indicators.duplicate_plan_costs.contract_count IS DISTINCT FROM EXCLUDED.contract_count
        OR indicators.duplicate_plan_costs.hidden IS DISTINCT FROM false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM valid)::bigint AS processed_count,
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: GetDuplicatePlanCostsLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.duplicate_plan_costs
WHERE hidden = false;

-- name: ListUnitQuantityAnomalyYears :many
SELECT DISTINCT year
FROM indicators.unit_quantity_anomalies
WHERE hidden = false
ORDER BY year DESC;

-- name: ListUnitQuantityAnomalies :many
WITH selected_ids AS MATERIALIZED (
    SELECT q.id
    FROM indicators.unit_quantity_anomalies q
    WHERE q.hidden = false
        AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR q.year = ANY(sqlc.arg('year_ids')::int[]))
        AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXISTS (
            SELECT 1 FROM contracts c
            WHERE c.id = q.contract_id
                AND EXTRACT(MONTH FROM c.crdate)::int = ANY(sqlc.arg('month_ids')::int[])
        ))
        AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR q.region_id = ANY(sqlc.arg('region_ids')::int[]))
        AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR q.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
        AND (sqlc.narg('tru_code')::text IS NULL OR q.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
        AND (sqlc.narg('customer_search')::text IS NULL OR q.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%' OR (
            SELECT name_ru FROM company
            WHERE bin = q.customer_bin
            ORDER BY (year = q.year) DESC, year DESC, pid DESC LIMIT 1
        ) ILIKE '%' || sqlc.narg('customer_search') || '%')
        AND (sqlc.narg('supplier_search')::text IS NULL OR q.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%' OR (
            SELECT name_ru FROM company
            WHERE bin = q.supplier_bin
            ORDER BY (year = q.year) DESC, year DESC, pid DESC LIMIT 1
        ) ILIKE '%' || sqlc.narg('supplier_search') || '%')
        AND (
            sqlc.narg('id_search_id')::bigint IS NULL
            OR q.id = sqlc.narg('id_search_id')
            OR q.contract_id = sqlc.narg('id_search_id')
        )
        AND (
            sqlc.narg('id_search_text')::text IS NULL
            OR CAST(q.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
            OR CAST(q.contract_id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
        )
        AND (sqlc.narg('contract_id_search')::text IS NULL OR CAST(q.contract_id AS TEXT) = sqlc.narg('contract_id_search'))
        AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
            SELECT 1 FROM contracts c
            WHERE c.id = q.contract_id
                AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
                    OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
        ))
    ORDER BY
        CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND sqlc.narg('sort_asc')::boolean THEN q.id END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND NOT sqlc.narg('sort_asc')::boolean THEN q.id END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND sqlc.narg('sort_asc')::boolean THEN q.ref_enstru_code END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.ref_enstru_code END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'QUANTITY' AND sqlc.narg('sort_asc')::boolean THEN q.quantity END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'QUANTITY' AND NOT sqlc.narg('sort_asc')::boolean THEN q.quantity END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'UNIT_PRICE' AND sqlc.narg('sort_asc')::boolean THEN q.unit_price END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'UNIT_PRICE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.unit_price END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_AVG_UNIT_PRICE' AND sqlc.narg('sort_asc')::boolean THEN q.group_avg_unit_price END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_AVG_UNIT_PRICE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.group_avg_unit_price END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'ZSCORE' AND sqlc.narg('sort_asc')::boolean THEN q.zscore END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'ZSCORE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.zscore END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_SIZE' AND sqlc.narg('sort_asc')::boolean THEN q.group_size END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_SIZE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.group_size END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND sqlc.narg('sort_asc')::boolean THEN q.year END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND NOT sqlc.narg('sort_asc')::boolean THEN q.year END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND sqlc.narg('sort_asc')::boolean THEN q.region_id END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND NOT sqlc.narg('sort_asc')::boolean THEN q.region_id END DESC,
        ABS(q.zscore) DESC,
        q.id ASC
    LIMIT sqlc.arg('limit_count')
    OFFSET sqlc.arg('offset_count')
)
SELECT
    q.id,
    q.evidence_key,
    q.evidence,
    q.contract_id,
    q.contract_plan_id,
    q.customer_bin,
    COALESCE(customer_company.name_ru, '') AS customer_name,
    COALESCE(customer_company.full_name_ru, '') AS customer_full_name,
    COALESCE(customer_company.name_kk, '') AS customer_name_kk,
    COALESCE(customer_company.full_name_kk, '') AS customer_full_name_kk,
    q.supplier_bin,
    COALESCE(supplier_company.name_ru, '') AS supplier_name,
    COALESCE(supplier_company.full_name_ru, '') AS supplier_full_name,
    COALESCE(supplier_company.name_kk, '') AS supplier_name_kk,
    COALESCE(supplier_company.full_name_kk, '') AS supplier_full_name_kk,
    q.year,
    q.region_id,
    q.fakt_trade_name,
    q.ref_enstru_code,
    q.ref_enstru_name,
    q.ref_units_code,
    q.quantity,
    q.amount,
    q.unit_price,
    q.group_avg_unit_price,
    q.group_stddev_unit_price,
    q.zscore,
    q.group_size,
    q.calculated_at
FROM selected_ids
INNER JOIN indicators.unit_quantity_anomalies q ON q.id = selected_ids.id
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = q.customer_bin
    ORDER BY (year = q.year) DESC, year DESC, pid DESC LIMIT 1
) customer_company ON true
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = q.supplier_bin
    ORDER BY (year = q.year) DESC, year DESC, pid DESC LIMIT 1
) supplier_company ON true
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND sqlc.narg('sort_asc')::boolean THEN q.id END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND NOT sqlc.narg('sort_asc')::boolean THEN q.id END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND sqlc.narg('sort_asc')::boolean THEN q.ref_enstru_code END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.ref_enstru_code END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'QUANTITY' AND sqlc.narg('sort_asc')::boolean THEN q.quantity END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'QUANTITY' AND NOT sqlc.narg('sort_asc')::boolean THEN q.quantity END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'UNIT_PRICE' AND sqlc.narg('sort_asc')::boolean THEN q.unit_price END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'UNIT_PRICE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.unit_price END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_AVG_UNIT_PRICE' AND sqlc.narg('sort_asc')::boolean THEN q.group_avg_unit_price END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_AVG_UNIT_PRICE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.group_avg_unit_price END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'ZSCORE' AND sqlc.narg('sort_asc')::boolean THEN q.zscore END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'ZSCORE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.zscore END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_SIZE' AND sqlc.narg('sort_asc')::boolean THEN q.group_size END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_SIZE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.group_size END DESC,
    ABS(q.zscore) DESC,
    q.id ASC;

-- name: CountUnitQuantityAnomalies :one
SELECT COUNT(*)
FROM indicators.unit_quantity_anomalies q
WHERE q.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR q.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXISTS (
        SELECT 1 FROM contracts c
        WHERE c.id = q.contract_id
            AND EXTRACT(MONTH FROM c.crdate)::int = ANY(sqlc.arg('month_ids')::int[])
    ))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR q.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR q.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('tru_code')::text IS NULL OR q.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL OR q.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%' OR EXISTS (SELECT 1 FROM company co WHERE co.bin = q.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL OR q.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%' OR EXISTS (SELECT 1 FROM company co WHERE co.bin = q.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR q.id = sqlc.narg('id_search_id')
        OR q.contract_id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(q.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
        OR CAST(q.contract_id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
    )
    AND (sqlc.narg('contract_id_search')::text IS NULL OR CAST(q.contract_id AS TEXT) = sqlc.narg('contract_id_search'))
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM contracts c
        WHERE c.id = q.contract_id
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
                OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ));

-- name: GetUnitQuantityAnomalyForComparison :one
SELECT
    q.id, q.evidence_key, q.evidence, q.contract_id, q.contract_plan_id,
    q.customer_bin,
    COALESCE(customer_company.name_ru, '') AS customer_name,
    COALESCE(customer_company.full_name_ru, '') AS customer_full_name,
    COALESCE(customer_company.name_kk, '') AS customer_name_kk,
    COALESCE(customer_company.full_name_kk, '') AS customer_full_name_kk,
    q.supplier_bin,
    COALESCE(supplier_company.name_ru, '') AS supplier_name,
    COALESCE(supplier_company.full_name_ru, '') AS supplier_full_name,
    COALESCE(supplier_company.name_kk, '') AS supplier_name_kk,
    COALESCE(supplier_company.full_name_kk, '') AS supplier_full_name_kk,
    q.year, q.region_id, q.fakt_trade_name, q.ref_enstru_code, q.ref_enstru_name,
    q.ref_units_code, q.quantity, q.amount, q.unit_price, q.group_avg_unit_price,
    q.group_stddev_unit_price, q.zscore, q.group_size, q.calculated_at
FROM indicators.unit_quantity_anomalies q
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = q.customer_bin
    ORDER BY (year = q.year) DESC, year DESC, pid DESC LIMIT 1
) customer_company ON true
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = q.supplier_bin
    ORDER BY (year = q.year) DESC, year DESC, pid DESC LIMIT 1
) supplier_company ON true
WHERE q.id = sqlc.arg('anomaly_id')::bigint
    AND q.hidden = false
    AND (sqlc.narg('region_ids')::int[] IS NULL OR q.region_id = ANY(sqlc.narg('region_ids')));

-- name: CountUnitQuantityAnomalyComparison :one
SELECT COUNT(*)::bigint
FROM contract_plans cp
INNER JOIN contracts c ON c.id = cp.contract_id
WHERE cp.ref_enstru_code = sqlc.arg('ref_enstru_code')::text
    AND cp.ref_units_code = sqlc.arg('ref_units_code')::text
    AND c.fin_year = sqlc.arg('year')::int
    AND c.id = c.root_id
    AND c.parent_id = 0
    AND c.ref_contract_year_type_id = 1
    AND c.ref_contract_type_id = 1
    AND COALESCE(cp.is_deleted, 0) = 0
    AND COALESCE(cp.is_active, 1) <> 0
    AND cp.count IS NOT NULL AND cp.count > 0
    AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) > 0
    AND (sqlc.narg('region_ids')::int[] IS NULL OR c.region_id = ANY(sqlc.narg('region_ids')));

-- name: ListUnitQuantityAnomalyComparison :many
WITH suspicious AS MATERIALIZED (
    SELECT
        cp.id AS contract_plan_id,
        cp.contract_id,
        (
            COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0)
            / NULLIF(cp.count::numeric, 0)
        )::double precision AS unit_price,
        true AS suspicious
    FROM contract_plans cp
    INNER JOIN contracts c ON c.id = cp.contract_id
    WHERE cp.id = sqlc.arg('target_contract_plan_id')::bigint
        AND cp.contract_id = sqlc.arg('target_contract_id')::bigint
        AND cp.ref_enstru_code = sqlc.arg('ref_enstru_code')::text
        AND cp.ref_units_code = sqlc.arg('ref_units_code')::text
        AND c.fin_year = sqlc.arg('year')::int
        AND c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND COALESCE(cp.is_deleted, 0) = 0
        AND COALESCE(cp.is_active, 1) <> 0
        AND cp.count IS NOT NULL AND cp.count > 0
        AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) > 0
        AND (sqlc.narg('region_ids')::int[] IS NULL OR c.region_id = ANY(sqlc.narg('region_ids')))
),
suspicious_page AS MATERIALIZED (
    SELECT *
    FROM suspicious
    WHERE sqlc.arg('offset_count')::bigint = 0
),
others AS MATERIALIZED (
    SELECT
        cp.id AS contract_plan_id,
        cp.contract_id,
        (
            COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0)
            / NULLIF(cp.count::numeric, 0)
        )::double precision AS unit_price,
        false AS suspicious
    FROM contract_plans cp
    INNER JOIN contracts c ON c.id = cp.contract_id
    WHERE cp.ref_enstru_code = sqlc.arg('ref_enstru_code')::text
        AND cp.ref_units_code = sqlc.arg('ref_units_code')::text
        AND c.fin_year = sqlc.arg('year')::int
        AND (cp.id, cp.contract_id) <> (
            sqlc.arg('target_contract_plan_id')::bigint,
            sqlc.arg('target_contract_id')::bigint
        )
        AND c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND COALESCE(cp.is_deleted, 0) = 0
        AND COALESCE(cp.is_active, 1) <> 0
        AND cp.count IS NOT NULL AND cp.count > 0
        AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) > 0
        AND (sqlc.narg('region_ids')::int[] IS NULL OR c.region_id = ANY(sqlc.narg('region_ids')))
    ORDER BY unit_price DESC, cp.id, cp.contract_id
    LIMIT GREATEST(
        sqlc.arg('limit_count')::bigint - (SELECT COUNT(*) FROM suspicious_page),
        0
    )
    OFFSET GREATEST(
        sqlc.arg('offset_count')::bigint - (SELECT COUNT(*) FROM suspicious),
        0
    )
),
page_ids AS MATERIALIZED (
    SELECT * FROM suspicious_page
    UNION ALL
    SELECT * FROM others
),
page AS MATERIALIZED (
    SELECT
        c.id AS contract_id,
        cp.id AS contract_plan_id,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year AS year,
        COALESCE(cp.ref_enstru_code, '') AS ref_enstru_code,
        COALESCE(cp.ref_units_code, '') AS ref_units_code,
        CASE
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
                THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL THEN TRIM(cp.desc_ru)
            WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL THEN TRIM(cp.extra_desc_ru)
            ELSE ''
        END AS ref_enstru_name,
        cp.count::numeric AS quantity,
        COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) AS amount,
        page_ids.unit_price,
        page_ids.suspicious
    FROM page_ids
    INNER JOIN contract_plans cp
        ON cp.id = page_ids.contract_plan_id
        AND cp.contract_id = page_ids.contract_id
    INNER JOIN contracts c ON c.id = cp.contract_id
)
SELECT
    p.contract_id,
    p.contract_plan_id,
    p.customer_bin,
    COALESCE(customer_company.name_ru, '') AS customer_name,
    COALESCE(customer_company.full_name_ru, '') AS customer_full_name,
    COALESCE(customer_company.name_kk, '') AS customer_name_kk,
    COALESCE(customer_company.full_name_kk, '') AS customer_full_name_kk,
    p.supplier_bin,
    COALESCE(supplier_company.name_ru, '') AS supplier_name,
    COALESCE(supplier_company.full_name_ru, '') AS supplier_full_name,
    COALESCE(supplier_company.name_kk, '') AS supplier_name_kk,
    COALESCE(supplier_company.full_name_kk, '') AS supplier_full_name_kk,
    p.region_id,
    p.year,
    p.ref_enstru_code,
    p.ref_enstru_name,
    p.ref_units_code,
    p.quantity::double precision AS quantity,
    p.amount::double precision AS amount,
    p.unit_price,
    p.suspicious
FROM page p
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = p.customer_bin
    ORDER BY (year = p.year) DESC, year DESC, pid DESC LIMIT 1
) customer_company ON true
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = p.supplier_bin
    ORDER BY (year = p.year) DESC, year DESC, pid DESC LIMIT 1
) supplier_company ON true
ORDER BY suspicious DESC, unit_price DESC, p.contract_plan_id, p.contract_id;

-- name: ProcessUnitQuantityAnomalies :one
WITH plan_items AS (
    SELECT
        c.id AS contract_id,
        cp.id AS contract_plan_id,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year AS year,
        c.fakt_trade_name,
        COALESCE(cp.ref_enstru_code, '') AS ref_enstru_code,
        COALESCE(cp.ref_units_code, '') AS ref_units_code,
        CASE
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL
                AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL THEN TRIM(cp.desc_ru)
            WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL THEN TRIM(cp.extra_desc_ru)
            ELSE ''
        END AS ref_enstru_name,
        cp.count::numeric AS quantity,
        COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) AS amount
    FROM contract_plans cp
    INNER JOIN contracts c ON c.id = cp.contract_id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND COALESCE(cp.ref_enstru_code, '') <> ''
        AND COALESCE(cp.ref_units_code, '') <> ''
        AND COALESCE(cp.is_deleted, 0) = 0
        AND COALESCE(cp.is_active, 1) <> 0
        AND cp.count IS NOT NULL
        AND cp.count > 0
        AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) > 0
),
priced AS (
    SELECT
        *,
        amount / NULLIF(quantity, 0) AS unit_price
    FROM plan_items
),
stats AS (
    SELECT
        ref_enstru_code,
        ref_units_code,
        year,
        COUNT(*)::integer AS group_size,
        AVG(unit_price) AS group_avg_unit_price,
        STDDEV_SAMP(unit_price) AS group_stddev_unit_price
    FROM priced
    GROUP BY ref_enstru_code, ref_units_code, year
),
valid AS (
    SELECT
        md5(CONCAT_WS('|', p.contract_id, p.contract_plan_id)) AS evidence_key,
        p.contract_id,
        p.contract_plan_id,
        p.customer_bin,
        p.supplier_bin,
        p.region_id,
        p.year,
        p.fakt_trade_name,
        p.ref_enstru_code,
        p.ref_enstru_name,
        p.ref_units_code,
        p.quantity,
        p.amount,
        p.unit_price,
        s.group_avg_unit_price,
        s.group_stddev_unit_price,
        ((p.unit_price - s.group_avg_unit_price) / s.group_stddev_unit_price) AS zscore,
        s.group_size
    FROM priced p
    INNER JOIN stats s
        ON s.ref_enstru_code = p.ref_enstru_code
        AND s.ref_units_code = p.ref_units_code
        AND s.year = p.year
    WHERE s.group_size >= sqlc.arg('min_group_size')::integer
        AND s.group_stddev_unit_price > 0
        AND ABS((p.unit_price - s.group_avg_unit_price) / s.group_stddev_unit_price)
            >= sqlc.arg('zscore_threshold')::numeric
),
hidden AS (
    UPDATE indicators.unit_quantity_anomalies q
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (
            SELECT 1
            FROM valid v
            WHERE v.evidence_key = q.evidence_key
        )
    RETURNING q.id
),
inserted AS (
    INSERT INTO indicators.unit_quantity_anomalies (
        evidence_key,
        evidence,
        contract_id,
        contract_plan_id,
        customer_bin,
        supplier_bin,
        year,
        region_id,
        fakt_trade_name,
        ref_enstru_code,
        ref_enstru_name,
        ref_units_code,
        quantity,
        amount,
        unit_price,
        group_avg_unit_price,
        group_stddev_unit_price,
        zscore,
        group_size,
        hidden,
        calculated_at
    )
    SELECT
        v.evidence_key,
        jsonb_build_object(
            'contract_id', v.contract_id,
            'contract_plan_id', v.contract_plan_id,
            'ref_enstru_code', v.ref_enstru_code,
            'ref_enstru_name', v.ref_enstru_name,
            'ref_units_code', v.ref_units_code,
            'plan_quantity', v.quantity,
            'plan_price', v.unit_price,
            'plan_sum', v.amount
        ),
        v.contract_id,
        v.contract_plan_id,
        v.customer_bin,
        v.supplier_bin,
        v.year,
        v.region_id,
        v.fakt_trade_name,
        v.ref_enstru_code,
        v.ref_enstru_name,
        v.ref_units_code,
        v.quantity,
        v.amount,
        v.unit_price,
        v.group_avg_unit_price,
        v.group_stddev_unit_price,
        v.zscore,
        v.group_size,
        false,
        NOW()
    FROM valid v
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        contract_id = EXCLUDED.contract_id,
        contract_plan_id = EXCLUDED.contract_plan_id,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        year = EXCLUDED.year,
        region_id = EXCLUDED.region_id,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        ref_enstru_code = EXCLUDED.ref_enstru_code,
        ref_enstru_name = EXCLUDED.ref_enstru_name,
        ref_units_code = EXCLUDED.ref_units_code,
        quantity = EXCLUDED.quantity,
        amount = EXCLUDED.amount,
        unit_price = EXCLUDED.unit_price,
        group_avg_unit_price = EXCLUDED.group_avg_unit_price,
        group_stddev_unit_price = EXCLUDED.group_stddev_unit_price,
        zscore = EXCLUDED.zscore,
        group_size = EXCLUDED.group_size,
        hidden = false,
        calculated_at = EXCLUDED.calculated_at
    WHERE indicators.unit_quantity_anomalies.evidence IS DISTINCT FROM EXCLUDED.evidence
        OR indicators.unit_quantity_anomalies.quantity IS DISTINCT FROM EXCLUDED.quantity
        OR indicators.unit_quantity_anomalies.amount IS DISTINCT FROM EXCLUDED.amount
        OR indicators.unit_quantity_anomalies.unit_price IS DISTINCT FROM EXCLUDED.unit_price
        OR indicators.unit_quantity_anomalies.group_avg_unit_price IS DISTINCT FROM EXCLUDED.group_avg_unit_price
        OR indicators.unit_quantity_anomalies.group_stddev_unit_price IS DISTINCT FROM EXCLUDED.group_stddev_unit_price
        OR indicators.unit_quantity_anomalies.zscore IS DISTINCT FROM EXCLUDED.zscore
        OR indicators.unit_quantity_anomalies.group_size IS DISTINCT FROM EXCLUDED.group_size
        OR indicators.unit_quantity_anomalies.hidden IS DISTINCT FROM false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM valid)::bigint AS processed_count,
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: GetUnitQuantityAnomaliesLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.unit_quantity_anomalies
WHERE hidden = false;
