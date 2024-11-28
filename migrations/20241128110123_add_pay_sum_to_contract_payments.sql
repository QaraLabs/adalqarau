-- +goose Up
-- +goose StatementBegin
ALTER TABLE contract_payments
ALTER COLUMN contract_id SET NOT NULL,
ALTER COLUMN pay_date SET NOT NULL;

ALTER TABLE contract_payments
ADD COLUMN pay_sum FLOAT NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE contract_payments
DROP COLUMN IF EXISTS pay_sum,
ALTER COLUMN contract_id DROP NOT NULL,
ALTER COLUMN pay_date DROP NOT NULL;
-- +goose StatementEnd
