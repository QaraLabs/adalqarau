-- name: CreateContractSyncRun :one
INSERT INTO contract_sync_runs (mode, sync_from, sync_to, status)
VALUES (sqlc.arg('mode'), sqlc.arg('sync_from'), sqlc.arg('sync_to'), sqlc.arg('status'))
RETURNING id;

-- name: EnqueueContractSyncChunk :exec
INSERT INTO contract_sync_chunks (run_id, sync_from, sync_to, status)
VALUES (sqlc.arg('run_id'), sqlc.arg('sync_from'), sqlc.arg('sync_to'), sqlc.arg('status'))
ON CONFLICT (run_id, sync_from, sync_to) DO NOTHING;

-- name: MarkContractSyncRunRunning :exec
UPDATE contract_sync_runs
SET status = sqlc.arg('status'), updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: ClaimContractSyncChunks :many
WITH picked AS (
    SELECT id
    FROM contract_sync_chunks c
    WHERE c.status IN (sqlc.arg('pending_status'), sqlc.arg('error_status'))
        OR (c.status = sqlc.arg('running_status') AND c.leased_until < NOW())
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

-- name: CheckpointContractSyncChunk :exec
UPDATE contract_sync_chunks
SET cursor_after = sqlc.arg('cursor_after'),
    contracts_synced = contracts_synced + sqlc.arg('contracts_synced'),
    leased_until = NOW() + interval '15 minutes',
    updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: CompleteContractSyncChunk :exec
UPDATE contract_sync_chunks
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NULL,
    completed_at = NOW(),
    updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: FailContractSyncChunk :exec
UPDATE contract_sync_chunks
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NULL,
    last_error = sqlc.arg('last_error'),
    updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: CompleteReadyContractSyncRuns :many
WITH ready AS (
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
)
UPDATE contract_sync_runs r
SET status = sqlc.arg('completed_status'),
    completed_at = NOW(),
    updated_at = NOW()
FROM ready
WHERE r.id = ready.id
RETURNING r.id, r.mode, r.sync_from, r.sync_to;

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
    COUNT(c.id) FILTER (WHERE c.status = 'pending')::bigint AS pending_tasks,
    COUNT(c.id) FILTER (WHERE c.status = 'running')::bigint AS running_tasks,
    COUNT(c.id) FILTER (WHERE c.status = 'completed')::bigint AS completed_tasks,
    COUNT(c.id) FILTER (WHERE c.status = 'error')::bigint AS error_tasks
FROM contract_sync_runs r
LEFT JOIN contract_sync_chunks c ON c.run_id = r.id
WHERE (sqlc.narg('status')::text IS NULL OR r.status = sqlc.narg('status')::text)
GROUP BY r.id
ORDER BY r.created_at DESC, r.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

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
OFFSET sqlc.arg('offset_count');

-- name: CountAdminContractSyncTasks :one
SELECT COUNT(*)::bigint
FROM contract_sync_chunks
WHERE (sqlc.narg('run_id')::bigint IS NULL OR run_id = sqlc.narg('run_id')::bigint)
    AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text);

-- name: HasActiveContractBackfill :one
SELECT EXISTS (
    SELECT 1
    FROM contract_sync_runs r
    WHERE r.mode = 'backfill'
        AND r.status IN ('pending', 'running')
        AND EXISTS (
            SELECT 1
            FROM contract_sync_chunks c
            WHERE c.run_id = r.id
                AND c.status <> 'completed'
        )
)::bool;

-- name: RetryAdminDeadLetterContractSyncTasks :one
WITH retried AS (
    UPDATE contract_sync_chunks
    SET status = 'pending',
        attempts = 0,
        lease_owner = NULL,
        leased_until = NULL,
        last_error = NULL,
        updated_at = NOW()
    WHERE id = ANY(sqlc.arg('task_ids')::bigint[])
        AND status = 'error'
    RETURNING run_id
),
resumed_runs AS (
    UPDATE contract_sync_runs r
    SET status = 'running',
        error_message = NULL,
        completed_at = NULL,
        updated_at = NOW()
    WHERE r.id IN (SELECT DISTINCT run_id FROM retried)
        AND r.status = 'error'
    RETURNING r.id
)
SELECT COUNT(*)::bigint
FROM retried;

