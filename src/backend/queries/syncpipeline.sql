-- name: CreateContractSyncRun :one
INSERT INTO contract_sync_runs (mode, sync_from, sync_to, status)
VALUES (sqlc.arg('mode'), sqlc.arg('sync_from'), sqlc.arg('sync_to'), sqlc.arg('status'))
RETURNING id;

-- name: HasActiveIncrementalContractSyncRun :one
-- A failed run must not block the next one: the watermark only advances on
-- completed runs, so the next run re-covers the failed window.
SELECT EXISTS (
    SELECT 1
    FROM contract_sync_runs
    WHERE mode = 'incremental' AND status IN ('pending', 'running')
)::bool;

-- name: EnqueueContractSyncChunk :exec
INSERT INTO contract_sync_chunks (run_id, sync_from, sync_to, status)
VALUES (sqlc.arg('run_id'), sqlc.arg('sync_from'), sqlc.arg('sync_to'), sqlc.arg('status'))
ON CONFLICT (run_id, sync_from, sync_to) DO NOTHING;

-- name: MarkContractSyncRunRunning :exec
UPDATE contract_sync_runs
SET status = sqlc.arg('status'), updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: ClaimContractSyncChunks :many
WITH exhausted AS (
    UPDATE contract_sync_chunks
    SET status = sqlc.arg('error_status'),
        lease_owner = NULL,
        leased_until = NULL,
        last_error = COALESCE(last_error, 'lease expired after maximum attempts'),
        updated_at = NOW()
    WHERE status = sqlc.arg('running_status')
      AND attempts >= 3
      AND leased_until < NOW()
    RETURNING id
), picked AS (
    SELECT id
    FROM contract_sync_chunks c
    WHERE c.attempts < 3
      AND (c.status = sqlc.arg('pending_status')
        OR (c.status = sqlc.arg('error_status') AND (c.leased_until IS NULL OR c.leased_until < NOW()))
        OR (c.status = sqlc.arg('running_status') AND c.leased_until < NOW()))
    ORDER BY id
    LIMIT sqlc.arg('limit')
    FOR UPDATE SKIP LOCKED
)
UPDATE contract_sync_chunks c
SET status = sqlc.arg('running_status'),
    attempts = c.attempts + 1,
    lease_owner = sqlc.arg('lease_owner'),
    leased_until = NOW() + make_interval(secs => sqlc.arg('lease_seconds')::int),
    updated_at = NOW()
FROM picked
WHERE c.id = picked.id
RETURNING c.id, c.run_id, c.sync_from, c.sync_to, c.cursor_after, c.attempts;

-- name: CheckpointContractSyncChunk :execrows
UPDATE contract_sync_chunks
SET cursor_after = sqlc.arg('cursor_after'),
    contracts_synced = contracts_synced + sqlc.arg('contracts_synced'),
    leased_until = NOW() + make_interval(secs => sqlc.arg('lease_seconds')::int),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner')
    AND leased_until >= NOW();

-- name: CompleteContractSyncChunk :execrows
UPDATE contract_sync_chunks
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NULL,
    last_error = NULL,
    completed_at = NOW(),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner')
    AND leased_until >= NOW();

-- name: ReleaseContractSyncChunk :execrows
UPDATE contract_sync_chunks
SET status = sqlc.arg('pending_status'),
    lease_owner = NULL,
    leased_until = NULL,
    attempts = GREATEST(attempts - 1, 0),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner')
    AND leased_until >= NOW();

-- name: FailContractSyncChunk :execrows
UPDATE contract_sync_chunks
SET status = sqlc.arg('status'),
    attempts = CASE WHEN sqlc.arg('terminal')::bool THEN 3 ELSE attempts END,
    lease_owner = NULL,
    leased_until = CASE WHEN sqlc.arg('terminal')::bool THEN NULL ELSE
        NOW() + make_interval(
            secs => GREATEST(
                sqlc.arg('retry_delay_seconds')::int * power(2, GREATEST(attempts - 1, 0)),
                sqlc.arg('retry_after_seconds')::int
            )::int
        )
    END,
    last_error = sqlc.arg('last_error'),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner')
    AND leased_until >= NOW();

