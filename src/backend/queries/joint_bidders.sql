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
