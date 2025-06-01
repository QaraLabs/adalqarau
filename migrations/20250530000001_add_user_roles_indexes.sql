-- +goose Up
-- +goose NO TRANSACTION
-- Создаем индекс для поля role_ids (GIN индекс для массивов)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_role_ids ON users USING GIN (role_ids);

-- +goose Down
-- Удаляем индекс
DROP INDEX CONCURRENTLY IF EXISTS idx_users_role_ids;
