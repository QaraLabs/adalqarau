-- name: GetE2ECredentialByUsername :one
SELECT
    u.id,
    u.username,
    u.provider,
    u.google_sub,
    u.google_email,
    u.region_id,
    u.name,
    u.role_ids,
    u.telegram_id,
    c.authula_user_id,
    c.password_hash,
    c.enabled,
    c.credential_version
FROM e2e_test_credentials c
JOIN users u ON u.id = c.app_user_id
WHERE LOWER(u.username) = LOWER(sqlc.arg('username'));

-- name: GetE2ECredentialByAppUserID :one
SELECT
    u.id,
    u.username,
    u.provider,
    u.google_sub,
    u.google_email,
    u.region_id,
    u.name,
    u.role_ids,
    u.telegram_id,
    c.authula_user_id,
    c.password_hash,
    c.enabled,
    c.credential_version
FROM e2e_test_credentials c
JOIN users u ON u.id = c.app_user_id
WHERE u.id = sqlc.arg('app_user_id');

-- name: GetE2ECredentialByAuthulaUserID :one
SELECT
    u.id,
    u.username,
    u.provider,
    u.google_sub,
    u.google_email,
    u.region_id,
    u.name,
    u.role_ids,
    u.telegram_id,
    c.authula_user_id,
    c.password_hash,
    c.enabled,
    c.credential_version
FROM e2e_test_credentials c
JOIN users u ON u.id = c.app_user_id
WHERE c.authula_user_id = sqlc.arg('authula_user_id');

-- name: GetE2ESessionPrincipal :one
SELECT
    u.id,
    u.username,
    u.provider,
    u.google_sub,
    u.google_email,
    u.region_id,
    u.name,
    u.role_ids,
    u.telegram_id,
    c.authula_user_id,
    c.password_hash,
    c.enabled,
    c.credential_version,
    s.authula_session_id,
    s.run_id,
    s.credential_version AS session_credential_version,
    s.expires_at AS session_expires_at
FROM e2e_test_sessions s
JOIN e2e_test_credentials c ON c.app_user_id = s.app_user_id
JOIN users u ON u.id = c.app_user_id
JOIN e2e_test_runs r ON r.run_id = s.run_id AND r.app_user_id = s.app_user_id
WHERE s.authula_session_id = sqlc.arg('authula_session_id')
  AND c.enabled
  AND r.state = 'active'
  AND r.expires_at > NOW();

-- name: AcquireE2EAdvisoryLock :exec
SELECT pg_advisory_xact_lock(sqlc.arg('lock_key')::bigint);

-- name: AcquireE2ESessionSharedLock :exec
SELECT pg_advisory_lock_shared(sqlc.arg('lock_key')::bigint);

-- name: ReleaseE2ESessionSharedLock :one
SELECT pg_advisory_unlock_shared(sqlc.arg('lock_key')::bigint)::bool;

-- name: AcquireE2ESessionExclusiveLock :exec
SELECT pg_advisory_lock(sqlc.arg('lock_key')::bigint);

-- name: ReleaseE2ESessionExclusiveLock :one
SELECT pg_advisory_unlock(sqlc.arg('lock_key')::bigint)::bool;

-- name: E2EWeightLearningAllowed :one
SELECT (COUNT(*) = 0)::bool
FROM e2e_test_runs
WHERE state <> 'finished';

-- name: E2ESuiteOwnerAllowsRun :one
SELECT EXISTS (
    SELECT 1
    FROM e2e_test_suite_owner
    WHERE singleton
      AND owner_run_id = sqlc.arg('run_id')
      AND app_user_id = sqlc.arg('app_user_id')
      AND expires_at > NOW()
)::bool;

-- name: DeleteE2ESessionsByAppUserID :exec
DELETE FROM e2e_test_sessions
WHERE app_user_id = sqlc.arg('app_user_id');

-- name: CreateE2ETestSession :exec
INSERT INTO e2e_test_sessions (
    authula_session_id,
    app_user_id,
    run_id,
    credential_version,
    expires_at
)
VALUES (
    sqlc.arg('authula_session_id'),
    sqlc.arg('app_user_id'),
    sqlc.arg('run_id'),
    sqlc.arg('credential_version'),
    sqlc.arg('expires_at')
);

