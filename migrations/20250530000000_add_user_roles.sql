-- filepath: /Users/rovasilchenko/Development/Personal/daca-api/migrations/20250530143000_add_user_roles.sql
-- +goose Up
-- +goose StatementBegin

-- Создаем таблицу ролей пользователей (справочник)
CREATE TABLE IF NOT EXISTS user_roles (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT
);

-- Добавляем базовые роли
INSERT INTO user_roles (id, name, description) VALUES
    (1, 'user', 'Обычный пользователь'),
    (2, 'admin', 'Администратор с полными правами');

-- Добавляем поле role_ids как массив целых чисел в таблицу users
ALTER TABLE users ADD COLUMN IF NOT EXISTS role_ids INTEGER[] NOT NULL DEFAULT '{1}';

-- Создаем индекс для поля role_ids (GIN индекс для массивов)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_role_ids ON users USING GIN (role_ids);

-- Назначаем базовую роль пользователя всем существующим пользователям
UPDATE users SET role_ids = '{1}' WHERE role_ids IS NULL OR role_ids = '{}';

-- Назначаем роль администратора существующим пользователям с полным доступом
UPDATE users SET role_ids = '{1,2}' WHERE username IN ('MamyrkulovD', 'DevOpsNariman');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Удаляем индекс
DROP INDEX CONCURRENTLY IF EXISTS idx_users_role_ids;

-- Удаляем поле role_ids
-- ALTER TABLE users DROP COLUMN IF EXISTS role_ids;

-- Удаляем таблицу ролей
-- DROP TABLE IF EXISTS user_roles;

-- +goose StatementEnd