-- name: CompleteReadyContractSyncRuns :exec
WITH failed AS (
    SELECT r.id, (
        SELECT c.last_error
        FROM contract_sync_chunks c
        WHERE c.run_id = r.id AND c.status = sqlc.arg('error_status') AND c.attempts >= 3
        ORDER BY c.id
        LIMIT 1
    ) AS error_message
    FROM contract_sync_runs r
    WHERE r.status = sqlc.arg('running_status')
      AND EXISTS (
          SELECT 1 FROM contract_sync_chunks c
          WHERE c.run_id = r.id AND c.status = sqlc.arg('error_status') AND c.attempts >= 3
      )
      AND NOT EXISTS (
          SELECT 1 FROM contract_sync_chunks c
          WHERE c.run_id = r.id AND (c.status IN (sqlc.arg('pending_status'), sqlc.arg('running_status'))
              OR (c.status = sqlc.arg('error_status') AND c.attempts < 3))
      )
    FOR UPDATE SKIP LOCKED
), marked_failed AS (
    UPDATE contract_sync_runs r
    SET status = sqlc.arg('error_status'),
        error_message = COALESCE(failed.error_message, 'contract sync chunk exhausted retries'),
        completed_at = NOW(),
        updated_at = NOW()
    FROM failed
    WHERE r.id = failed.id
    RETURNING r.id
), ready AS (
    SELECT r.id
    FROM contract_sync_runs r
    WHERE r.status = sqlc.arg('running_status')
      AND EXISTS (
          SELECT 1 FROM contract_sync_chunks c WHERE c.run_id = r.id
      )
      AND NOT EXISTS (
          SELECT 1 FROM contract_sync_chunks c
          WHERE c.run_id = r.id AND c.status <> sqlc.arg('completed_status')
      )
    FOR UPDATE SKIP LOCKED
), completed AS (
UPDATE contract_sync_runs r
SET status = sqlc.arg('completed_status'),
    completed_at = NOW(),
    updated_at = NOW()
FROM ready
WHERE r.id = ready.id
RETURNING r.mode, r.sync_to
), advance_watermark AS (
INSERT INTO cron_info (entity_type, last_sync_time)
SELECT 'contract', MAX(sync_to)
FROM completed
WHERE mode = 'incremental'
HAVING COUNT(*) > 0
ON CONFLICT (entity_type) DO UPDATE
SET last_sync_time = GREATEST(cron_info.last_sync_time, EXCLUDED.last_sync_time)
RETURNING entity_type
)
SELECT COUNT(*) FROM completed;

-- name: ListAdminContractSyncRuns :many
SELECT
    r.id,
    r.mode,
    r.sync_from,
    r.sync_to,
    r.status,
    r.error_message,
    r.created_at,
    r.updated_at,
    r.completed_at,
    COUNT(c.id)::bigint AS total_tasks,
    COUNT(c.id) FILTER (WHERE c.status = sqlc.arg('pending_status'))::bigint AS pending_tasks,
    COUNT(c.id) FILTER (WHERE c.status = sqlc.arg('running_status'))::bigint AS running_tasks,
    COUNT(c.id) FILTER (WHERE c.status = sqlc.arg('completed_status'))::bigint AS completed_tasks,
    COUNT(c.id) FILTER (WHERE c.status = sqlc.arg('error_status'))::bigint AS error_tasks
FROM contract_sync_runs r
LEFT JOIN contract_sync_chunks c ON c.run_id = r.id
WHERE (sqlc.narg('status')::text IS NULL OR r.status = sqlc.narg('status')::text)
GROUP BY r.id
ORDER BY r.created_at DESC, r.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count')::bigint;

-- name: CountAdminContractSyncRuns :one
SELECT COUNT(*)::bigint
FROM contract_sync_runs r
WHERE (sqlc.narg('status')::text IS NULL OR r.status = sqlc.narg('status')::text);

-- name: ListAdminContractSyncTasks :many
SELECT
    id,
    run_id,
    sync_from,
    sync_to,
    cursor_after,
    status,
    attempts,
    lease_owner,
    leased_until,
    contracts_synced,
    last_error,
    created_at,
    updated_at,
    completed_at
FROM contract_sync_chunks
WHERE (sqlc.narg('run_id')::bigint IS NULL OR run_id = sqlc.narg('run_id')::bigint)
    AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count')::bigint;

-- name: CountAdminContractSyncTasks :one
SELECT COUNT(*)::bigint
FROM contract_sync_chunks
WHERE (sqlc.narg('run_id')::bigint IS NULL OR run_id = sqlc.narg('run_id')::bigint)
    AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text);

-- name: HasActiveContractBackfill :one
SELECT EXISTS (
    SELECT 1
    FROM contract_sync_runs r
    WHERE r.mode = sqlc.arg('backfill_mode')
        AND r.status IN (sqlc.arg('pending_status'), sqlc.arg('running_status'))
        AND EXISTS (
            SELECT 1
            FROM contract_sync_chunks c
            WHERE c.run_id = r.id
                AND c.status <> sqlc.arg('completed_status')
        )
)::bool;

