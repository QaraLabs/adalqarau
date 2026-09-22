-- name: GetAvailableYearsContractSumIncrease :many
SELECT DISTINCT year
FROM indicators.contract_sum_increase
WHERE hidden = false
ORDER BY year DESC;

-- name: GetAvailableTradeMethodsContractSumIncrease :many
SELECT DISTINCT fakt_trade_name
FROM indicators.contract_sum_increase
WHERE hidden = false AND fakt_trade_name <> ''
ORDER BY fakt_trade_name;

-- name: GetContractDiffs :many
SELECT
    cd.id,
    cd.last_id,
    cd.first_id,
    cd.contract_sum_diff_percent,
    cd.fakt_trade_name,
    cd.customer_bin,
    cd.supplier_bin,
    cd.contract_count,
    cd.first_contract_sum,
    cd.last_contract_sum,
    cd.region_id,
    cd.year,
    COALESCE(cd.last_contract_date::text, '')::text AS last_contract_date
FROM indicators.contract_sum_increase cd
WHERE cd.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR cd.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM cd.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR cd.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR cd.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR cd.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cd.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = cd.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cd.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = cd.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR cd.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cd.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM contracts c WHERE c.id = cd.id
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
                OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'first_id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.first_id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'first_id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.first_id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'last_id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.last_id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'last_id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.last_id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'contract_sum_diff_percent' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.contract_sum_diff_percent END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'contract_sum_diff_percent' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.contract_sum_diff_percent END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.year END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.year END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.region_id END DESC NULLS LAST,
    cd.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetContractDiffsAll :many
SELECT
    cd.id,
    cd.last_id,
    cd.first_id,
    cd.contract_sum_diff_percent,
    cd.fakt_trade_name,
    cd.customer_bin,
    cd.supplier_bin,
    cd.contract_count,
    cd.first_contract_sum,
    cd.last_contract_sum,
    cd.region_id,
    cd.year,
    COALESCE(cd.last_contract_date::text, '')::text AS last_contract_date
FROM indicators.contract_sum_increase cd
WHERE cd.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR cd.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM cd.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR cd.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR cd.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR cd.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cd.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = cd.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cd.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = cd.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR cd.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cd.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM contracts c WHERE c.id = cd.id
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
                OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
ORDER BY cd.id ASC;

-- name: ListContractDiffsExportBatch :many
SELECT
    cd.id,
    cd.last_id,
    cd.first_id,
    cd.contract_sum_diff_percent,
    cd.fakt_trade_name,
    cd.customer_bin,
    cd.supplier_bin,
    cd.contract_count,
    cd.first_contract_sum,
    cd.last_contract_sum,
    cd.region_id,
    cd.year,
    COALESCE(cd.last_contract_date::text, '')::text AS last_contract_date
FROM indicators.contract_sum_increase cd
WHERE cd.id > sqlc.arg('after_id')
    AND cd.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR cd.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM cd.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR cd.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR cd.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR cd.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cd.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = cd.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cd.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = cd.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR cd.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cd.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM contracts c WHERE c.id = cd.id
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
                OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ))
ORDER BY cd.id ASC
LIMIT sqlc.arg('limit_count');

