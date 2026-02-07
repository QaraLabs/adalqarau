-- +goose Up
-- Add generated column for bins validity check (replaces CASE expression in ORDER BY)
ALTER TABLE indicators.contract_fragmentation
ADD COLUMN IF NOT EXISTS has_invalid_bins boolean
GENERATED ALWAYS AS (
    customer_bin IS NULL OR TRIM(customer_bin) = '' OR supplier_bin IS NULL OR TRIM(supplier_bin) = ''
) STORED;

-- +goose StatementBegin
-- Create index on generated column for optimized sorting
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_cf_year_invalid_bins_total_sum') THEN
        CREATE INDEX idx_cf_year_invalid_bins_total_sum
        ON indicators.contract_fragmentation (year, has_invalid_bins, total_sum DESC)
        WHERE hidden = false;
    END IF;
END$$;
-- +goose StatementEnd

-- +goose Down
DROP INDEX IF EXISTS indicators.idx_cf_year_invalid_bins_total_sum;
ALTER TABLE indicators.contract_fragmentation DROP COLUMN IF EXISTS has_invalid_bins;