-- name: RetryAdminDeadLetterContractSyncTasks :one
WITH selected_runs AS (
    SELECT DISTINCT c.run_id
    FROM contract_sync_chunks c
    WHERE c.id = ANY(sqlc.arg('task_ids')::bigint[])
        AND c.status = sqlc.arg('error_status')
        AND c.attempts >= 3
), retried AS (
    UPDATE contract_sync_chunks c
    SET status = sqlc.arg('pending_status'),
        attempts = 0,
        lease_owner = NULL,
        leased_until = NULL,
        last_error = NULL,
        updated_at = NOW()
    WHERE c.run_id IN (SELECT run_id FROM selected_runs)
        AND c.status = sqlc.arg('error_status')
        AND c.attempts >= 3
    RETURNING c.run_id
),
resumed_runs AS (
    UPDATE contract_sync_runs r
    SET status = sqlc.arg('running_status'),
        error_message = NULL,
        completed_at = NULL,
        updated_at = NOW()
    WHERE r.id IN (SELECT DISTINCT run_id FROM retried)
        AND r.status = sqlc.arg('error_status')
    RETURNING r.id
)
SELECT COUNT(*)::bigint
FROM retried;

-- name: EnqueueTenderParticipantSyncJobs :exec
INSERT INTO tender_participant_sync_queue (trd_buy_id, source_updated_at, status)
SELECT
    (sqlc.arg('trd_buy_ids')::bigint[])[position],
    (sqlc.arg('observed_ats')::timestamptz[])[position],
    sqlc.arg('pending_status')
FROM generate_subscripts(sqlc.arg('trd_buy_ids')::bigint[], 1) AS position
ON CONFLICT (trd_buy_id) DO UPDATE
SET status = sqlc.arg('pending_status'),
    source_updated_at = EXCLUDED.source_updated_at,
    attempts = 0,
    lease_owner = NULL,
    leased_until = NULL,
    last_error = NULL,
    completed_at = NULL,
    updated_at = NOW()
WHERE tender_participant_sync_queue.status IN (sqlc.arg('error_status'), sqlc.arg('completed_status'))
    AND EXCLUDED.source_updated_at IS NOT NULL
    AND (tender_participant_sync_queue.source_updated_at IS NULL
        OR EXCLUDED.source_updated_at > tender_participant_sync_queue.source_updated_at);

-- name: ClaimTenderParticipantSyncJobs :many
WITH exhausted AS (
    UPDATE tender_participant_sync_queue
    SET status = 'error',
        lease_owner = NULL,
        leased_until = NULL,
        last_error = COALESCE(last_error, 'lease expired after maximum attempts'),
        updated_at = NOW()
    WHERE status = 'running'
      AND attempts >= 3
      AND leased_until < NOW()
    RETURNING trd_buy_id
), pending_candidates AS NOT MATERIALIZED (
    SELECT trd_buy_id
    FROM tender_participant_sync_queue q
    WHERE q.status = 'pending' AND q.attempts < 3
    ORDER BY trd_buy_id
),
error_candidates AS NOT MATERIALIZED (
    SELECT trd_buy_id
    FROM tender_participant_sync_queue q
    WHERE q.status = 'error' AND q.attempts < 3
        AND (q.leased_until IS NULL OR q.leased_until < NOW())
    ORDER BY trd_buy_id
),
running_candidates AS NOT MATERIALIZED (
    SELECT trd_buy_id
    FROM tender_participant_sync_queue q
    WHERE q.status = 'running' AND q.attempts < 3
        AND q.leased_until < NOW()
    ORDER BY trd_buy_id
),
candidates AS NOT MATERIALIZED (
    SELECT trd_buy_id FROM pending_candidates
    UNION ALL
    SELECT trd_buy_id FROM error_candidates
    UNION ALL
    SELECT trd_buy_id FROM running_candidates
),
picked AS (
    SELECT q.trd_buy_id
    FROM tender_participant_sync_queue q
    INNER JOIN candidates ON candidates.trd_buy_id = q.trd_buy_id
    WHERE q.attempts < 3
      AND (q.status = 'pending'
        OR (q.status = 'error' AND (q.leased_until IS NULL OR q.leased_until < NOW()))
        OR (q.status = 'running' AND q.leased_until < NOW()))
    ORDER BY q.trd_buy_id
    LIMIT sqlc.arg('limit')
    FOR UPDATE OF q SKIP LOCKED
)
UPDATE tender_participant_sync_queue q
SET status = sqlc.arg('running_status'),
    attempts = q.attempts + 1,
    lease_owner = sqlc.arg('lease_owner'),
    leased_until = NOW() + make_interval(secs => sqlc.arg('lease_seconds')::int),
    updated_at = NOW()
FROM picked
WHERE q.trd_buy_id = picked.trd_buy_id
RETURNING q.trd_buy_id, q.attempts;

