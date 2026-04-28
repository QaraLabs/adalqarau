-- name: UpsertBlacklistedToken :exec
INSERT INTO auth_token_blacklist (token_hash, expires_at)
VALUES ($1, $2)
ON CONFLICT (token_hash) DO UPDATE SET expires_at = EXCLUDED.expires_at;

-- name: IsTokenBlacklisted :one
SELECT EXISTS(
    SELECT 1
    FROM auth_token_blacklist
    WHERE token_hash = $1 AND expires_at > NOW()
);

-- name: UpsertUserTokenInvalidation :exec
INSERT INTO auth_user_token_invalidations (user_id, invalidated_at, expires_at, updated_at)
VALUES ($1, $2, $3, NOW())
ON CONFLICT (user_id) DO UPDATE SET
    invalidated_at = EXCLUDED.invalidated_at,
    expires_at = EXCLUDED.expires_at,
    updated_at = NOW();

-- name: RevokeUserRefreshTokens :exec
UPDATE auth_refresh_sessions
SET revoked_at = NOW()
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: GetUserTokenInvalidatedAt :one
SELECT invalidated_at
FROM auth_user_token_invalidations
WHERE user_id = $1 AND expires_at > NOW();

-- name: UpsertRefreshSession :exec
INSERT INTO auth_refresh_sessions (
    token_hash,
    user_id,
    remember_me,
    expires_at,
    created_at,
    last_used_at
)
VALUES ($1, $2, $3, $4, NOW(), NOW())
ON CONFLICT (token_hash) DO UPDATE SET
    user_id = EXCLUDED.user_id,
    remember_me = EXCLUDED.remember_me,
    expires_at = EXCLUDED.expires_at,
    revoked_at = NULL,
    last_used_at = NOW();

-- name: LockRefreshSession :one
SELECT 1::int AS marker
FROM auth_refresh_sessions
WHERE token_hash = $1
    AND user_id = $2
    AND revoked_at IS NULL
    AND expires_at > NOW()
FOR UPDATE;

-- name: RevokeRefreshSession :exec
UPDATE auth_refresh_sessions
SET revoked_at = NOW(), last_used_at = NOW()
WHERE token_hash = $1;

-- name: InsertRefreshSession :exec
INSERT INTO auth_refresh_sessions (
    token_hash,
    user_id,
    remember_me,
    expires_at,
    created_at,
    last_used_at
)
VALUES ($1, $2, $3, $4, NOW(), NOW());

-- name: CleanupExpiredBlacklistedTokens :exec
DELETE FROM auth_token_blacklist WHERE expires_at <= NOW();

-- name: CleanupExpiredUserTokenInvalidations :exec
DELETE FROM auth_user_token_invalidations WHERE expires_at <= NOW();

-- name: CleanupExpiredRefreshSessions :exec
DELETE FROM auth_refresh_sessions WHERE expires_at <= NOW();
