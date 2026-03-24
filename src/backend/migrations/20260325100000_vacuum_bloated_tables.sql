-- +goose Up
-- +goose NO TRANSACTION

VACUUM ANALYZE public.contract_payments;
VACUUM ANALYZE public.job_telemetry;
VACUUM ANALYZE public.company;
VACUUM ANALYZE public.contracts;
VACUUM ANALYZE public.tender_participants;
VACUUM ANALYZE public.contract_plans;

-- +goose Down