-- name: MarkExpiredE2ETestRunsRecoveryRequired :exec
UPDATE e2e_test_runs
SET state = 'recovery_required',
    recovery_required_at = COALESCE(recovery_required_at, sqlc.arg('observed_at')),
    cleanup_error = 'run expired before cleanup'
WHERE app_user_id = sqlc.arg('app_user_id')
  AND state = 'active'
  AND expires_at <= sqlc.arg('observed_at');

-- name: GetUnfinishedE2ETestRunForUpdate :one
SELECT run_id, state, expires_at, heartbeat_at
FROM e2e_test_runs
WHERE app_user_id = sqlc.arg('app_user_id')
  AND state <> 'finished'
FOR UPDATE;

-- name: UpsertActiveE2ETestRun :execrows
INSERT INTO e2e_test_runs (
    run_id,
    app_user_id,
    state,
    started_at,
    heartbeat_at,
    expires_at
)
VALUES (
    sqlc.arg('run_id'),
    sqlc.arg('app_user_id'),
    'active',
    sqlc.arg('started_at'),
    sqlc.arg('started_at'),
    sqlc.arg('expires_at')
)
ON CONFLICT (run_id) DO UPDATE
SET heartbeat_at = EXCLUDED.heartbeat_at,
    expires_at = EXCLUDED.expires_at
WHERE e2e_test_runs.app_user_id = EXCLUDED.app_user_id
  AND e2e_test_runs.state = 'active';

-- name: AcquireE2ETestRunLease :one
WITH active_run AS (
    UPDATE e2e_test_runs r
    SET heartbeat_at = NOW()
    FROM e2e_test_credentials c
    WHERE r.run_id = sqlc.arg('run_id')
      AND r.app_user_id = sqlc.arg('app_user_id')
      AND r.state = 'active'
      AND r.expires_at > NOW()
      AND c.app_user_id = r.app_user_id
      AND c.enabled
    RETURNING r.run_id, r.app_user_id
)
INSERT INTO e2e_test_run_leases (
    lease_id,
    run_id,
    app_user_id,
    backend_pid,
    operation_kind
)
SELECT
    sqlc.arg('lease_id'),
    active_run.run_id,
    active_run.app_user_id,
    pg_backend_pid(),
    sqlc.arg('operation_kind')
FROM active_run
RETURNING lease_id;

-- name: DeleteE2ETestRunLease :exec
DELETE FROM e2e_test_run_leases
WHERE lease_id = sqlc.arg('lease_id');

-- name: DeleteExpiredE2ELoginRateLimits :exec
DELETE FROM e2e_login_rate_limits
WHERE window_started_at <= sqlc.arg('window_started_at');

-- name: GetE2ELoginRateLimit :one
SELECT attempts, window_started_at
FROM e2e_login_rate_limits
WHERE scope = sqlc.arg('scope')
  AND subject_hash = sqlc.arg('subject_hash');

-- name: IncrementE2ELoginRateLimit :exec
INSERT INTO e2e_login_rate_limits (
    scope,
    subject_hash,
    window_started_at,
    attempts
)
VALUES (
    sqlc.arg('scope'),
    sqlc.arg('subject_hash'),
    sqlc.arg('window_started_at'),
    1
)
ON CONFLICT (scope, subject_hash) DO UPDATE
SET attempts = e2e_login_rate_limits.attempts + 1;

-- name: DeleteSingleE2ELoginRateLimit :exec
DELETE FROM e2e_login_rate_limits
WHERE scope = sqlc.arg('scope')
  AND subject_hash = sqlc.arg('subject_hash')
  AND attempts = 1;

-- name: DecrementE2ELoginRateLimit :exec
UPDATE e2e_login_rate_limits
SET attempts = attempts - 1
WHERE scope = sqlc.arg('scope')
  AND subject_hash = sqlc.arg('subject_hash')
  AND attempts > 1;

-- name: GetE2ECredentialSingletonForUpdate :one
SELECT
    u.id,
    u.username,
    u.provider,
    u.google_sub,
    u.google_email,
    u.region_id,
    u.name,
    u.role_ids,
    u.telegram_id,
    c.authula_user_id,
    c.password_hash,
    c.enabled,
    c.credential_version
FROM e2e_test_credentials c
JOIN users u ON u.id = c.app_user_id
FOR UPDATE OF c, u;

-- name: GetE2ECredentialForUpdate :one
SELECT
    u.id,
    u.username,
    u.provider,
    u.google_sub,
    u.google_email,
    u.region_id,
    u.name,
    u.role_ids,
    u.telegram_id,
    c.authula_user_id,
    c.password_hash,
    c.enabled,
    c.credential_version
