-- +goose Up
SET LOCAL lock_timeout = '30s';
LOCK TABLE acts, contract_payments, contract_plans IN ACCESS EXCLUSIVE MODE;
ALTER TABLE acts
  DROP CONSTRAINT IF EXISTS acts_contract_id_fkey;
ALTER TABLE contract_payments
  DROP CONSTRAINT IF EXISTS contract_payments_contract_id_fkey;
ALTER TABLE contract_plans
  DROP CONSTRAINT IF EXISTS contract_plans_contract_id_fkey;

-- +goose Down
SET LOCAL lock_timeout = '30s';
LOCK TABLE acts, contract_payments, contract_plans IN ACCESS EXCLUSIVE MODE;
ALTER TABLE acts
  ADD CONSTRAINT acts_contract_id_fkey
  FOREIGN KEY (contract_id) REFERENCES contracts (id) NOT VALID;
ALTER TABLE contract_payments
  ADD CONSTRAINT contract_payments_contract_id_fkey
  FOREIGN KEY (contract_id) REFERENCES contracts (id) NOT VALID;
ALTER TABLE contract_plans
  ADD CONSTRAINT contract_plans_contract_id_fkey
  FOREIGN KEY (contract_id) REFERENCES contracts (id) NOT VALID;
ALTER TABLE acts VALIDATE CONSTRAINT acts_contract_id_fkey;
ALTER TABLE contract_payments VALIDATE CONSTRAINT contract_payments_contract_id_fkey;
ALTER TABLE contract_plans VALIDATE CONSTRAINT contract_plans_contract_id_fkey;
