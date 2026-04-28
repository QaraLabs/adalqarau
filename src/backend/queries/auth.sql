-- name: CreateUser :exec
INSERT INTO users (username, password, region_id, name, role_ids)
VALUES ($1, $2, $3, $4, $5);

-- name: DeleteUser :execrows
DELETE FROM users WHERE id = $1;

-- name: ListUsers :many
SELECT id, username, region_id, name, role_ids, telegram_id
FROM users
ORDER BY id;

-- name: GetUserByCredentials :one
SELECT id, username, password, region_id, name, role_ids, telegram_id
FROM users
WHERE username = $1 AND password = $2;

-- name: GetAuthUserByUsername :one
SELECT id, username, password, region_id, name, role_ids, telegram_id
FROM users
WHERE username = $1;

-- name: UserExists :one
SELECT EXISTS (
    SELECT 1 FROM users WHERE username = $1
);

-- name: UpdateUserRegions :exec
UPDATE users
SET region_id = $2
WHERE id = $1;

-- name: UpdateUserPassword :exec
UPDATE users SET password = $1 WHERE id = $2;

-- name: UpdateUserName :exec
UPDATE users
SET name = $2
WHERE id = $1;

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
WHERE id = $1;

-- name: SetUserRoles :exec
UPDATE users
SET role_ids = $2
WHERE id = $1;
