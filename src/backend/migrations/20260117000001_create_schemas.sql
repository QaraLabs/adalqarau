-- +goose Up
-- +goose StatementBegin
CREATE SCHEMA IF NOT EXISTS indicators;
CREATE SCHEMA IF NOT EXISTS partnerships;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP SCHEMA IF EXISTS partnerships CASCADE;
DROP SCHEMA IF EXISTS indicators CASCADE;
-- +goose StatementEnd
