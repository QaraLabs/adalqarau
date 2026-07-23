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

-- name: ListContractsExportBatch :many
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
FROM contracts c
WHERE c.id > sqlc.arg('after_id')
    AND (sqlc.narg('region_ids')::int[] IS NULL OR c.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('year')::int IS NULL OR c.fin_year = sqlc.narg('year'))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR c.trade_method_id = (SELECT tm.id FROM ref_trade_methods tm WHERE tm.name = sqlc.narg('trade_method_name')))
ORDER BY c.id ASC
LIMIT sqlc.arg('limit_count');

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

-- name: ListContractPaymentsExportBatch :many
SELECT p.contract_id, p.pay_date::text AS pay_date, p.pay_sum
FROM contract_payments p
INNER JOIN contracts c ON c.id = p.contract_id
WHERE (p.contract_id, p.pay_date) > (
        sqlc.arg('after_contract_id')::bigint,
        sqlc.arg('after_pay_date')::text::timestamptz
    )
    AND (sqlc.narg('region_ids')::int[] IS NULL OR c.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('year')::int IS NULL OR c.fin_year = sqlc.narg('year'))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR c.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
ORDER BY p.contract_id ASC, p.pay_date ASC
LIMIT sqlc.arg('limit_count');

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

-- name: ListContractsWithoutRegion :many
SELECT id, customer_legal_address
FROM contracts
WHERE region_id = 0 AND id > sqlc.arg('after_id')
ORDER BY id
LIMIT sqlc.arg('limit_count');

-- name: UpdateContractRegionIDs :execrows
UPDATE contracts AS c
SET region_id = updates.region_id
FROM (
    SELECT
        unnest(sqlc.arg('contract_ids')::bigint[]) AS id,
        unnest(sqlc.arg('region_ids')::int[]) AS region_id
) AS updates
WHERE c.id = updates.id AND c.region_id = 0;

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

-- name: UpsertContractsFromJSON :exec
INSERT INTO contracts (
    id,
    contract_sum,
    fakt_sum,
    root_id,
    parent_id,
    customer_bin,
    supplier_bin,
    crdate,
    last_update_date,
    fin_year,
    ref_contract_year_type_id,
    ref_contract_status_id,
    ref_subject_type_id,
    ref_contract_type_id,
    organizer,
    contract_number_sys,
    supplier_legal_address,
    customer_legal_address,
    region_id,
    fakt_trade_name,
    fakt_trade_name_kk,
    trd_buy_id,
    trd_buy_number_anno
)
SELECT
    d.id,
    d.contract_sum,
    d.fakt_sum,
    d.root_id,
    d.parent_id,
    d.customer_bin,
    d.supplier_bin,
    NULLIF(d.crdate, '')::timestamp,
    NULLIF(d.last_update_date, '')::timestamp,
    d.fin_year,
    d.ref_contract_year_type_id,
    d.ref_contract_status_id,
    d.ref_subject_type_id,
    d.ref_contract_type_id,
    d.organizer,
    d.contract_number_sys,
    d.supplier_legal_address,
    d.customer_legal_address,
    d.region_id,
    d.fakt_trade_name,
    d.fakt_trade_name_kk,
    NULLIF(d.trd_buy_id, 0),
    d.trd_buy_number_anno
