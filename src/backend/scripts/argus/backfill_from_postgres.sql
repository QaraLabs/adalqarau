-- One-time import of the procurement facts PostgreSQL already holds.
--
-- The API mirrors every fact it saves to Argus, but only from the moment
-- ARGUS_URL is set. This script copies the history stored before that. Run it
-- once, after the mirror is on and before any module is routed to Argus:
--
--   docker compose exec -T clickhouse clickhouse-client \
--     --user argus --password "$ARGUS_CLICKHOUSE_PASSWORD" --database argus \
--     --param_pg_addr=db:5432 --param_pg_db="$DB_NAME" \
--     --param_pg_user="$DB_USER" --param_pg_password="$DB_PASSWORD" \
--     --param_run=2026_10_14 --multiquery \
--     < src/backend/scripts/argus/backfill_from_postgres.sql
--
-- Each table is streamed straight from PostgreSQL; nothing is staged. `run`
-- names the import: repeating a run with the same name stores nothing new,
-- and a new name imports a complete fresh snapshot of every contract. An
-- imported snapshot competes with mirrored ones by the usual rule (greatest
-- source modification time, then most recently ingested), so importing while
-- the mirror runs is safe.
--
-- A contract and its children share one snapshot hash derived from the run
-- and the contract identifier. Child ordinals are hashes of the child row:
-- they only have to be distinct within one contract.
--
-- PostgreSQL numeric columns arrive as Decimal(38, 19). Money is narrowed to
-- the Decimal(18, 2) the landing tables store. The two rates are converted to
-- Float64 through their text form: a direct conversion divides by 10^19 and
-- turns 1000000 into 1000000.0000000001.
--
-- Reference prices are the exception: their median is not a tiyn amount and is
-- kept with the scale it arrives in.
--
-- PostgreSQL stores plan and participant times without a zone; they are
-- portal local time (Asia/Almaty), the same reading the mirror applies.

INSERT INTO contract_snapshots
SELECT
    id,
    coalesce(toDateTime64(last_update_date, 3, 'UTC'), toDateTime64(0, 3, 'UTC')) AS last_update_date,
    cityHash64('postgres-backfill', {run:String}, id) AS snapshot_hash,
    now64(3) AS ingested_at,
    root_id,
    parent_id,
    coalesce(trd_buy_id, 0),
    trd_buy_number_anno,
    contract_number_sys,
    if(fin_year BETWEEN 0 AND 65535, fin_year, 0),
    if(region_id BETWEEN 0 AND 65535, region_id, 0),
    customer_bin,
    supplier_bin,
    customer_legal_address,
    supplier_legal_address,
    toDecimal64(contract_sum, 2),
    toDecimal64(fakt_sum, 2),
    deleted != 0,
    ref_contract_status_id,
    ref_contract_year_type_id,
    ref_subject_type_id,
    ref_contract_type_id,
    coalesce(ref_contract_cancel_id, 0),
    fakt_trade_name,
    fakt_trade_name_kk,
    ref_contract_status_name,
    ref_contract_status_name_kk,
    ref_contract_cancel_name,
    ref_contract_cancel_name_kk,
    crdate,
    sign_date,
    ec_end_date,
    plan_exec_date,
    fakt_exec_date,
    contract_end_date,
    ref_currency_code,
    toFloat64(toString(exchange_rate))
FROM postgresql({pg_addr:String}, {pg_db:String}, 'contracts', {pg_user:String}, {pg_password:String});

INSERT INTO contract_plan_snapshots
SELECT
    contract_id,
    cityHash64('postgres-backfill', {run:String}, contract_id) AS snapshot_hash,
    toUInt32(cityHash64(id) % 4294967296) AS ordinal,
    now64(3) AS ingested_at,
    id,
    coalesce(rootrecord_id, 0),
    coalesce(ref_trade_methods_id, 0),
    coalesce(ref_enstru_code, ''),
    coalesce(ref_units_code, ''),
    coalesce(code_gu, ''),
    coalesce(count, 0),
    toDecimal64(price, 2),
    toDecimal64(coalesce(amount, 0), 2),
    toDecimal64(coalesce(sum1, 0), 2),
    toDecimal64(coalesce(prepayment, 0), 2),
    coalesce(ref_months_id, 0),
    coalesce(ref_pln_point_status_id, 0),
    coalesce(ref_subject_type_id, 0),
    coalesce(ref_enstru_id, 0),
    coalesce(ref_point_type_id, 0),
    coalesce(ref_justification_id, 0),
    coalesce(ref_amendment_agreem_type_id, 0),
    coalesce(ref_amendm_agreem_justif_id, 0),
    coalesce(createdin_act_id, 0),
    coalesce(active_act_id, 0),
    -- Rows written before the flags were ingested have none; PostgreSQL
    -- queries read a missing flag as active and not deleted.
    coalesce(is_active, 1) != 0,
    coalesce(is_deleted, 0) != 0,
    if(coalesce(pln_point_year, 0) BETWEEN 0 AND 65535, coalesce(pln_point_year, 0), 0),
    coalesce(desc_ru, ''),
    coalesce(extra_desc_ru, ''),
    coalesce(desc_kk, ''),
    coalesce(extra_desc_kk, ''),
    coalesce(supply_date_ru, ''),
    toDateTime(toString(toDateTime(date_create, 'UTC')), 'Asia/Almaty'),
    toDateTime(toString(toDateTime(timestamp, 'UTC')), 'Asia/Almaty')
FROM postgresql({pg_addr:String}, {pg_db:String}, 'contract_plans', {pg_user:String}, {pg_password:String});

