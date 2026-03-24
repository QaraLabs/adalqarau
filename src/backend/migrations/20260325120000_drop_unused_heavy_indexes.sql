-- +goose Up
-- +goose NO TRANSACTION
-- All indexes below have idx_scan = 0 (never used since DB started).
-- Removing them reclaims ~18 GB of disk and reduces write amplification.

-- contract_plans (2437 MB): idx_contract_amount includes contract_id as prefix,
-- making it a superset of idx_contract_plans_contract_id for amount > 0 queries.
-- The LATERAL join in indicator processing uses hash join, not index scan.
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_plans_contract_amount;

-- contracts: analytics/sorting/covering indexes built speculatively, never used by any query
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_trade_method_analytics;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_year_pair_trade_method;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_join_covering;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_root_processing;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_fakt_sum_sort;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_contract_sum_sort;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_crdate;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_trd_buy_fin_year;

-- company: large covering index (720 MB) with all columns — never used; company_pkey is used instead
DROP INDEX CONCURRENTLY IF EXISTS idx_company_bin_covering_optimized;

-- tender_participants: single-column trd_buy_id (678 MB) superseded by (trd_buy_id, supplier_bin)
DROP INDEX CONCURRENTLY IF EXISTS idx_tender_participants_trd_buy_id;

-- partnership_intensity_years: status index on 17 GB table, never used
DROP INDEX CONCURRENTLY IF EXISTS idx_pi_years_status;

-- partnership_intensity_years: customer/supplier year lookups, never used
DROP INDEX CONCURRENTLY IF EXISTS idx_pi_years_customer_year;
DROP INDEX CONCURRENTLY IF EXISTS idx_pi_years_supplier_bin_year;

-- contract_plans: enstru_code lookup, never used
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_plans_enstru_code;

-- +goose Down
-- +goose NO TRANSACTION

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_plans_contract_amount
    ON public.contract_plans (contract_id, amount) WHERE amount > 0;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_trade_method_analytics
    ON public.contracts (fakt_trade_name, fin_year, region_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_year_pair_trade_method
    ON public.contracts (fin_year, customer_bin, supplier_bin, fakt_trade_name);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_join_covering
    ON public.contracts (id) INCLUDE (contract_sum, fakt_sum);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_root_processing
    ON public.contracts (root_id, id, fin_year, customer_bin, supplier_bin);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_fakt_sum_sort
    ON public.contracts (fakt_sum DESC NULLS LAST, id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_contract_sum_sort
    ON public.contracts (contract_sum DESC NULLS LAST, id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_crdate
    ON public.contracts (crdate);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_trd_buy_fin_year
    ON public.contracts (trd_buy_id, fin_year);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_bin_covering_optimized
    ON public.company (bin)
    INCLUDE (pid, name_ru, full_name_ru, email, phone, website, country_code,
             qvazi, customer, organizer, mark_national_company, year, supplier, type_supplier);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participants_trd_buy_id
    ON public.tender_participants (trd_buy_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_pi_years_status
    ON partnerships.partnership_intensity_years (status);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_pi_years_customer_year
    ON partnerships.partnership_intensity_years (customer_bin, year) WHERE year > 0;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_pi_years_supplier_bin_year
    ON partnerships.partnership_intensity_years (supplier_bin, year) WHERE year > 0;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_plans_enstru_code
    ON public.contract_plans (ref_enstru_code) WHERE ref_enstru_code IS NOT NULL;
