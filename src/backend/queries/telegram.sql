-- name: GetTelegramUserByUsername :one
SELECT id, username, telegram_id
FROM users
WHERE username = $1;

-- name: UpdateUserTelegramID :exec
UPDATE users
SET telegram_id = $1, updated_at = NOW()
WHERE username = $2;