INSERT INTO contract_act_snapshots
SELECT
    contract_id,
    cityHash64('postgres-backfill', {run:String}, contract_id) AS snapshot_hash,
    -- Acts and payments may lack an identifier, so the whole row identifies them.
    toUInt32(cityHash64(toString(tuple(id, type_act, number_act, approve_date, akt_date))) % 4294967296) AS ordinal,
    now64(3) AS ingested_at,
    coalesce(id, 0),
    toInt64OrZero(type_act),
    number_act,
    status_id,
    status_name_ru,
    status_name_kk,
    is_deleted != 0,
    day_overdue,
    toDecimal64(sum_avans, 2),
    toDecimal64(sum_beginning, 2),
    toDecimal64(sum_fine, 2),
    toDecimal64(sum_previously, 2),
    akt_date,
    approve_date,
    revoke_date,
    create_date_act
FROM postgresql({pg_addr:String}, {pg_db:String}, 'acts', {pg_user:String}, {pg_password:String});

INSERT INTO contract_payment_snapshots
SELECT
    contract_id,
    cityHash64('postgres-backfill', {run:String}, contract_id) AS snapshot_hash,
    toUInt32(cityHash64(toString(tuple(id, act_id, pay_date, pay_sum))) % 4294967296) AS ordinal,
    now64(3) AS ingested_at,
    coalesce(id, 0),
    coalesce(act_id, 0),
    toDecimal64(pay_sum, 2),
    currency,
    toFloat64(toString(rate)),
    pay_date,
    create_date
FROM postgresql({pg_addr:String}, {pg_db:String}, 'contract_payments', {pg_user:String}, {pg_password:String});

INSERT INTO companies
SELECT
    bin,
    pid,
    now64(3) AS ingested_at,
    name_ru,
    coalesce(full_name_ru, ''),
    coalesce(name_kk, ''),
    coalesce(full_name_kk, ''),
    coalesce(email, ''),
    coalesce(phone, ''),
    coalesce(website, ''),
    coalesce(country_code, ''),
    coalesce(qvazi, 0) != 0,
    coalesce(customer, 0) != 0,
    coalesce(organizer, 0) != 0,
    coalesce(mark_national_company, 0) != 0,
    coalesce(supplier, 0) != 0,
    if(year BETWEEN 0 AND 65535, year, 0),
    toInt32OrZero(coalesce(type_supplier, ''))
FROM postgresql({pg_addr:String}, {pg_db:String}, 'company', {pg_user:String}, {pg_password:String})
WHERE bin != '';

-- One snapshot per tender. The header is written after the participants,
-- like the mirror does, so an interrupted run leaves no tender pointing at a
-- half-written list.
INSERT INTO tender_participant_snapshots
SELECT
    trd_buy_id,
    cityHash64('postgres-backfill', {run:String}, trd_buy_id) AS snapshot_hash,
    toUInt32(cityHash64(id) % 4294967296) AS ordinal,
    now64(3) AS ingested_at,
    id,
    supplier_id,
    supplier_bin,
    supplier_name,
    coalesce(supplier_full_name, ''),
    toDateTime(toString(toDateTime(date_apply, 'UTC')), 'Asia/Almaty')
FROM postgresql({pg_addr:String}, {pg_db:String}, 'tender_participants', {pg_user:String}, {pg_password:String});

INSERT INTO tender_snapshots
SELECT
    trd_buy_id,
    cityHash64('postgres-backfill', {run:String}, trd_buy_id) AS snapshot_hash,
    now64(3) AS ingested_at,
    toUInt32(count()) AS participant_count
FROM postgresql({pg_addr:String}, {pg_db:String}, 'tender_participants', {pg_user:String}, {pg_password:String})
GROUP BY trd_buy_id;

-- Reference prices. Indicators read the median and the number of records of
-- a price report, so those are imported and the records themselves stay in
-- PostgreSQL. A price has no source modification time: the most recently
-- ingested one is current. A report the collector saves while this statement
-- runs is mirrored first and could be overtaken by the older row read here;
-- the collector only adds years it does not have, so that does not happen in
-- practice, and running the script again settles it.
INSERT INTO reference_price_snapshots
SELECT
    ref_enstru_code,
    ref_units_code,
    year,
    cityHash64('postgres-backfill', {run:String}, ref_enstru_code, ref_units_code, year) AS snapshot_hash,
    now64(3) AS ingested_at,
    JSONArrayLength(data),
    coalesce(median_price, 0)
FROM postgresql({pg_addr:String}, {pg_db:String}, 'enstru_price_data', {pg_user:String}, {pg_password:String})
WHERE year BETWEEN 1 AND 65535;

-- Score history. Builds append to it from their first publish on; this
-- carries over what PostgreSQL recorded before. PostgreSQL keeps no region on
-- a history row, so each row takes its contract's current region, which is
-- also what PostgreSQL filters by. History has no snapshot to deduplicate on,
-- so the statement imports nothing once any imported row exists.
INSERT INTO suspicious_contract_score_history
SELECT
    h.contract_id,
    toDateTime64(h.calculated_at, 3, 'UTC'),
    'postgres-backfill' AS build_id,
    if(c.region_id BETWEEN 0 AND 65535, c.region_id, 0),
    h.score,
    h.risk_level,
    h.algorithm_version
FROM postgresql({pg_addr:String}, {pg_db:String}, 'suspicious_contract_score_history', {pg_user:String}, {pg_password:String}) AS h
INNER JOIN (
    SELECT id, region_id
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'contracts', {pg_user:String}, {pg_password:String})
) AS c ON c.id = h.contract_id
WHERE (SELECT count() FROM suspicious_contract_score_history WHERE build_id = 'postgres-backfill') = 0
SETTINGS join_algorithm = 'grace_hash';
