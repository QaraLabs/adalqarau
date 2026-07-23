# PostgreSQL storage tuning rollout

This change is based on the PostgreSQL 18.4 production snapshot from July 2026: an 82 GB database on a 6 CPU, 8 GB host, 5.80 TB of accumulated WAL, 3,772 requested checkpoints, 68,913 temporary files totaling 14 TB, and approximately 2.01 GB in five exact duplicate indexes.

It does not remove low-scan nonduplicate indexes. It does not delete rows, rewrite tables, run `VACUUM FULL`, or introduce another database.

## Changes

The concurrent migration removes only these validated redundant indexes:

| Removed | Retained authority |
| --- | --- |
| `public.idx_tender_participants_trd_supplier` | `public.idx_tender_participants_trd_buy_bin_suspicious` |
| `public.idx_contract_payments_contract_id_pay_date` | primary key |
| `public.idx_acts_contract_id_type_act` | primary key |
| `public.idx_ref_enstru_registry_code` | unique constraint |
| `public.idx_enstru_price_data_lookup` | unique constraint |

Before any drop, the migration verifies the table, key order, access method, validity/readiness, operator classes, collations, sort options, retained index, and constraint ownership. An absent redundant index is accepted as the forward state, so a partially completed `NO TRANSACTION` migration can be retried. A mismatched or constraint-owned index stops the migration before removal. The Down path intentionally does not recreate duplicate indexes; application rollback and database forward repair are separate operations.

The following measured large or write-heavy tables receive lower per-table vacuum/analyze scale factors:

- `partnerships.partnership_intensity_years`
- `indicators.anomalous_prices`
- `partnerships.joint_bidders_2_years`
- `partnerships.joint_bidders_3_years`
- `public.company`
- `public.contract_plans`
- `public.contracts`
- `public.tender_participant_sync_queue`
- `public.analytics_company_indicator_counts`
- `public.analytics_company_indicator_yearly_counts`

The checked-in PostgreSQL configuration files set `wal_compression = pglz`, a 15-minute checkpoint interval, an 8 GB/2 GB maximum/minimum WAL checkpoint target, a 64 MB temporary-file logging threshold, and three autovacuum workers. `pglz` avoids optional codec assumptions. `max_wal_size` is a soft checkpoint target, not a disk-usage bound: heavy write bursts, replication slots, failed archiving, and delayed checkpoints can make `pg_wal` substantially larger.

## Preflight

Run the bounded locked migrator only after confirming that no schema deployment is concurrently changing these tables or indexes. Preserve the output of these checks with the rollout record:

```sql
SELECT version();

SELECT name, setting, unit, context, source, sourcefile, pending_restart
FROM pg_settings
WHERE name IN (
    'wal_compression',
    'checkpoint_timeout',
    'max_wal_size',
    'min_wal_size',
    'log_temp_files',
    'autovacuum_max_workers'
)
ORDER BY name;

SELECT sourcefile, sourceline, name, setting, applied, error
FROM pg_file_settings
WHERE name IN (
    'wal_compression',
    'checkpoint_timeout',
    'max_wal_size',
    'min_wal_size',
    'log_temp_files',
    'autovacuum_max_workers'
)
ORDER BY sourcefile, sourceline;
```

PostgreSQL 18.4 reports `autovacuum_max_workers`, `checkpoint_timeout`, `max_wal_size`, and `min_wal_size` with `sighup` context; `wal_compression` and `log_temp_files` have `superuser` context and accept configuration reload. PostgreSQL 18 separates the restart-time capacity into `autovacuum_worker_slots`; the configured three workers fit within its default capacity. PostgreSQL 17 and older treat `autovacuum_max_workers` as a startup parameter, so older major versions must not use this reload assumption.

Capture current index sizes, relation options, checkpoint counters, WAL counters, and temporary-file counters before rollout. In addition, preserve the output of these capacity and retention checks:

```sql
SELECT count(*) AS wal_files, pg_size_pretty(sum(size)) AS current_pg_wal_size
FROM pg_ls_waldir();

SELECT slot_name, slot_type, active, restart_lsn, wal_status, safe_wal_size,
       pg_size_pretty(pg_wal_lsn_diff(pg_current_wal_lsn(), restart_lsn)) AS retained_wal
FROM pg_replication_slots
ORDER BY slot_name;

SELECT archived_count, failed_count, last_archived_wal, last_archived_time,
       last_failed_wal, last_failed_time
FROM pg_stat_archiver;

SELECT wal_bytes, wal_fpi, wal_records, stats_reset
FROM pg_stat_wal;
```

Measure `pg_stat_wal.wal_bytes` deltas across a representative peak write interval, and record filesystem free bytes plus the actual `PGDATA/pg_wal` bytes from the database host. The capacity calculation must include current `pg_wal`, peak WAL generation through at least one 15-minute checkpoint interval, replication-slot retention, archive backlog or failure growth, and the normal non-WAL disk-growth reserve. Abort if PostgreSQL is not major 18, `pg_file_settings` reports an error, any retained authority is absent or invalid, a slot has unexplained retention or unsafe status, archiving is failing or behind, the measured peak calculation does not fit with operational free-disk headroom, or another DDL rollout is active. Do not treat 8 GB as a maximum possible `pg_wal` size.

