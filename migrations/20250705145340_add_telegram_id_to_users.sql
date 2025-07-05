-- +goose NO TRANSACTION
-- +goose Up
-- +goose StatementBegin
ALTER TABLE users
  ADD COLUMN IF NOT EXISTS telegram_id bigint;

-- +goose StatementEnd
-- +goose StatementBegin
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_telegram_id ON users(telegram_id)
WHERE
  telegram_id IS NOT NULL;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP INDEX CONCURRENTLY IF EXISTS idx_users_telegram_id;

-- ALTER TABLE users
--   DROP COLUMN IF EXISTS telegram_id;
-- +goose StatementEnd
