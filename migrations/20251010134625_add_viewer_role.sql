-- +goose Up
INSERT INTO user_roles (id, name, description)
VALUES (3, 'viewer', 'Зритель, имеет только права на чтение')
    ON CONFLICT (id) DO NOTHING;

-- +goose Down
DELETE FROM user_roles WHERE id = 3;