-- name: EnqueueTenderParticipantSyncJobs :exec
INSERT INTO tender_participant_sync_queue (trd_buy_id, status)
SELECT unnest(sqlc.arg('trd_buy_ids')::bigint[]), sqlc.arg('pending_status')
ON CONFLICT (trd_buy_id) DO UPDATE
SET status = CASE
        WHEN tender_participant_sync_queue.status IN (sqlc.arg('completed_status'), sqlc.arg('running_status'))
            THEN tender_participant_sync_queue.status
        ELSE sqlc.arg('pending_status')
    END,
    updated_at = NOW();

-- name: ClaimTenderParticipantSyncJobs :many
WITH picked AS (
    SELECT trd_buy_id
    FROM tender_participant_sync_queue q
    WHERE q.status = sqlc.arg('pending_status')
        OR (q.status = sqlc.arg('error_status') AND (q.leased_until IS NULL OR q.leased_until < NOW()))
        OR (q.status = sqlc.arg('running_status') AND q.leased_until < NOW())
    ORDER BY trd_buy_id
    LIMIT sqlc.arg('limit')
    FOR UPDATE SKIP LOCKED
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

-- name: CompleteTenderParticipantSyncJob :exec
UPDATE tender_participant_sync_queue
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NULL,
    completed_at = NOW(),
    updated_at = NOW()
WHERE trd_buy_id = sqlc.arg('trd_buy_id');

-- name: FailTenderParticipantSyncJob :exec
UPDATE tender_participant_sync_queue
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NOW() + interval '10 minutes',
    last_error = sqlc.arg('last_error'),
    updated_at = NOW()
WHERE trd_buy_id = sqlc.arg('trd_buy_id');

-- name: EnqueueIndicatorRecomputeTasks :exec
WITH input AS (
    SELECT
        root_contract_id,
        array_agg(contract_id ORDER BY contract_id) AS contract_ids
    FROM (
        SELECT DISTINCT
            unnest(sqlc.arg('root_contract_ids')::bigint[]) AS root_contract_id,
            unnest(sqlc.arg('contract_ids')::bigint[]) AS contract_id
    ) AS raw_input
    WHERE root_contract_id > 0 AND contract_id > 0
    GROUP BY root_contract_id
)
INSERT INTO indicator_recompute_tasks (
    root_contract_id,
    contract_ids,
    status,
    lease_owner,
    leased_until,
    last_error,
    completed_at
)
SELECT
    root_contract_id,
    contract_ids,
    sqlc.arg('pending_status'),
    NULL,
    NULL,
    NULL,
    NULL
FROM input
ON CONFLICT (root_contract_id) DO UPDATE
SET contract_ids = (
        SELECT array_agg(DISTINCT contract_id ORDER BY contract_id)
        FROM unnest(
            indicator_recompute_tasks.contract_ids || EXCLUDED.contract_ids
        ) AS contract_id
    ),
    status = sqlc.arg('pending_status'),
    lease_owner = CASE
        WHEN indicator_recompute_tasks.status = 'running' THEN indicator_recompute_tasks.lease_owner
        ELSE NULL
    END,
    leased_until = CASE
        WHEN indicator_recompute_tasks.status = 'running' THEN indicator_recompute_tasks.leased_until
        ELSE NULL
    END,
    last_error = NULL,
    completed_at = NULL,
    updated_at = NOW();

-- name: ClaimIndicatorRecomputeTasks :many
WITH picked AS (
    SELECT root_contract_id
    FROM indicator_recompute_tasks t
    WHERE (t.status = sqlc.arg('pending_status')
            AND (t.leased_until IS NULL OR t.leased_until < NOW()))
        OR (t.status = sqlc.arg('error_status') AND (t.leased_until IS NULL OR t.leased_until < NOW()))
        OR (t.status = sqlc.arg('running_status') AND t.leased_until < NOW())
    ORDER BY updated_at, root_contract_id
    LIMIT sqlc.arg('limit')
    FOR UPDATE SKIP LOCKED
)
UPDATE indicator_recompute_tasks t
SET status = sqlc.arg('running_status'),
    attempts = t.attempts + 1,
    lease_owner = sqlc.arg('lease_owner'),
    leased_until = NOW() + make_interval(secs => sqlc.arg('lease_seconds')::int),
    updated_at = NOW()
FROM picked
WHERE t.root_contract_id = picked.root_contract_id
RETURNING t.root_contract_id, t.contract_ids, t.attempts;

-- name: CompleteIndicatorRecomputeTasks :execrows
UPDATE indicator_recompute_tasks
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NULL,
    completed_at = NOW(),
    updated_at = NOW()
WHERE root_contract_id = ANY(sqlc.arg('root_contract_ids')::bigint[])
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner');

-- name: ReleasePendingIndicatorRecomputeTaskLeases :exec
UPDATE indicator_recompute_tasks
SET lease_owner = NULL,
    leased_until = NULL,
    updated_at = NOW()
WHERE root_contract_id = ANY(sqlc.arg('root_contract_ids')::bigint[])
    AND status = sqlc.arg('pending_status')
    AND lease_owner = sqlc.arg('lease_owner');

-- name: FailIndicatorRecomputeTasks :exec
UPDATE indicator_recompute_tasks
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NOW() + interval '10 minutes',
    last_error = sqlc.arg('last_error'),
    updated_at = NOW()
WHERE root_contract_id = ANY(sqlc.arg('root_contract_ids')::bigint[])
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner');

-- name: EnsureArchivalContractSyncTasks :exec
INSERT INTO archival_contract_sync_tasks (fin_year, cursor_after, status)
SELECT
    gen_year,
    COALESCE((
        SELECT MAX(id)
        FROM contracts c
        WHERE c.fin_year = gen_year
    ), 0),
    'pending'
FROM generate_series(sqlc.arg('start_year')::int, sqlc.arg('end_year')::int) AS gen_year
ON CONFLICT (fin_year) DO NOTHING;

-- name: ClaimArchivalContractSyncTasks :many
WITH picked AS (
    SELECT id
    FROM archival_contract_sync_tasks t
    WHERE (t.status = sqlc.arg('pending_status')
            AND (t.leased_until IS NULL OR t.leased_until < NOW()))
        OR (t.status = sqlc.arg('error_status') AND (t.leased_until IS NULL OR t.leased_until < NOW()))
        OR (t.status = sqlc.arg('running_status') AND t.leased_until < NOW())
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

-- name: CheckpointArchivalContractSyncTask :exec
UPDATE archival_contract_sync_tasks
SET cursor_after = sqlc.arg('cursor_after'),
    contracts_synced = contracts_synced + sqlc.arg('contracts_synced'),
    status = 'pending',
    lease_owner = NULL,
    leased_until = NULL,
    last_error = NULL,
    updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: CompleteArchivalContractSyncTask :exec
UPDATE archival_contract_sync_tasks
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NULL,
    completed_at = NOW(),
    updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: FailArchivalContractSyncTask :exec
UPDATE archival_contract_sync_tasks
SET status = sqlc.arg('status'),
    lease_owner = NULL,
    leased_until = NOW() + interval '10 minutes',
    last_error = sqlc.arg('last_error'),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
    AND status = sqlc.arg('running_status')
    AND lease_owner = sqlc.arg('lease_owner');
