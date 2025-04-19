-- +goose Up
-- +goose StatementBegin
ALTER TABLE public.contract_plans
DROP CONSTRAINT contract_plans_pkey,
ADD CONSTRAINT contract_plans_pkey PRIMARY KEY (id, contract_id);
TRUNCATE TABLE dumping_contracts;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE public.contract_plans
DROP CONSTRAINT contract_plans_pkey,
ADD CONSTRAINT contract_plans_pkey PRIMARY KEY (id);
-- +goose StatementEnd
