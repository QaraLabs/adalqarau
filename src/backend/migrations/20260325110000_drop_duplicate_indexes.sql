-- +goose Up
-- +goose NO TRANSACTION

-- tender_participants: idx_trd_supplier is identical to idx_trd_buy_bin_suspicious (same columns)
DROP INDEX CONCURRENTLY IF EXISTS idx_tender_participants_trd_supplier;

-- acts: idx_acts_contract_id_type_act duplicates the unique constraint on same columns
DROP INDEX CONCURRENTLY IF EXISTS idx_acts_contract_id_type_act;

-- contract_payments: regular index duplicates the unique constraint on same columns
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_payments_contract_id_pay_date;

-- contract_sum_increase: old names from before table rename, identical to new-name indexes
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_diffs_last_id;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_diffs_first_id;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_diffs_pagination_fakt_sum;

-- contracts: idx_direct_tenders is a partial subset of idx_trd_buy_fin_year (same leading columns)
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_direct_tenders;

-- contract_sum_increase: count_optimized has no region_id > 0 restriction, main_filter is more selective
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_diffs_count_optimized;

-- accelerated_payments: same pattern
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_problematic_contracts_count_optimized;

-- super_dumping: same pattern
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_dumping_contracts_count_optimized;

-- super_dumping: fakt_trade_name is a full index; trade_methods_distinct is partial (WHERE != '')
-- the partial one is smaller and used for DISTINCT queries
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_dumping_contracts_fakt_trade_name;

-- super_dumping: years_distinct (WHERE year > 0) is more selective than full year index
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_dumping_contracts_year;

-- company: bin_prefix uses text_pattern_ops for LIKE prefix queries, but bin is always exact-matched
DROP INDEX CONCURRENTLY IF EXISTS idx_company_bin_prefix;

-- +goose Down
-- +goose NO TRANSACTION

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participants_trd_supplier
    ON public.tender_participants (trd_buy_id, supplier_bin);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_acts_contract_id_type_act
    ON public.acts (contract_id, type_act);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_payments_contract_id_pay_date
    ON public.contract_payments (contract_id, pay_date);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_last_id
    ON indicators.contract_sum_increase (last_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_first_id
    ON indicators.contract_sum_increase (first_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_pagination_fakt_sum
    ON indicators.contract_sum_increase (status, last_id) WHERE status = 1;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_direct_tenders
    ON public.contracts (trd_buy_id, fin_year)
    WHERE trd_buy_id > 0 AND fakt_trade_name = ANY (ARRAY[
        'Из одного источника по несостоявшимся закупкам',
        'Из одного источника по несостоявшимся закупкам не ГЗ',
        'Из одного источника путем прямого заключения договора',
        'Из одного источника путем прямого заключения договора (не ГЗ)',
        'Из одного источника путем прямого заключения договора по питанию обучающихся'
    ]);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_count_optimized
    ON indicators.contract_sum_increase (status, region_id, year, fakt_trade_name)
    WHERE status IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_count_optimized
    ON indicators.accelerated_payments (status, region_id, year, fakt_trade_name)
    WHERE status IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_count_optimized
    ON indicators.super_dumping (status, region_id, year, fakt_trade_name)
    WHERE status IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_fakt_trade_name
    ON indicators.super_dumping (fakt_trade_name);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_year
    ON indicators.super_dumping (year);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_bin_prefix
    ON public.company (bin text_pattern_ops)
    WHERE bin IS NOT NULL AND length(bin) >= 3;
