-- Appends copy k of a real-data slice to the landing tables of an analytics service base
-- database, to measure build steps at a multiple of today's volume. Run it
-- once per copy, k = 0, 1, ..., K-1; scale_multiply.sh does that. Copy 0 is
-- the slice itself.
--
-- Copy k is the slice with:
--   - every contract, plan, act, payment, tender, and participant identifier,
--     and every non-zero reference to one (root_id, parent_id, trd_buy_id, a
--     plan's rootrecord_id, createdin_act_id and active_act_id, a payment's
--     act_id), offset by k * 1e9, so copies never share an identifier
--     (slice identifiers are below 1e8);
--   - fin_year, pln_point_year, the reference-price year, and every date and
--     time shifted back by (k mod 11) years, so copies spread over eleven
--     years and copies beyond the eleventh make years denser, as growth does;
--   - snapshot hashes mixed with k, so no copy collapses into another;
--   - BINs, names, texts, and amounts unchanged. Company cards are loaded once:
--     the same companies trade every year, as they do in reality.
-- Reference prices are copied once per shifted year (k < 11). Ingestion times
-- are the slice's own. Planned items, the widest table, are copied only for
-- k < plan_copies, so that steps that do not read them can be measured at a
-- multiple that would not fit on disk with them.
--
--   clickhouse-client --host <target> --user procurement --password <password> \
--     --database procurement --multiquery \
--     --param_k=3 --param_src=analytics-par-ch:9000 --param_src_db=procurement \
--     --param_src_user=procurement --param_src_password=<password> \
--     --param_plan_copies=1000 \
--     < src/backend/scripts/analytics/scale_multiply.sql
--
-- The target database must already have the analytics schema: start the analytics service
-- binary against the server once (it migrates on start), or apply
-- internal/analytics/chdb/schema/*.sql in order. Planned items are wide, so the
-- copies run with few threads and small blocks to fit a 4 GiB server.

INSERT INTO contract_snapshots
SELECT * REPLACE (
    id + toInt64({k:UInt32}) * 1000000000 AS id,
    subtractYears(last_update_date, {k:UInt32} % 11) AS last_update_date,
    if({k:UInt32} = 0, snapshot_hash, cityHash64(snapshot_hash, {k:UInt32})) AS snapshot_hash,
    if(root_id != 0, root_id + toInt64({k:UInt32}) * 1000000000, 0) AS root_id,
    if(parent_id != 0, parent_id + toInt64({k:UInt32}) * 1000000000, 0) AS parent_id,
    if(trd_buy_id != 0, trd_buy_id + toInt64({k:UInt32}) * 1000000000, 0) AS trd_buy_id,
    if(fin_year > {k:UInt32} % 11, fin_year - {k:UInt32} % 11, fin_year) AS fin_year,
    subtractYears(crdate, {k:UInt32} % 11) AS crdate,
    subtractYears(sign_date, {k:UInt32} % 11) AS sign_date,
    subtractYears(ec_end_date, {k:UInt32} % 11) AS ec_end_date,
    subtractYears(plan_exec_date, {k:UInt32} % 11) AS plan_exec_date,
    subtractYears(fakt_exec_date, {k:UInt32} % 11) AS fakt_exec_date,
    subtractYears(contract_end_date, {k:UInt32} % 11) AS contract_end_date
)
FROM remote({src:String}, {src_db:String}, 'contract_snapshots', {src_user:String}, {src_password:String})
SETTINGS max_threads = 2, max_block_size = 8192;

INSERT INTO contract_plan_snapshots
SELECT * REPLACE (
    contract_id + toInt64({k:UInt32}) * 1000000000 AS contract_id,
    if({k:UInt32} = 0, snapshot_hash, cityHash64(snapshot_hash, {k:UInt32})) AS snapshot_hash,
    if(id != 0, id + toInt64({k:UInt32}) * 1000000000, 0) AS id,
    if(rootrecord_id != 0, rootrecord_id + toInt64({k:UInt32}) * 1000000000, 0) AS rootrecord_id,
    if(createdin_act_id != 0, createdin_act_id + toInt64({k:UInt32}) * 1000000000, 0) AS createdin_act_id,
    if(active_act_id != 0, active_act_id + toInt64({k:UInt32}) * 1000000000, 0) AS active_act_id,
    if(pln_point_year > {k:UInt32} % 11, pln_point_year - {k:UInt32} % 11, pln_point_year) AS pln_point_year,
    subtractYears(date_create, {k:UInt32} % 11) AS date_create,
    subtractYears(timestamp, {k:UInt32} % 11) AS timestamp
)
FROM remote({src:String}, {src_db:String}, 'contract_plan_snapshots', {src_user:String}, {src_password:String})
WHERE {k:UInt32} < {plan_copies:UInt32}
SETTINGS max_threads = 2, max_block_size = 8192,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864;

INSERT INTO contract_act_snapshots
SELECT * REPLACE (
    contract_id + toInt64({k:UInt32}) * 1000000000 AS contract_id,
    if({k:UInt32} = 0, snapshot_hash, cityHash64(snapshot_hash, {k:UInt32})) AS snapshot_hash,
    if(id != 0, id + toInt64({k:UInt32}) * 1000000000, 0) AS id,
    subtractYears(akt_date, {k:UInt32} % 11) AS akt_date,
    subtractYears(approve_date, {k:UInt32} % 11) AS approve_date,
    subtractYears(revoke_date, {k:UInt32} % 11) AS revoke_date,
    subtractYears(create_date_act, {k:UInt32} % 11) AS create_date_act
)
FROM remote({src:String}, {src_db:String}, 'contract_act_snapshots', {src_user:String}, {src_password:String});

INSERT INTO contract_payment_snapshots
SELECT * REPLACE (
    contract_id + toInt64({k:UInt32}) * 1000000000 AS contract_id,
    if({k:UInt32} = 0, snapshot_hash, cityHash64(snapshot_hash, {k:UInt32})) AS snapshot_hash,
    if(id != 0, id + toInt64({k:UInt32}) * 1000000000, 0) AS id,
    if(act_id != 0, act_id + toInt64({k:UInt32}) * 1000000000, 0) AS act_id,
    subtractYears(pay_date, {k:UInt32} % 11) AS pay_date,
    subtractYears(create_date, {k:UInt32} % 11) AS create_date
)
FROM remote({src:String}, {src_db:String}, 'contract_payment_snapshots', {src_user:String}, {src_password:String});

INSERT INTO tender_snapshots
SELECT * REPLACE (
    trd_buy_id + toInt64({k:UInt32}) * 1000000000 AS trd_buy_id,
    if({k:UInt32} = 0, snapshot_hash, cityHash64(snapshot_hash, {k:UInt32})) AS snapshot_hash
)
FROM remote({src:String}, {src_db:String}, 'tender_snapshots', {src_user:String}, {src_password:String});

INSERT INTO tender_participant_snapshots
SELECT * REPLACE (
    trd_buy_id + toInt64({k:UInt32}) * 1000000000 AS trd_buy_id,
    if({k:UInt32} = 0, snapshot_hash, cityHash64(snapshot_hash, {k:UInt32})) AS snapshot_hash,
    if(id != 0, id + toInt64({k:UInt32}) * 1000000000, 0) AS id,
    subtractYears(date_apply, {k:UInt32} % 11) AS date_apply
)
FROM remote({src:String}, {src_db:String}, 'tender_participant_snapshots', {src_user:String}, {src_password:String});

INSERT INTO companies
SELECT *
FROM remote({src:String}, {src_db:String}, 'companies', {src_user:String}, {src_password:String})
WHERE {k:UInt32} = 0;

INSERT INTO reference_price_snapshots
SELECT * REPLACE (
    if(year > {k:UInt32}, year - {k:UInt32}, year) AS year
)
FROM remote({src:String}, {src_db:String}, 'reference_price_snapshots', {src_user:String}, {src_password:String})
WHERE {k:UInt32} < 11;