-- name: CountContractDiffs :one
SELECT COUNT(*)
FROM indicators.contract_sum_increase cd
WHERE cd.hidden = false
    AND (cardinality(sqlc.arg('year_ids')::int[]) = 0 OR cd.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (cardinality(sqlc.arg('month_ids')::int[]) = 0 OR EXTRACT(MONTH FROM cd.last_contract_date)::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (cardinality(sqlc.arg('region_ids')::int[]) = 0 OR cd.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (cardinality(sqlc.arg('trade_method_names')::text[]) = 0 OR cd.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_bin_search')::text IS NULL OR cd.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cd.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = cd.customer_bin AND co.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%'))
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cd.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company co WHERE co.bin = cd.supplier_bin AND co.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%'))
    AND (sqlc.narg('supplier_bin_search')::text IS NULL OR cd.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cd.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM contracts c WHERE c.id = cd.id
            AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
                OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
    ));

-- name: GetContractDiffByRootID :one
SELECT
    cd.id,
    cd.last_id,
    cd.first_id,
    cd.contract_sum_diff_percent,
    cd.fakt_trade_name,
    cd.customer_bin,
    cd.supplier_bin,
    cd.contract_count,
    cd.region_id,
    cd.year
FROM indicators.contract_sum_increase cd
WHERE cd.first_id = sqlc.arg('root_contract_id')
    AND cd.hidden = false
LIMIT 1;

-- name: GetContractsByRootID :many
SELECT
    c.contract_id,
    c.contract_sum,
    c.fakt_sum,
    c.root_id,
    c.parent_id,
    c.customer_bin,
    c.supplier_bin,
    c.crdate::text,
    c.last_update_date::text,
    c.fin_year
FROM indicators.contract_sum_increase_contracts c
WHERE c.root_id = sqlc.arg('root_id')
ORDER BY c.contract_id;

-- name: ProcessContractDiffs :one
WITH valid_diffs AS (
    SELECT
        leaf.id AS last_id,
        root.id AS first_id,
        CASE WHEN root.contract_sum != 0
            THEN ((leaf.contract_sum - root.contract_sum) / root.contract_sum) * 100
        END AS contract_sum_diff_percent,
        CASE WHEN root.fakt_sum != 0
            THEN ((leaf.fakt_sum - root.fakt_sum) / root.fakt_sum) * 100
        END AS fakt_sum_diff_percent,
        root.customer_bin,
        root.supplier_bin,
        root.region_id,
        root.fin_year AS year,
        root.fakt_trade_name,
        (SELECT COUNT(*) FROM contracts c WHERE c.root_id = root.id) AS contract_count,
        root.contract_sum AS first_contract_sum,
        leaf.contract_sum AS last_contract_sum,
        leaf.crdate::date AS last_contract_date
    FROM contracts root
    JOIN contracts leaf ON leaf.root_id = root.id
        AND leaf.parent_id IS NOT NULL
        AND leaf.ref_contract_year_type_id = 1
        AND NOT EXISTS (SELECT 1 FROM contracts ic WHERE ic.parent_id = leaf.id)
    WHERE root.parent_id = 0
        AND root.ref_contract_year_type_id = 1
        AND (
            root.contract_sum >= sqlc.arg('sum_threshold')::numeric
            OR root.fakt_sum >= sqlc.arg('sum_threshold')::numeric
        )
        AND CASE WHEN root.contract_sum != 0
            THEN ((leaf.contract_sum - root.contract_sum) / root.contract_sum) * 100
            ELSE 0
        END >= sqlc.arg('percentage_threshold')::numeric
),
root_contracts AS (
    SELECT DISTINCT first_id AS root_id
    FROM valid_diffs
),
contract_chain AS (
    INSERT INTO indicators.contract_sum_increase_contracts (
        root_id,
        contract_id,
        contract_sum,
        fakt_sum,
        parent_id,
        customer_bin,
        supplier_bin,
        crdate,
        last_update_date,
        fin_year
    )
    SELECT
        c.root_id,
        c.id,
        c.contract_sum,
        c.fakt_sum,
        c.parent_id,
        c.customer_bin,
        c.supplier_bin,
        c.crdate,
        c.last_update_date,
        c.fin_year
    FROM contracts c
    JOIN root_contracts rc ON rc.root_id = c.root_id
    ON CONFLICT (root_id, contract_id) DO UPDATE SET
        contract_sum = EXCLUDED.contract_sum,
        fakt_sum = EXCLUDED.fakt_sum,
        parent_id = EXCLUDED.parent_id,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        crdate = EXCLUDED.crdate,
        last_update_date = EXCLUDED.last_update_date,
        fin_year = EXCLUDED.fin_year
    RETURNING contract_id
),
hidden AS (
    UPDATE indicators.contract_sum_increase cd
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (
            SELECT 1 FROM valid_diffs vd
            WHERE vd.last_id = cd.last_id AND vd.first_id = cd.first_id
        )
    RETURNING cd.last_id
),
unhidden AS (
    UPDATE indicators.contract_sum_increase cd
    SET hidden = false
    WHERE hidden = true
        AND EXISTS (
            SELECT 1 FROM valid_diffs vd
            WHERE vd.last_id = cd.last_id AND vd.first_id = cd.first_id
        )
    RETURNING cd.last_id
),
inserted AS (
    INSERT INTO indicators.contract_sum_increase (
        last_id, first_id, contract_sum_diff_percent, fakt_sum_diff_percent,
        calculated_at, customer_bin, supplier_bin, region_id, year, fakt_trade_name, contract_count,
        first_contract_sum, last_contract_sum, last_contract_date, hidden
    )
    SELECT
        last_id, first_id, contract_sum_diff_percent, fakt_sum_diff_percent,
        NOW(), customer_bin, supplier_bin, region_id, year, fakt_trade_name, contract_count,
        first_contract_sum, last_contract_sum, last_contract_date, false
    FROM valid_diffs
    ON CONFLICT (last_id, first_id) DO UPDATE SET
        contract_sum_diff_percent = EXCLUDED.contract_sum_diff_percent,
        fakt_sum_diff_percent = EXCLUDED.fakt_sum_diff_percent,
        calculated_at = EXCLUDED.calculated_at,
        region_id = EXCLUDED.region_id,
        year = EXCLUDED.year,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        contract_count = EXCLUDED.contract_count,
        first_contract_sum = EXCLUDED.first_contract_sum,
        last_contract_sum = EXCLUDED.last_contract_sum,
        last_contract_date = EXCLUDED.last_contract_date,
        hidden = false
    WHERE
        indicators.contract_sum_increase.contract_sum_diff_percent
            IS DISTINCT FROM EXCLUDED.contract_sum_diff_percent OR
        indicators.contract_sum_increase.fakt_sum_diff_percent
            IS DISTINCT FROM EXCLUDED.fakt_sum_diff_percent OR
        indicators.contract_sum_increase.region_id IS DISTINCT FROM EXCLUDED.region_id OR
        indicators.contract_sum_increase.year IS DISTINCT FROM EXCLUDED.year OR
        indicators.contract_sum_increase.fakt_trade_name IS DISTINCT FROM EXCLUDED.fakt_trade_name OR
        indicators.contract_sum_increase.contract_count IS DISTINCT FROM EXCLUDED.contract_count OR
        indicators.contract_sum_increase.first_contract_sum IS DISTINCT FROM EXCLUDED.first_contract_sum OR
        indicators.contract_sum_increase.last_contract_sum IS DISTINCT FROM EXCLUDED.last_contract_sum OR
        indicators.contract_sum_increase.last_contract_date IS DISTINCT FROM EXCLUDED.last_contract_date OR
        indicators.contract_sum_increase.hidden IS DISTINCT FROM false
    RETURNING last_id
)
SELECT
    (SELECT COUNT(*) FROM hidden) AS hidden_count,
    (SELECT COUNT(*) FROM inserted) AS upserted_count;