-- name: CompleteTenderParticipantSyncJob :execrows
UPDATE tender_participant_sync_queue
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NULL,
    last_error = NULL,
    completed_at = NOW(),
    updated_at = NOW()
WHERE trd_buy_id = sqlc.arg('trd_buy_id')
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner')
    AND leased_until >= NOW();

-- name: FailTenderParticipantSyncJob :execrows
UPDATE tender_participant_sync_queue
SET status = sqlc.arg('status'),
    attempts = CASE WHEN sqlc.arg('terminal')::bool THEN 3 ELSE attempts END,
    lease_owner = NULL,
    leased_until = CASE WHEN sqlc.arg('terminal')::bool THEN NULL ELSE
        NOW() + make_interval(secs => GREATEST(
            sqlc.arg('retry_delay_seconds')::int,
            sqlc.arg('retry_after_seconds')::int
        ))
    END,
    last_error = sqlc.arg('last_error'),
    updated_at = NOW()
WHERE trd_buy_id = sqlc.arg('trd_buy_id')
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner')
    AND leased_until >= NOW();

-- name: EnsureArchivalContractSyncTasks :exec
WITH missing_years AS MATERIALIZED (
    SELECT gen_year
    FROM generate_series(sqlc.arg('start_year')::int, sqlc.arg('end_year')::int) AS gen_year
    WHERE NOT EXISTS (
        SELECT 1
        FROM archival_contract_sync_tasks existing
        WHERE existing.fin_year = gen_year
    )
)
INSERT INTO archival_contract_sync_tasks (fin_year, cursor_after, status)
SELECT
    gen_year,
    -- Date-filtered imports do not establish a complete archival prefix.
    0,
    sqlc.arg('pending_status')
FROM missing_years
ON CONFLICT (fin_year) DO NOTHING;

-- name: ClaimArchivalContractSyncTasks :many
WITH exhausted AS (
    UPDATE archival_contract_sync_tasks
    SET status = sqlc.arg('error_status'),
        lease_owner = NULL,
        leased_until = NULL,
        last_error = COALESCE(last_error, 'lease expired after maximum attempts'),
        updated_at = NOW()
    WHERE status = sqlc.arg('running_status')
      AND attempts >= 3
      AND leased_until < NOW()
    RETURNING id
), picked AS (
    SELECT id
    FROM archival_contract_sync_tasks t
    WHERE t.attempts < 3
      AND ((t.status = sqlc.arg('pending_status')
            AND (t.leased_until IS NULL OR t.leased_until < NOW()))
        OR (t.status = sqlc.arg('error_status') AND (t.leased_until IS NULL OR t.leased_until < NOW()))
        OR (t.status = sqlc.arg('running_status') AND t.leased_until < NOW()))
    ORDER BY t.fin_year
    LIMIT sqlc.arg('limit')
    FOR UPDATE SKIP LOCKED
)
UPDATE archival_contract_sync_tasks t
SET status = sqlc.arg('running_status'),
    attempts = t.attempts + 1,
    lease_owner = sqlc.arg('lease_owner'),
    leased_until = NOW() + make_interval(secs => sqlc.arg('lease_seconds')::int),
    updated_at = NOW()
FROM picked
WHERE t.id = picked.id
RETURNING t.id, t.fin_year, t.cursor_after, t.attempts;

-- name: CheckpointArchivalContractSyncTask :execrows
UPDATE archival_contract_sync_tasks
SET cursor_after = sqlc.arg('cursor_after'),
    contracts_synced = contracts_synced + sqlc.arg('contracts_synced'),
    attempts = 0,
    leased_until = NOW() + make_interval(secs => sqlc.arg('lease_seconds')::int),
    last_error = NULL,
    updated_at = NOW()
WHERE id = sqlc.arg('id')
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner')
    AND leased_until >= NOW();

-- name: ReleaseArchivalContractSyncTask :execrows
UPDATE archival_contract_sync_tasks
SET status = sqlc.arg('pending_status'),
    lease_owner = NULL,
    leased_until = NULL,
    attempts = GREATEST(attempts - 1, 0),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner')
    AND leased_until >= NOW();

-- name: CompleteArchivalContractSyncTask :execrows
UPDATE archival_contract_sync_tasks
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NULL,
    completed_at = NOW(),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner')
    AND leased_until >= NOW();

-- name: FailArchivalContractSyncTask :execrows
UPDATE archival_contract_sync_tasks
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NOW() + make_interval(secs => sqlc.arg('retry_delay_seconds')::int),
    last_error = sqlc.arg('last_error'),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner')
    AND leased_until >= NOW();

-- name: GetLastCompletedIncrementalContractSyncTime :one
SELECT MAX(completed_at)::timestamptz AS completed_at
FROM contract_sync_runs
WHERE mode = 'incremental' AND status = 'completed';
