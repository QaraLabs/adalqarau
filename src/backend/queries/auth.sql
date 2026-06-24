-- name: CreateUser :exec
INSERT INTO users (username, password, region_id, name, role_ids)
VALUES (sqlc.arg('username'), sqlc.arg('password'), sqlc.arg('region_id'), sqlc.arg('name'), sqlc.arg('role_ids'));

-- name: UpsertGoogleUser :one
INSERT INTO users (
    username,
    password,
    provider,
    google_sub,
    google_email,
    region_id,
    name,
    role_ids
)
VALUES (
    sqlc.arg('username'),
    '',
    'google',
    sqlc.arg('google_sub'),
    sqlc.arg('google_email'),
    sqlc.arg('region_id'),
    sqlc.arg('name'),
    sqlc.arg('role_ids')
)
ON CONFLICT (provider, google_sub) WHERE google_sub IS NOT NULL DO UPDATE
SET
    username = EXCLUDED.username,
    google_email = EXCLUDED.google_email,
    name = CASE
        WHEN users.name IS NULL OR users.name = '' THEN EXCLUDED.name
        ELSE users.name
    END,
    region_id = CASE
        WHEN users.region_id IS NULL OR cardinality(users.region_id) = 0 THEN EXCLUDED.region_id
        ELSE users.region_id
    END,
    role_ids = CASE
        WHEN users.role_ids IS NULL OR cardinality(users.role_ids) = 0 THEN EXCLUDED.role_ids
        ELSE users.role_ids
    END,
    updated_at = NOW()
RETURNING id, username, password, provider, google_sub, google_email, region_id, name, role_ids, telegram_id;

-- name: DeleteUser :execrows
DELETE FROM users WHERE id = sqlc.arg('id');

-- name: ListUsers :many
SELECT id, username, password, provider, google_sub, google_email, region_id, name, role_ids, telegram_id
FROM users
ORDER BY id;

-- name: SearchUsers :many
SELECT id, username, password, provider, google_sub, google_email, region_id, name, role_ids, telegram_id
FROM users
WHERE (
    sqlc.arg('search')::text = ''
    OR username ILIKE '%' || sqlc.arg('search')::text || '%'
    OR name ILIKE '%' || sqlc.arg('search')::text || '%'
)
AND (
    sqlc.arg('role_id')::int = 0
    OR sqlc.arg('role_id')::int = ANY(role_ids)
)
ORDER BY id;

-- name: GetUserByCredentials :one
SELECT id, username, password, provider, google_sub, google_email, region_id, name, role_ids, telegram_id
FROM users
WHERE username = sqlc.arg('username') AND password = sqlc.arg('password');

-- name: GetAuthUserByUsername :one
SELECT id, username, password, provider, google_sub, google_email, region_id, name, role_ids, telegram_id
FROM users
WHERE username = sqlc.arg('username');

-- name: UserExists :one
SELECT EXISTS (
    SELECT 1 FROM users WHERE username = sqlc.arg('username')
);

-- name: UpdateUserRegions :exec
UPDATE users
SET region_id = sqlc.arg('region_id')
WHERE id = sqlc.arg('id');

-- name: UpdateUserPassword :exec
UPDATE users SET password = sqlc.arg('password') WHERE id = sqlc.arg('id');

-- name: UpdateUserName :exec
UPDATE users
SET name = sqlc.arg('name')
WHERE id = sqlc.arg('id');

-- name: AddUserRole :exec
UPDATE users
SET role_ids = array_append(role_ids, sqlc.arg('role_id')::int)
WHERE id = sqlc.arg('id') AND NOT (sqlc.arg('role_id')::int = ANY(role_ids));

-- name: RemoveUserRole :exec
UPDATE users
SET role_ids = array_remove(role_ids, sqlc.arg('role_id')::int)
WHERE id = sqlc.arg('id');

-- name: GetUserRoles :one
SELECT role_ids
FROM users
WHERE id = sqlc.arg('id');

-- name: SetUserRoles :exec
UPDATE users
SET role_ids = sqlc.arg('role_ids')
WHERE id = sqlc.arg('id');
