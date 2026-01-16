-- +goose Up
-- +goose StatementBegin
-- Rename and move indicator tables to 'indicators' schema
-- ALTER TABLE ... SET SCHEMA preserves all indexes, constraints, and sequences

-- contract_diffs → indicators.contract_sum_increase
-- Detach sequence ownership before schema change to avoid dependency issues
ALTER SEQUENCE public.contract_diffs_id_seq OWNED BY NONE;
ALTER TABLE public.contract_diffs RENAME TO contract_sum_increase;
ALTER TABLE public.contract_sum_increase SET SCHEMA indicators;
ALTER SEQUENCE public.contract_diffs_id_seq RENAME TO contract_sum_increase_id_seq;
ALTER SEQUENCE public.contract_sum_increase_id_seq SET SCHEMA indicators;
ALTER SEQUENCE indicators.contract_sum_increase_id_seq OWNED BY indicators.contract_sum_increase.id;

-- dumping_contracts → indicators.super_dumping
ALTER SEQUENCE public.dumping_contracts_id_seq OWNED BY NONE;
ALTER TABLE public.dumping_contracts RENAME TO super_dumping;
ALTER TABLE public.super_dumping SET SCHEMA indicators;
ALTER SEQUENCE public.dumping_contracts_id_seq RENAME TO super_dumping_id_seq;
ALTER SEQUENCE public.super_dumping_id_seq SET SCHEMA indicators;
ALTER SEQUENCE indicators.super_dumping_id_seq OWNED BY indicators.super_dumping.id;

-- minimal_dumping_contracts → indicators.minimal_dumping
ALTER SEQUENCE public.minimal_dumping_contracts_id_seq OWNED BY NONE;
ALTER TABLE public.minimal_dumping_contracts RENAME TO minimal_dumping;
ALTER TABLE public.minimal_dumping SET SCHEMA indicators;
ALTER SEQUENCE public.minimal_dumping_contracts_id_seq RENAME TO minimal_dumping_id_seq;
ALTER SEQUENCE public.minimal_dumping_id_seq SET SCHEMA indicators;
ALTER SEQUENCE indicators.minimal_dumping_id_seq OWNED BY indicators.minimal_dumping.id;

-- problematic_contracts → indicators.accelerated_payments
ALTER TABLE public.problematic_contracts RENAME TO accelerated_payments;
ALTER TABLE public.accelerated_payments SET SCHEMA indicators;
-- Note: problematic_contracts uses BIGINT id, no sequence

-- anomalous_prices stays with same name
ALTER SEQUENCE public.anomalous_prices_id_seq OWNED BY NONE;
ALTER TABLE public.anomalous_prices SET SCHEMA indicators;
ALTER SEQUENCE public.anomalous_prices_id_seq SET SCHEMA indicators;
ALTER SEQUENCE indicators.anomalous_prices_id_seq OWNED BY indicators.anomalous_prices.id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Move tables back to public schema and restore original names

-- anomalous_prices
ALTER SEQUENCE indicators.anomalous_prices_id_seq OWNED BY NONE;
ALTER TABLE indicators.anomalous_prices SET SCHEMA public;
ALTER SEQUENCE indicators.anomalous_prices_id_seq SET SCHEMA public;
ALTER SEQUENCE public.anomalous_prices_id_seq OWNED BY public.anomalous_prices.id;

-- accelerated_payments → problematic_contracts
ALTER TABLE indicators.accelerated_payments SET SCHEMA public;
ALTER TABLE public.accelerated_payments RENAME TO problematic_contracts;

-- minimal_dumping → minimal_dumping_contracts
ALTER SEQUENCE indicators.minimal_dumping_id_seq OWNED BY NONE;
ALTER TABLE indicators.minimal_dumping SET SCHEMA public;
ALTER TABLE public.minimal_dumping RENAME TO minimal_dumping_contracts;
ALTER SEQUENCE indicators.minimal_dumping_id_seq SET SCHEMA public;
ALTER SEQUENCE public.minimal_dumping_id_seq RENAME TO minimal_dumping_contracts_id_seq;
ALTER SEQUENCE public.minimal_dumping_contracts_id_seq OWNED BY public.minimal_dumping_contracts.id;

-- super_dumping → dumping_contracts
ALTER SEQUENCE indicators.super_dumping_id_seq OWNED BY NONE;
ALTER TABLE indicators.super_dumping SET SCHEMA public;
ALTER TABLE public.super_dumping RENAME TO dumping_contracts;
ALTER SEQUENCE indicators.super_dumping_id_seq SET SCHEMA public;
ALTER SEQUENCE public.super_dumping_id_seq RENAME TO dumping_contracts_id_seq;
ALTER SEQUENCE public.dumping_contracts_id_seq OWNED BY public.dumping_contracts.id;

-- contract_sum_increase → contract_diffs
ALTER SEQUENCE indicators.contract_sum_increase_id_seq OWNED BY NONE;
ALTER TABLE indicators.contract_sum_increase SET SCHEMA public;
ALTER TABLE public.contract_sum_increase RENAME TO contract_diffs;
ALTER SEQUENCE indicators.contract_sum_increase_id_seq SET SCHEMA public;
ALTER SEQUENCE public.contract_sum_increase_id_seq RENAME TO contract_diffs_id_seq;
ALTER SEQUENCE public.contract_diffs_id_seq OWNED BY public.contract_diffs.id;
-- +goose StatementEnd