FROM jsonb_to_recordset(sqlc.arg('contracts')::text::jsonb) AS d(
    id BIGINT,
    contract_sum NUMERIC,
    fakt_sum NUMERIC,
    root_id BIGINT,
    parent_id BIGINT,
    customer_bin TEXT,
    supplier_bin TEXT,
    crdate TEXT,
    last_update_date TEXT,
    fin_year INT,
    ref_contract_year_type_id BIGINT,
    ref_contract_status_id BIGINT,
    ref_subject_type_id BIGINT,
    ref_contract_type_id BIGINT,
    organizer BOOLEAN,
    contract_number_sys TEXT,
    supplier_legal_address TEXT,
    customer_legal_address TEXT,
    region_id INT,
    fakt_trade_name TEXT,
    fakt_trade_name_kk TEXT,
    trd_buy_id BIGINT,
    trd_buy_number_anno TEXT
)
ON CONFLICT (id) DO UPDATE SET
    contract_sum = EXCLUDED.contract_sum,
    fakt_sum = EXCLUDED.fakt_sum,
    root_id = EXCLUDED.root_id,
    parent_id = EXCLUDED.parent_id,
    customer_bin = EXCLUDED.customer_bin,
    supplier_bin = EXCLUDED.supplier_bin,
    crdate = EXCLUDED.crdate,
    last_update_date = EXCLUDED.last_update_date,
    fin_year = EXCLUDED.fin_year,
    ref_contract_year_type_id = EXCLUDED.ref_contract_year_type_id,
    ref_contract_status_id = EXCLUDED.ref_contract_status_id,
    ref_subject_type_id = EXCLUDED.ref_subject_type_id,
    ref_contract_type_id = EXCLUDED.ref_contract_type_id,
    organizer = EXCLUDED.organizer,
    contract_number_sys = EXCLUDED.contract_number_sys,
    supplier_legal_address = EXCLUDED.supplier_legal_address,
    customer_legal_address = EXCLUDED.customer_legal_address,
    region_id = EXCLUDED.region_id,
    fakt_trade_name = EXCLUDED.fakt_trade_name,
    fakt_trade_name_kk = EXCLUDED.fakt_trade_name_kk,
    trd_buy_id = EXCLUDED.trd_buy_id,
    trd_buy_number_anno = EXCLUDED.trd_buy_number_anno
WHERE (
    contracts.contract_sum,
    contracts.fakt_sum,
    contracts.root_id,
    contracts.parent_id,
    contracts.customer_bin,
    contracts.supplier_bin,
    contracts.crdate,
    contracts.last_update_date,
    contracts.fin_year,
    contracts.ref_contract_year_type_id,
    contracts.ref_contract_status_id,
    contracts.ref_subject_type_id,
    contracts.ref_contract_type_id,
    contracts.organizer,
    contracts.contract_number_sys,
    contracts.supplier_legal_address,
    contracts.customer_legal_address,
    contracts.region_id,
    contracts.fakt_trade_name,
    contracts.fakt_trade_name_kk,
    contracts.trd_buy_id,
    contracts.trd_buy_number_anno
) IS DISTINCT FROM (
    EXCLUDED.contract_sum,
    EXCLUDED.fakt_sum,
    EXCLUDED.root_id,
    EXCLUDED.parent_id,
    EXCLUDED.customer_bin,
    EXCLUDED.supplier_bin,
    EXCLUDED.crdate,
    EXCLUDED.last_update_date,
    EXCLUDED.fin_year,
    EXCLUDED.ref_contract_year_type_id,
    EXCLUDED.ref_contract_status_id,
    EXCLUDED.ref_subject_type_id,
    EXCLUDED.ref_contract_type_id,
    EXCLUDED.organizer,
    EXCLUDED.contract_number_sys,
    EXCLUDED.supplier_legal_address,
    EXCLUDED.customer_legal_address,
    EXCLUDED.region_id,
    EXCLUDED.fakt_trade_name,
    EXCLUDED.fakt_trade_name_kk,
    EXCLUDED.trd_buy_id,
    EXCLUDED.trd_buy_number_anno
);

-- name: UpsertCompaniesFromJSON :exec
INSERT INTO company (
    pid,
    bin,
    name_ru,
    full_name_ru,
    name_kk,
    full_name_kk,
    email,
    phone,
    website,
    country_code,
    qvazi,
    customer,
    organizer,
    mark_national_company,
    year,
    supplier,
    type_supplier
)
SELECT
    d.pid,
    d.bin,
    d.name_ru,
    d.full_name_ru,
    d.name_kk,
    d.full_name_kk,
    d.email,
    d.phone,
    d.website,
    d.country_code,
    d.qvazi,
    d.customer,
    d.organizer,
    d.mark_national_company,
    d.year,
    d.supplier,
    d.type_supplier
