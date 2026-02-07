-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE
  IF NOT EXISTS acts (
    id SERIAL PRIMARY KEY,
    contract_id BIGINT NOT NULL REFERENCES contracts (id),
    type_act TEXT NOT NULL,
    UNIQUE (contract_id, type_act)
  );

-- +goose Down
DROP TABLE IF EXISTS acts;
