-- name: GetTelegramUserByUsername :one
SELECT id, username, telegram_id
FROM users
WHERE username = sqlc.arg('username');

-- name: UpdateUserTelegramID :exec
UPDATE users
SET telegram_id = sqlc.arg('telegram_id'), updated_at = NOW()
WHERE username = sqlc.arg('username');