FROM jsonb_to_recordset(sqlc.arg('companies')::text::jsonb) AS d(
    pid BIGINT,
    bin TEXT,
    name_ru TEXT,
    full_name_ru TEXT,
    name_kk TEXT,
    full_name_kk TEXT,
    email TEXT,
    phone TEXT,
    website TEXT,
    country_code TEXT,
    qvazi INT,
    customer INT,
    organizer INT,
    mark_national_company INT,
    year INT,
    supplier INT,
    type_supplier TEXT
)
ON CONFLICT (pid) DO UPDATE SET
    bin = EXCLUDED.bin,
    name_ru = EXCLUDED.name_ru,
    full_name_ru = EXCLUDED.full_name_ru,
    name_kk = EXCLUDED.name_kk,
    full_name_kk = EXCLUDED.full_name_kk,
    email = EXCLUDED.email,
    phone = EXCLUDED.phone,
    website = EXCLUDED.website,
    country_code = EXCLUDED.country_code,
    qvazi = EXCLUDED.qvazi,
    customer = EXCLUDED.customer,
    organizer = EXCLUDED.organizer,
    mark_national_company = EXCLUDED.mark_national_company,
    year = EXCLUDED.year,
    supplier = EXCLUDED.supplier,
    type_supplier = EXCLUDED.type_supplier;

-- name: UpsertActsFromJSON :exec
INSERT INTO acts (contract_id, type_act)
SELECT contract_id, type_act
FROM jsonb_to_recordset(sqlc.arg('acts')::text::jsonb) AS x(
    contract_id BIGINT,
    type_act TEXT
)
ON CONFLICT (contract_id, type_act) DO NOTHING;

-- name: UpsertContractPaymentsFromJSON :exec
INSERT INTO contract_payments (contract_id, pay_date, pay_sum)
SELECT d.contract_id, d.pay_date::timestamp, d.pay_sum
FROM jsonb_to_recordset(sqlc.arg('payments')::text::jsonb) AS d(
    contract_id BIGINT,
    pay_date TEXT,
    pay_sum NUMERIC
)
WHERE NULLIF(TRIM(d.pay_date), '') IS NOT NULL
ON CONFLICT (contract_id, pay_date)
DO UPDATE SET pay_sum = EXCLUDED.pay_sum
WHERE contract_payments.pay_sum IS DISTINCT FROM EXCLUDED.pay_sum;

-- name: UpsertContractPlansFromJSON :exec
INSERT INTO contract_plans (
    id,
    contract_id,
    rootrecord_id,
    ref_trade_methods_id,
    ref_units_code,
    code_gu,
    count,
    price,
    amount,
    ref_months_id,
    ref_pln_point_status_id,
    ref_subject_type_id,
    ref_enstru_code,
    ref_enstru_id,
    date_create,
    timestamp,
    ref_point_type_id,
    desc_ru,
    extra_desc_ru,
    desc_kk,
    extra_desc_kk,
    sum1,
    supply_date_ru,
    prepayment,
    ref_justification_id,
    ref_amendment_agreem_type_id,
    createdin_act_id,
    is_active,
    active_act_id,
    is_deleted,
    pln_point_year,
    ref_amendm_agreem_justif_id
)
SELECT
    d.id,
    d.contract_id,
    d.rootrecord_id,
    d.ref_trade_methods_id,
    d.ref_units_code,
    d.code_gu,
    d.count,
    d.price,
    d.amount,
    d.ref_months_id,
    d.ref_pln_point_status_id,
    d.ref_subject_type_id,
    d.ref_enstru_code,
    d.ref_enstru_id,
    NULLIF(d.date_create, '')::timestamp,
    NULLIF(d.timestamp, '')::timestamp,
    d.ref_point_type_id,
    d.desc_ru,
    d.extra_desc_ru,
    d.desc_kk,
    d.extra_desc_kk,
    d.sum1,
    d.supply_date_ru,
    d.prepayment,
    d.ref_justification_id,
    d.ref_amendment_agreem_type_id,
    d.createdin_act_id,
    d.is_active,
    d.active_act_id,
    d.is_deleted,
    d.pln_point_year,
    d.ref_amendm_agreem_justif_id
