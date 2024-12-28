-- +goose Up
-- +goose StatementBegin
CREATE TABLE region (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS region;
-- +goose StatementEnd
