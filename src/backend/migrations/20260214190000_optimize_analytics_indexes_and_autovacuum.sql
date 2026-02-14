-- +goose Up
-- +goose NO TRANSACTION

-- Remove redundant/unused indexes that add write overhead.
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_pi_years_year;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_pi_years_region;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_pi_years_supplier_year;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_customers_only;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_company_suppliers_only;

-- Speed up yearly pair+trade method aggregation used by analytics refresh.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_year_pair_trade_method
    ON contracts (fin_year, customer_bin, supplier_bin, fakt_trade_name)
    WHERE fakt_trade_name <> ''
      AND customer_bin IS NOT NULL
      AND supplier_bin IS NOT NULL;

-- Fast detection of tenders that contain direct procurement methods.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_direct_tenders
    ON contracts (trd_buy_id, fin_year)
    WHERE trd_buy_id > 0
      AND fakt_trade_name IN (
          'Из одного источника по несостоявшимся закупкам',
          'Из одного источника по несостоявшимся закупкам не ГЗ',
          'Из одного источника путем прямого заключения договора',
          'Из одного источника путем прямого заключения договора (не ГЗ)',
          'Из одного источника путем прямого заключения договора по питанию обучающихся'
      );

-- Tune autovacuum for biggest/high-churn tables.
ALTER TABLE public.contracts
    SET (
        autovacuum_vacuum_scale_factor = 0.02,
        autovacuum_analyze_scale_factor = 0.01,
        autovacuum_vacuum_threshold = 50000,
        autovacuum_analyze_threshold = 25000
    );

ALTER TABLE public.contract_plans
    SET (
        autovacuum_vacuum_scale_factor = 0.02,
        autovacuum_analyze_scale_factor = 0.01,
        autovacuum_vacuum_threshold = 100000,
        autovacuum_analyze_threshold = 50000
    );

ALTER TABLE public.tender_participants
    SET (
        autovacuum_vacuum_scale_factor = 0.02,
        autovacuum_analyze_scale_factor = 0.01,
        autovacuum_vacuum_threshold = 80000,
        autovacuum_analyze_threshold = 40000
    );

ALTER TABLE partnerships.partnership_intensity_years
    SET (
        autovacuum_vacuum_scale_factor = 0.02,
        autovacuum_analyze_scale_factor = 0.01,
        autovacuum_vacuum_threshold = 60000,
        autovacuum_analyze_threshold = 30000
    );

-- +goose Down
-- +goose NO TRANSACTION

ALTER TABLE partnerships.partnership_intensity_years
    RESET (autovacuum_vacuum_scale_factor, autovacuum_analyze_scale_factor,
           autovacuum_vacuum_threshold, autovacuum_analyze_threshold);

ALTER TABLE public.tender_participants
    RESET (autovacuum_vacuum_scale_factor, autovacuum_analyze_scale_factor,
           autovacuum_vacuum_threshold, autovacuum_analyze_threshold);

ALTER TABLE public.contract_plans
    RESET (autovacuum_vacuum_scale_factor, autovacuum_analyze_scale_factor,
           autovacuum_vacuum_threshold, autovacuum_analyze_threshold);

ALTER TABLE public.contracts
    RESET (autovacuum_vacuum_scale_factor, autovacuum_analyze_scale_factor,
           autovacuum_vacuum_threshold, autovacuum_analyze_threshold);

DROP INDEX CONCURRENTLY IF EXISTS public.idx_contracts_direct_tenders;
DROP INDEX CONCURRENTLY IF EXISTS public.idx_contracts_year_pair_trade_method;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_customers_only
    ON company (customer, name_ru)
    INCLUDE (pid, bin, full_name_ru)
    WHERE customer = 1;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_suppliers_only
    ON company (supplier, name_ru)
    INCLUDE (pid, bin, full_name_ru)
    WHERE supplier = 1;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_pi_years_supplier_year
    ON partnerships.partnership_intensity_years (supplier_bin, year)
    WHERE year > 0;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_pi_years_region
    ON partnerships.partnership_intensity_years (region_id)
    WHERE region_id > 0;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_pi_years_year
    ON partnerships.partnership_intensity_years (year);