## Integration dependency

This branch checks in the target files and migrations but does not activate PostgreSQL configuration during deployment. Rollout depends on the activation workflow from `perf/postgres-observability`, including `.github/scripts/activate-postgres-config.sh` and the backend deployment steps that invoke it before the migrator. Do not deploy this branch by itself and claim the storage settings are active.

On the final integration branch, extend that existing script's managed-setting reload, restart, and final-verification queries with all six storage settings, and keep both backend workflows calling the single activation step before migrations. The integrated workflow must fail closed on configuration errors, unexpected active values, or `pending_restart`; do not add a second activation implementation.

## Rollout

1. From the final integration branch, run the observability branch's PostgreSQL configuration activation workflow. Copying or deploying the files from this branch alone does not change the running server. The integrated activation must update the path currently mounted by the database, reject `pg_file_settings` errors, reload, perform a controlled restart if any separately managed postmaster setting is pending, and verify active values and `pending_restart` before migrations run.
2. Do not replace the host directory behind a live bind mount and assume the container sees the new inode. If the live mounted file cannot be updated in place, use controlled database-container recreation to remount it and confirm application health.
3. Run the repository's bounded advisory-locked migrator. Its configured overall, DDL-lock, and statement timeouts bound each rollout; the repository defaults are 10 minutes, 30 seconds, and 5 minutes respectively. A timeout or partial completion is repaired by rerunning the same migration after resolving the blocker.
4. Verify all settings, index state, and table options before marking rollout complete. Deployment must fail closed if activation or verification is skipped or unsuccessful.

Do not use `VACUUM FULL` as part of this rollout. The lower table thresholds affect future automatic maintenance; they do not promise immediate filesystem reclamation of existing heap bloat.

## Verification

Expected active values in `pg_settings` are:

| Setting | Expected setting | Unit |
| --- | ---: | --- |
| `wal_compression` | `pglz` | |
| `checkpoint_timeout` | `900` | `s` |
| `max_wal_size` | `8192` | `MB` |
| `min_wal_size` | `2048` | `MB` |
| `log_temp_files` | `65536` | `kB` |
| `autovacuum_max_workers` | `3` | |

After activation, `pending_restart` must be false for all six. On PostgreSQL 18.4 these values are reloadable, including `autovacuum_max_workers` while it remains within `autovacuum_worker_slots`; any pending restart is an activation failure or evidence of another postmaster-setting change that must be resolved before completion.

```sql
SELECT index_name, to_regclass('public.' || index_name) AS redundant_index
FROM unnest(ARRAY[
    'idx_tender_participants_trd_supplier',
    'idx_contract_payments_contract_id_pay_date',
    'idx_acts_contract_id_type_act',
    'idx_ref_enstru_registry_code',
    'idx_enstru_price_data_lookup'
]) AS index_name;

SELECT n.nspname, c.relname, c.reloptions
FROM pg_class c
JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE (n.nspname, c.relname) IN (
    ('partnerships', 'partnership_intensity_years'),
    ('indicators', 'anomalous_prices'),
    ('partnerships', 'joint_bidders_2_years'),
    ('partnerships', 'joint_bidders_3_years'),
    ('public', 'company'),
    ('public', 'contract_plans'),
    ('public', 'contracts'),
    ('public', 'tender_participant_sync_queue'),
    ('public', 'analytics_company_indicator_counts'),
    ('public', 'analytics_company_indicator_yearly_counts')
)
ORDER BY n.nspname, c.relname;
```

Every `redundant_index` value must be null. Verify the primary keys, unique constraints, and retained tender-participant index remain valid and ready through `pg_constraint` and `pg_index`.

For at least seven representative days, compare requested versus timed checkpoints, actual `pg_wal` bytes, peak WAL generation, slot-retained WAL, archiver backlog/failures, WAL bytes/full-page images, temporary file count/bytes, autovacuum/analyze timestamps, dead tuples, database CPU, request latency, and replica/recovery behavior. Before rollout, define the accepted recovery/replay-time objective from the service's operational recovery requirement; exercise the representative recovery procedure after rollout and reject the tuning if measured recovery exceeds that objective or available disk headroom. A temporary-file log entry is diagnostic evidence, not permission to increase global `work_mem`.

## Forward repair and rollback

- If catalog validation fails, do not rename or drop the unexpected index. Repair the retained primary key, unique constraint, or retained exact index through a separately reviewed migration, then rerun this migration.
- If the concurrent Up stops during or after a drop, rerun it. Already absent targets are accepted; an invalid index left by an interrupted `DROP INDEX CONCURRENTLY` is removed only when its schema/name identity, table, exact keys and index structure, retained authority, and lack of constraint ownership still match the reviewed target.
- If a configuration value fails to load, restore the previous checked-in values through the same deployment activation path and confirm `pg_file_settings.error IS NULL`, the restored active values match, and no managed setting has `pending_restart`. On PostgreSQL 18, `autovacuum_max_workers` reloads within `autovacuum_worker_slots`; perform a controlled restart only when a separately managed postmaster setting is pending or runtime recovery requires it.
- Do not recreate the five duplicate indexes during application rollback. If a retained authority is found to be corrupt or semantically wrong, treat that as a new forward-repair migration rather than silently restoring write amplification.
