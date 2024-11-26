-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS acts (
  id SERIAL PRIMARY KEY,
  contract_id BIGINT REFERENCES contracts(id),
  type_act TEXT,
  UNIQUE(contract_id, type_act)
);
CREATE UNIQUE INDEX idx_acts_unique ON acts(contract_id, type_act);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_acts_unique;
DROP TABLE IF EXISTS acts;
-- +goose StatementEnd