FROM e2e_test_credentials c
JOIN users u ON u.id = c.app_user_id
WHERE u.id = sqlc.arg('app_user_id')
FOR UPDATE OF c, u;

-- name: CreateE2EAppUser :one
INSERT INTO users (
    username,
    provider,
    google_sub,
    google_email,
    region_id,
    name,
    role_ids,
    telegram_id
)
VALUES (
    sqlc.arg('username'),
    'e2e',
    NULL,
    NULL,
    sqlc.arg('region_id'),
    sqlc.arg('name'),
    sqlc.arg('role_ids'),
    NULL
)
RETURNING id;

-- name: CreateE2ETestCredential :exec
INSERT INTO e2e_test_credentials (
    app_user_id,
    authula_user_id,
    password_hash,
    enabled
)
VALUES (
    sqlc.arg('app_user_id'),
    sqlc.arg('authula_user_id'),
    sqlc.arg('password_hash'),
    TRUE
);

-- name: RotateE2ETestCredentialDisabled :exec
UPDATE e2e_test_credentials
SET enabled = FALSE,
    password_hash = sqlc.arg('password_hash'),
    credential_version = credential_version + 1,
    updated_at = NOW()
WHERE app_user_id = sqlc.arg('app_user_id');

-- name: SetE2ETestCredentialEnabled :exec
UPDATE e2e_test_credentials
SET enabled = sqlc.arg('enabled'),
    updated_at = NOW()
WHERE app_user_id = sqlc.arg('app_user_id');

-- name: RepairE2EAppPrincipal :execrows
UPDATE users u
SET region_id = sqlc.arg('region_id'),
    role_ids = sqlc.arg('role_ids'),
    name = sqlc.arg('name'),
    telegram_id = NULL,
    updated_at = NOW()
FROM e2e_test_credentials c
WHERE u.id = sqlc.arg('app_user_id')
  AND u.username = sqlc.arg('username')
  AND u.provider = 'e2e'
  AND u.google_sub IS NULL
  AND u.google_email IS NULL
  AND c.app_user_id = u.id
  AND c.authula_user_id = sqlc.arg('authula_user_id');

-- name: TrackE2ETestObject :execrows
INSERT INTO e2e_test_objects (
    run_id,
    e2e_actor_id,
    bucket,
    object_key,
    resource_kind
)
SELECT
    r.run_id,
    r.app_user_id,
    sqlc.arg('bucket'),
    sqlc.arg('object_key'),
    sqlc.arg('resource_kind')
FROM e2e_test_runs r
JOIN e2e_test_credentials c ON c.app_user_id = r.app_user_id
WHERE r.run_id = sqlc.arg('run_id')
  AND r.state = 'active'
  AND r.expires_at > NOW()
  AND c.enabled
ON CONFLICT (run_id, bucket, object_key) DO NOTHING;

-- name: MarkE2ETestObjectUploaded :execrows
UPDATE e2e_test_objects
SET state = 'uploaded',
    uploaded_at = COALESCE(uploaded_at, NOW()),
    last_error = NULL
WHERE run_id = sqlc.arg('run_id')
  AND bucket = sqlc.arg('bucket')
  AND object_key = sqlc.arg('object_key')
  AND state IN ('reserved', 'uploaded');

-- name: MarkE2ETestObjectDeletePending :exec
UPDATE e2e_test_objects
SET state = 'delete_pending',
    last_error = sqlc.arg('last_error')
WHERE run_id = sqlc.arg('run_id')
  AND bucket = sqlc.arg('bucket')
  AND object_key = sqlc.arg('object_key')
  AND state <> 'deleted';

-- name: MarkE2ETestObjectDeleted :execrows
UPDATE e2e_test_objects
SET state = 'deleted',
    deleted_at = COALESCE(deleted_at, NOW()),
    last_error = NULL
WHERE run_id = sqlc.arg('run_id')
  AND bucket = sqlc.arg('bucket')
  AND object_key = sqlc.arg('object_key');

-- name: ListE2ETestObjectsForRecovery :many
SELECT bucket, object_key, resource_kind, state
FROM e2e_test_objects
WHERE run_id = sqlc.arg('run_id')
  AND state <> 'deleted'
ORDER BY bucket, object_key;
