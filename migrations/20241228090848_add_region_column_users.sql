-- +goose Up
-- +goose StatementBegin
ALTER TABLE users ADD COLUMN regions integer[] NOT NULL DEFAULT '{}';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users DROP COLUMN regions;
-- +goose StatementEnd
