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
