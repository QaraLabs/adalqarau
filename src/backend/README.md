# AdalQarau Backend

Go backend for [adalqarau.kz](https://adalqarau.kz) — procurement analytics and corruption risk detection.

## Services

| Binary | Description |
|---|---|
| `adalqarau-runtime` | Production supervisor for API, workers, and bot |
| `adalqarau-api` | Connect RPC / gRPC API server |
| `adalqarau-sync-worker` | Durable contract sync chunk and tender participant worker |
| `adalqarau-telegram-bot` | Telegram bot |

## Development

```bash
# Start the consolidated local stack
docker compose up -d --build

# Run API
go run ./cmd/api
```

## Commands

From the repo root (`adalqarau/`):

```bash
just backend-generate   # regenerate protobuf + OpenAPI + config
just backend-build      # build all binaries
just backend-test       # run tests with coverage
just backend-lint       # run all linters
just backend-format     # format code
```

## Database baseline

Runtime schema installation is a single transactional Goose migration,
`20260723120000_baseline.sql`. It initializes only a fresh database and fails
closed when it sees an older applied version, either application schema, or an
unexpected relation. During the compaction rollout, deployment preflight accepts
only the exact reviewed 41-row applied legacy history or the single retained
applied `20260723120000` row; the baseline-only migrator is a no-op in either
state. Stale persistent restores must first use the archived pre-squash image recorded
in `internal/infrastructure/migrations/testdata/legacy_migrations.sha256` to
reach that head.

Production history compaction is a separate maintenance action. Run
`.github/scripts/compact-goose-history.sql` only after the baseline-only image
has performed a no-op migration, backup restore has been rehearsed, runtime
writers are fenced, and no joint-bidder generation is building. The script
holds the Goose advisory lock, verifies the exact reviewed 41-version history,
and deletes every row except the existing applied `20260723120000` row. It
never truncates the table, reinserts the head, or resets its identity sequence.
Rollback is restore or forward repair; the baseline Down is intentionally a
no-op.

## PostgreSQL query evidence

PostgreSQL uses the distinct local `adalqarau-postgres:18-pg-cron-v1` image with
registry pulls disabled so the official image cannot replace its pg_cron-enabled
filesystem. Rollback rebuilds the checked-in database Dockerfile when that image
is absent and never removes or recreates the data volume. Deployments install
`postgresql.conf` without replacing the inode behind its read-only bind mount,
call `pg_reload_conf()`, and
verify every managed setting. A controlled database restart occurs when reload
does not expose every installed value or `pg_settings.pending_restart` reports a
changed postmaster setting such as `shared_preload_libraries` or
`pg_stat_statements.max`. Migrations run after activation and fail unless both
`pg_stat_statements` views can be queried.

The baseline includes the `NOLOGIN`, `NOINHERIT`
`adalqarau_pg_observer` group and grants it only the query-text-free reporting
views. Grant it to an existing operator login through the normal credential
provisioning path; do not turn the group into a login or grant it
`pg_read_all_stats`:

```sql
GRANT adalqarau_pg_observer TO existing_observer_login;
```

The default bounded report executes `SET ROLE adalqarau_pg_observer`, retains
query IDs and metrics only, and does not reset the collection window. Connect
with an operator-owned PostgreSQL service definition and password file whose
permissions are `0600`; do not put credentials in command arguments:

```bash
umask 077
psql -X "service=adalqarau_observer" \
  < src/backend/postgres/pg_stat_statements_report.sql \
  > pg-stat-statements-by-queryid.txt
```

Use at least 7–14 representative days before removing indexes or ranking query
work. Preserve the reported `stats_reset` timestamp with measurements. Do not
run `pg_stat_statements_reset()` during the evidence window. Use plain `EXPLAIN`
on production; run `EXPLAIN (ANALYZE, BUFFERS)` only on a production-shaped
replica or development database.

Query text can contain personal data, credentials, or business-sensitive
literals even though PostgreSQL normalizes most statements. When text is
strictly required, temporarily grant a designated operator login
`pg_read_all_stats`, run `pg_stat_statements_query_text_report.sql` into encrypted
operator storage with `umask 077`, revoke the grant immediately, and delete the
artifact within 24 hours. Never publish it to CI logs, tickets, chat, or the
standard retained evidence location. `shred` is not a reliable deletion promise
on SSD or copy-on-write storage; use encrypted storage with key expiry and then
remove the file. The default query-ID report requires no query-text privilege.

Scheduled and manual cron executions already log their job name, outcome, and
duration. Inspect these records without changing the database statistics:

```bash
docker logs daca-prod-adalqarau 2>&1 \
  | grep -E 'Cron job (completed|failed)|Manual cron job completed|Job execution completed'
```

The in-memory statement set is bounded by `pg_stat_statements.max`; it does not
create an unbounded observability table. The migration Down is deliberately a
no-op because workload rollback must not remove shared extension objects or a
cluster role. Apply any correction as a forward repair migration.

## Deploy

Handled via GitHub Actions (`docker-build` workflow). Builds a single image pushed to the local registry (`localhost:5000/adalqarau-backend:{version}`), then updates `~/adalqarau/docker-compose.yml` on the server.
Production deploys start the consolidated `adalqarau` runtime with the API, durable sync worker, and Telegram bot in one container.

### Frequent co-bidder recalculation

The active frequent co-bidder threshold is 70%. During the guarded upgrade from 50%, the migration leaves the published configuration and pair/triple tables unchanged. Deployment first drains and stops every old backend workload, then migrates and starts only the candidate image; once migration starts, the workflow refuses to roll back to an older binary.

A requested generation builds its membership snapshot in persisted year/month chunks. Pair generation selects one tender through `(run_id, year, month, trd_buy_id, supplier_bin)` and commits at most the 19,900 combinations produced by the measured maximum of 200 participants. It incrementally updates compact pair and supplier aggregates; it never stages monthly tender groups or raw pair edges. Pairs retain the legacy source and region rules, including distinct contract regions; triples use positive tender IDs, non-empty supplier BINs, and the modal contract region.

Triple combinations remain exact and deliberately uncapped. Each transaction selects one anchor through `(run_id, year, month, anchor_bin, neighbor_bin)`, keyset self-joins only that anchor's neighbors, and applies its key limit before membership lookup. Packet size is reduced from persisted supplier fanout. A candidate whose least-fanout supplier still exceeds 50,000 memberships is processed in persisted tender-ID subranges, without excluding the supplier or changing results. Shadow finalization is persisted in 50,000-key ranges and differential live publication in 5,000-key ranges.

The only scheduled trigger is `process_joint_bidders`. It serially builds pairs, builds triples, publishes, and then refreshes analytics. When the requested generation and its analytics refresh are complete, the trigger performs no historical rebuild. If publication succeeded but analytics failed, later invocations retry analytics without rebuilding and mark the generation complete only after the refresh succeeds. Operators request another generation with the `RequestJointBiddersRecalculation` database query after an intentional source or policy change.

Before candidate work, the database records exact raw pair cardinality and the compact triple-valid anchor-edge candidate cardinality, then checks measured membership/grouped-output/index state plus bounded next-packet temp/WAL estimates and the request row's free-space reserve. The same gate runs between triple packets. The migration seeds conservative 300 GiB capacity and 64 GiB free-space reserve values; operators may raise the capacity only after provisioning and measuring additional storage. A rejected gate marks the generation failed while preserving its snapshot for investigation. Final validation reads only immutable packet, finalization, contiguity, count, and checksum metadata. It verifies snapshot, pair, triple, final-output, and publication-output checksums without rescanning snapshots or shadow data. Differential upserts use `IS DISTINCT FROM` so unchanged computed rows retain their tuple versions. Analyst workflow lives in stable identity-keyed workflow tables and is never copied into generation rows; publication and analyst mutation share the publication advisory lock.

On 2026-07-22, a read-only PostgreSQL 18.4 production benchmark measured an 82 GB database with 254,598,483,968 bytes free, 3,629,932 eligible tenders, 16,328,260 exact non-empty memberships, a maximum of 200 participants per tender, 102,192,428 pair candidates, and 1,254,027,077 triple candidates. The participant p50/p90/p99/p99.9 values were 2/10/30/68. These figures justify packetization; they are not semantic caps.

### Joint-bidder forward recovery and capacity attestation

Run these read-only checks after the migrator and before enabling a generation. The first query must report migration `20260723120000`. The second reports the exact requested generation and its real building replacement row; after an abort, `building_generation` must equal `requested_generation` and be newer than `published_generation`.

```sql
SELECT MAX(version_id) AS migration_version FROM goose_db_version WHERE is_applied;
SELECT request.requested_generation,request.published_generation,
       run.id AS building_run_id,run.generation AS building_generation
FROM partnerships.joint_bidders_recalculation_request request
LEFT JOIN partnerships.joint_bidders_recalculation_runs run ON run.status='building'
WHERE request.singleton;
```

Attest the live capacity gate with the same 64 MiB fixed overhead, 50,000 pair candidates, 100,000 dual-scope contributions/output rows, and configured reserve used by the worker. `database_allowed`, `temp_allowed`, and `wal_allowed` must all be true. If any is false, provision capacity or raise the matching measured capacity field only after verifying the underlying volume; do not bypass or delete generation state.

```sql
SELECT pg_database_size(current_database()) AS database_bytes,
       request.staging_capacity_bytes,request.min_free_space_bytes,
       request.staging_capacity_bytes-pg_database_size(current_database())-
         request.min_free_space_bytes AS usable_headroom_bytes,
       pg_database_size(current_database())+request.packet_fixed_overhead_bytes+
         100000*request.packet_wal_bytes_per_output_row+request.min_free_space_bytes<=
         request.staging_capacity_bytes AS database_allowed,
       LEAST(request.packet_input_row_limit,50000)*2*request.packet_temp_bytes_per_input_row+
         request.packet_fixed_overhead_bytes<=LEAST(
         CASE WHEN current_setting('temp_file_limit')='-1'
         THEN 1073741824 ELSE pg_size_bytes(current_setting('temp_file_limit')) END,
         COALESCE(request.packet_temp_capacity_bytes,9223372036854775807)) AS temp_allowed,
       request.packet_fixed_overhead_bytes+100000*request.packet_wal_bytes_per_output_row<=LEAST(
         pg_size_bytes(current_setting('max_wal_size')),
         COALESCE(request.packet_wal_capacity_bytes,9223372036854775807)) AS wal_allowed
FROM partnerships.joint_bidders_recalculation_request request
WHERE request.singleton;
```

To replace a specific failed or building candidate, use the exact run ID returned above. The function atomically marks it aborted and advances the request without creating a replacement. Re-attest live capacity with `SELECT partnerships.attest_joint_bidders_capacity();`; only after it returns true may the next scheduler pass create the newer building row. Never edit packet, shadow, checksum, or publication-progress tables manually.

```sql
BEGIN;
SELECT partnerships.abort_joint_bidders_recalculation(:exact_run_id,'operator recovery');
COMMIT;
```

Re-run the capacity attestation after the commit, execute `SELECT partnerships.attest_joint_bidders_capacity();`, and proceed only when it returns true. After the scheduler pass, the candidate query must show the newer real building row and all three `*_allowed` values must remain true. Every later `RequestJointBiddersRecalculation` clears the attestation and requires this same step before a run can start.

The deployment workflow executes the required pre-start gate: no backend runtime container or runtime database session may remain, no `building` generation may exist, `partnerships.attest_joint_bidders_capacity()` must return true, and filesystem available bytes must be at least `min_free_space_bytes + packet_fixed_overhead_bytes + 100000 * packet_wal_bytes_per_output_row`. Abort without starting the candidate when the nonblocking maintenance flock cannot be acquired, runtime drain exceeds 180 seconds, the migrator exceeds its explicit 10-minute overall, 5-minute statement, 30-second DDL lock, 10-second connect, or 10-second unlock timeout, any capacity predicate is false, or the filesystem threshold is missed. The migration deliberately leaves the requested generation idle; only a successful attestation records `capacity_attested_at`, which must be at least `requested_at` before the scheduler can create the building run.

Use these executable post-start checks with `psql -v ON_ERROR_STOP=1`. Every boolean assertion must return `t`; a false result pages the deploy owner and stops manual generation requests. Record the final grouped arity-backfill report even when it is empty.

```sql
SELECT MAX(version_id)=20260723120000 FROM goose_db_version WHERE is_applied;
SELECT capacity_attested_at>=requested_at AND requested_generation>=published_generation
FROM partnerships.joint_bidders_recalculation_request WHERE singleton;
SELECT NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_2_identity identity JOIN partnerships.joint_bidders_2_years live USING(id) WHERE identity.created_at>live.created_at)
   AND NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_3_identity identity JOIN partnerships.joint_bidders_3_years live USING(id) WHERE identity.created_at>live.created_at);
SELECT NOT EXISTS(SELECT 1 FROM indicator_events WHERE indicator=7 AND (joint_bidder_arity IS NULL OR joint_bidder_arity NOT IN(2,3)))
   AND NOT EXISTS(SELECT 1 FROM indicator_events event
     JOIN partnerships.joint_bidders_2_identity pair ON event.joint_bidder_arity=2 AND pair.id=event.indicator_id
     JOIN partnerships.joint_bidders_3_identity triple ON event.joint_bidder_arity=3 AND triple.id=event.indicator_id);
SELECT resolution,COUNT(*) FROM partnerships.joint_bidders_event_arity_backfill_report GROUP BY resolution ORDER BY resolution;
SELECT NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_2_workflow workflow LEFT JOIN partnerships.joint_bidders_2_identity identity USING(id) WHERE identity.id IS NULL)
   AND NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_3_workflow workflow LEFT JOIN partnerships.joint_bidders_3_identity identity USING(id) WHERE identity.id IS NULL);
SELECT COUNT(*)<=1 FROM partnerships.joint_bidders_recalculation_runs WHERE status='building';
SELECT NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_pair_finalize_batches WHERE aggregate_key_count+output_key_count>50000)
   AND NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_triple_finalize_batches WHERE row_count>50000);
SELECT NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_runs run
 WHERE run.status IN('published','failed','aborted') AND run.retained_until<NOW()-INTERVAL '7 days'
 AND (run.generation=(SELECT active_serving_generation FROM partnerships.joint_bidders_recalculation_request WHERE singleton)
   OR run.generation=(SELECT MAX(generation) FROM partnerships.joint_bidders_recalculation_runs terminal WHERE terminal.status IN('published','failed','aborted') AND terminal.generation<run.generation)));
```

Run `CleanupRetainedJointBiddersRecalculations` after publication. It keeps the active generation, the immediately previous terminal generation, and every terminal generation still inside its exact seven-day forensic hold. It deletes only older, expired terminal generations. Identity and workflow rows are never deleted, so removed signals and their `indicator_events` continue to resolve.

At +5 minutes alert on a missing healthy candidate, any old-runtime session, or no attested request. At +1 hour alert on `status='failed'`, a packet-capacity rejection, no `updated_at` movement for 20 minutes, temp files above the configured packet temp gate, or WAL growth above the configured packet WAL gate. At +4 hours alert if snapshot/pair/triple packet counters have not advanced since +1 hour or disk headroom is below the pre-start threshold. At +24 hours alert if the requested generation is neither published nor actively advancing, analytics generation trails the published generation, retention cleanup has not completed, or any identity/workflow/history assertion above is false. Record the exact run ID and use only `abort_joint_bidders_recalculation` for forward recovery. A failed run is never reactivated: abort it, attest capacity again, and start the newly requested generation. Never restart the old image after migration begins.

The production model has 3,629,932 tenders and 1,254,027,077 triple candidates. It requires at least 7,260 snapshot calls at 500 tenders, 28,359 pair calls at 128 tenders, 25,081 triple calls at 50,000 candidates, and 98 triple-metadata validation calls at 256 packets, before pair/triple finalization and 5,000-row publication calls. This lower bound exceeds 60,798 serialized advisory-lock transactions and is not asserted to complete in three hours. The scheduler therefore opens validated 2h45 processing windows every six hours under a 3h job timeout. Every packet and publication cursor is durable; an unfinished window returns successfully and the next window resumes it. Analytics is invoked only after the generation has been published (or when a published generation still has analytics pending), never merely because a processing window ended.

Publication takes the recalculation advisory lock and atomically hides obsolete rows only in years 2016 through `through_year`, differentially publishes both complete result sets, advances the requested generation, switches the configuration to 70, and invalidates joint-bidder cache entries. All official and manual migration paths must hold the shared `${INFRA_DIR}/.adalqarau-maintenance.lock` flock from the first runtime stop through the post-migrator writer fence. Under that lock they stop and remove every known runtime container, remove semantically detected writers, terminate runtime database sessions, and run fail-closed container checks immediately before and after the migrator. Before setting the forward-migration marker, deployment runs a read-only query against the pre-migration schema and records pair-only, triple-only, ambiguous, missing, and active joint-bidder E2E journal counts. Ambiguous, missing, and active-journal counts must all be zero; otherwise the marker remains absent and recovery restores the old workload. The current compose uses one database role for runtime and migration. A future split-role compose must ship an audited temporary runtime privilege/CONNECT revocation and exact restoration mechanism before it is accepted; credentials must not be copied into commands or logs.

The compatibility views `joint_bidders_pair_packets`, `joint_bidders_pair_edges`, and `joint_bidders_triple_packets` remain live only as forward-migration safety mechanisms. They preserve read access to the prior staging layout while their guards reject mutation, so an old binary cannot write stale packets after the writer fence. They are not application adapters and must not be removed until the old layout is outside every supported forward-migration path.

Terminal cleanup follows the active-plus-previous and seven-day rules above; it has no competing row-count or byte-cap override.
