-- +goose Up
-- +goose StatementBegin
ALTER TABLE company
  DROP CONSTRAINT IF EXISTS chk_company_bin_not_empty;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
SELECT
  'down SQL query';

-- +goose StatementEnd
