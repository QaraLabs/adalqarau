-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE
  IF NOT EXISTS acts (
    id SERIAL PRIMARY KEY,
    contract_id BIGINT NOT NULL REFERENCES contracts (id),
    type_act TEXT NOT NULL,
    UNIQUE (contract_id, type_act)
  );

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_acts_contract_id_type_act ON acts (contract_id, type_act);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_acts_contract_id_type_act;

--
-- DROP TABLE IF EXISTS acts;
--
