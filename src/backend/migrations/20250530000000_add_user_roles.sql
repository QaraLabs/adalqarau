-- +goose Up
-- +goose NO TRANSACTION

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

-- Назначаем базовую роль пользователя всем существующим пользователям
UPDATE users SET role_ids = '{1}' WHERE role_ids IS NULL OR role_ids = '{}';

-- Назначаем роль администратора существующим пользователям с полным доступом
UPDATE users SET role_ids = '{1,2}' WHERE username IN ('MamyrkulovD', 'DevOpsNariman');

-- +goose Down
-- ALTER TABLE users DROP COLUMN IF EXISTS role_ids;
-- DROP TABLE IF EXISTS user_roles;
