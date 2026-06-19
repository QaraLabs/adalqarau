-- name: GetContracts :many
SELECT
    id,
    contract_number_sys,
    crdate::text,
    last_update_date::text,
    contract_sum,
    fakt_sum,
    root_id,
    parent_id,
    fin_year,
    customer_bin,
    supplier_bin,
    customer_legal_address,
    supplier_legal_address,
    region_id,
    fakt_trade_name,
    fakt_trade_name_kk
FROM contracts
WHERE
    (sqlc.narg('region_ids')::int[] IS NULL OR region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('year')::int IS NULL OR fin_year = sqlc.narg('year'))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'fin_year' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fin_year END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'fin_year' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fin_year END DESC NULLS LAST,
    id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetContractsAll :many
SELECT
    id,
    contract_number_sys,
    crdate::text,
    last_update_date::text,
    contract_sum,
    fakt_sum,
    root_id,
    parent_id,
    fin_year,
    customer_bin,
    supplier_bin,
    customer_legal_address,
    supplier_legal_address,
    region_id,
    fakt_trade_name,
    fakt_trade_name_kk
FROM contracts
WHERE
    (sqlc.narg('region_ids')::int[] IS NULL OR region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('year')::int IS NULL OR fin_year = sqlc.narg('year'))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
ORDER BY id ASC;

-- name: CountContracts :one
SELECT COUNT(*)
FROM contracts
WHERE
    (sqlc.narg('region_ids')::int[] IS NULL OR region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('year')::int IS NULL OR fin_year = sqlc.narg('year'))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')));

-- name: ListRegions :many
SELECT region_id, values
FROM regions;

-- name: ListContractPayments :many
SELECT contract_id, pay_date::text AS pay_date, pay_sum
FROM contract_payments;

-- name: GetLastProcessedID :one
SELECT last_processed_id
FROM cron_info
WHERE entity_type = sqlc.arg('entity_type');

-- name: GetLastSyncTime :one
SELECT last_sync_time
FROM cron_info
WHERE entity_type = sqlc.arg('entity_type');

-- name: UpsertLastSyncTime :exec
INSERT INTO cron_info (entity_type, last_sync_time)
VALUES (sqlc.arg('entity_type'), sqlc.arg('last_sync_time'))
ON CONFLICT (entity_type) DO UPDATE
SET last_sync_time = sqlc.arg('last_sync_time');

-- name: ListContractIDs :many
SELECT id
FROM contracts;

-- name: UpsertLastProcessedID :exec
INSERT INTO cron_info (entity_type, last_processed_id)
VALUES (sqlc.arg('entity_type'), sqlc.arg('last_processed_id'))
ON CONFLICT (entity_type) DO UPDATE
SET last_processed_id = sqlc.arg('last_processed_id');

-- name: InsertAct :exec
INSERT INTO acts (contract_id, type_act)
VALUES (sqlc.arg('contract_id'), sqlc.arg('type_act'))
ON CONFLICT (contract_id, type_act) DO NOTHING;

-- name: UpsertContractPayment :exec
INSERT INTO contract_payments (contract_id, pay_date, pay_sum)
VALUES (sqlc.arg('contract_id'), sqlc.arg('pay_date')::text::timestamp, sqlc.arg('pay_sum'))
ON CONFLICT (contract_id, pay_date)
DO UPDATE SET pay_sum = EXCLUDED.pay_sum;