FROM jsonb_to_recordset(sqlc.arg('plans')::text::jsonb) AS d(
    id BIGINT,
    contract_id BIGINT,
    rootrecord_id BIGINT,
    ref_trade_methods_id BIGINT,
    ref_units_code TEXT,
    code_gu TEXT,
    count DOUBLE PRECISION,
    price NUMERIC,
    amount NUMERIC,
    ref_months_id BIGINT,
    ref_pln_point_status_id BIGINT,
    ref_subject_type_id BIGINT,
    ref_enstru_code TEXT,
    ref_enstru_id BIGINT,
    date_create TEXT,
    timestamp TEXT,
    ref_point_type_id BIGINT,
    desc_ru TEXT,
    extra_desc_ru TEXT,
    desc_kk TEXT,
    extra_desc_kk TEXT,
    sum1 NUMERIC,
    supply_date_ru TEXT,
    prepayment NUMERIC,
    ref_justification_id BIGINT,
    ref_amendment_agreem_type_id BIGINT,
    createdin_act_id BIGINT,
    is_active INT,
    active_act_id BIGINT,
    is_deleted INT,
    pln_point_year INT,
    ref_amendm_agreem_justif_id BIGINT
)
ON CONFLICT (id, contract_id) DO UPDATE SET
    rootrecord_id = EXCLUDED.rootrecord_id,
    ref_trade_methods_id = EXCLUDED.ref_trade_methods_id,
    ref_units_code = EXCLUDED.ref_units_code,
    code_gu = EXCLUDED.code_gu,
    count = EXCLUDED.count,
    price = EXCLUDED.price,
    amount = EXCLUDED.amount,
    ref_months_id = EXCLUDED.ref_months_id,
    ref_pln_point_status_id = EXCLUDED.ref_pln_point_status_id,
    ref_subject_type_id = EXCLUDED.ref_subject_type_id,
    ref_enstru_code = EXCLUDED.ref_enstru_code,
    ref_enstru_id = EXCLUDED.ref_enstru_id,
    date_create = EXCLUDED.date_create,
    timestamp = EXCLUDED.timestamp,
    ref_point_type_id = EXCLUDED.ref_point_type_id,
    desc_ru = EXCLUDED.desc_ru,
    extra_desc_ru = EXCLUDED.extra_desc_ru,
    desc_kk = EXCLUDED.desc_kk,
    extra_desc_kk = EXCLUDED.extra_desc_kk,
    sum1 = EXCLUDED.sum1,
    supply_date_ru = EXCLUDED.supply_date_ru,
    prepayment = EXCLUDED.prepayment,
    ref_justification_id = EXCLUDED.ref_justification_id,
    ref_amendment_agreem_type_id = EXCLUDED.ref_amendment_agreem_type_id,
    createdin_act_id = EXCLUDED.createdin_act_id,
    is_active = EXCLUDED.is_active,
    active_act_id = EXCLUDED.active_act_id,
    is_deleted = EXCLUDED.is_deleted,
    pln_point_year = EXCLUDED.pln_point_year,
    ref_amendm_agreem_justif_id = EXCLUDED.ref_amendm_agreem_justif_id;

-- name: UpsertTenderParticipantsFromJSON :exec
INSERT INTO tender_participants (
    id,
    trd_buy_id,
    supplier_id,
    supplier_bin,
    supplier_name,
    supplier_full_name,
    date_apply
)
SELECT
    d.id,
    d.trd_buy_id,
    d.supplier_id,
    d.supplier_bin,
    d.supplier_name,
    d.supplier_full_name,
    NULLIF(d.date_apply, '')::timestamp
FROM jsonb_to_recordset(sqlc.arg('participants')::text::jsonb) AS d(
    id BIGINT,
    trd_buy_id BIGINT,
    supplier_id BIGINT,
    supplier_bin TEXT,
    supplier_name TEXT,
    supplier_full_name TEXT,
    date_apply TEXT
)
ON CONFLICT (id) DO UPDATE SET
    trd_buy_id = EXCLUDED.trd_buy_id,
    supplier_id = EXCLUDED.supplier_id,
    supplier_bin = EXCLUDED.supplier_bin,
    supplier_name = EXCLUDED.supplier_name,
    supplier_full_name = EXCLUDED.supplier_full_name,
    date_apply = EXCLUDED.date_apply;
