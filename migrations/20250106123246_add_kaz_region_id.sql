-- +goose Up
-- +goose StatementBegin
ALTER TABLE region ADD COLUMN region_id INT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE region DROP COLUMN region_id;
-- +goose StatementEnd
