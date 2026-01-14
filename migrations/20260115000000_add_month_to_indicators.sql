-- +goose Up
-- +goose NO TRANSACTION
-- Add month column to indicator tables for more granular time-based analysis
-- This enables "early year" logic (months 1-3) to include previous year's last 3 months
-- NOTE: Tables are truncated because unique constraints change. Data will be repopulated by cronjobs.

-- 1. Add month column to anomalous_prices
-- Truncate first to handle unique constraint changes safely
TRUNCATE TABLE anomalous_prices RESTART IDENTITY CASCADE;
ALTER TABLE anomalous_prices ADD COLUMN IF NOT EXISTS month INTEGER NOT NULL DEFAULT 0;

-- Index for year+month filtering (anomalous_prices uses different unique constraint)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_year_month
    ON anomalous_prices(year, month);

-- 2. Add month column to frequent_cobidders (pairs)
TRUNCATE TABLE frequent_cobidders RESTART IDENTITY CASCADE;
ALTER TABLE frequent_cobidders ADD COLUMN IF NOT EXISTS month INTEGER NOT NULL DEFAULT 0;

-- Drop old unique constraint and create new one with month
ALTER TABLE frequent_cobidders DROP CONSTRAINT IF EXISTS frequent_cobidders_participant_bin_1_participant_bin_2_year_key;
-- squawk:ignore-next-statement (table is truncated above, so this is safe)
ALTER TABLE frequent_cobidders ADD CONSTRAINT frequent_cobidders_unique_with_month
    UNIQUE (participant_bin_1, participant_bin_2, year, month);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_year_month
    ON frequent_cobidders(year, month);

-- 3. Add month column to frequent_cobidders_3 (triples)
TRUNCATE TABLE frequent_cobidders_3 RESTART IDENTITY CASCADE;
ALTER TABLE frequent_cobidders_3 ADD COLUMN IF NOT EXISTS month INTEGER NOT NULL DEFAULT 0;

-- Drop old unique constraint and create new one with month
ALTER TABLE frequent_cobidders_3 DROP CONSTRAINT IF EXISTS frequent_cobidders_3_participant_bin_1_participant_bin_2_pa_key;
-- squawk:ignore-next-statement (table is truncated above, so this is safe)
ALTER TABLE frequent_cobidders_3 ADD CONSTRAINT frequent_cobidders_3_unique_with_month
    UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3, year, month);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_3_year_month
    ON frequent_cobidders_3(year, month);

-- 4. Add month column to frequent_cobidders_4 (quadruples)
TRUNCATE TABLE frequent_cobidders_4 RESTART IDENTITY CASCADE;
ALTER TABLE frequent_cobidders_4 ADD COLUMN IF NOT EXISTS month INTEGER NOT NULL DEFAULT 0;

-- Drop old unique constraint and create new one with month
ALTER TABLE frequent_cobidders_4 DROP CONSTRAINT IF EXISTS frequent_cobidders_4_participant_bin_1_participant_bin_2_pa_key;
-- squawk:ignore-next-statement (table is truncated above, so this is safe)
ALTER TABLE frequent_cobidders_4 ADD CONSTRAINT frequent_cobidders_4_unique_with_month
    UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year, month);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_4_year_month
    ON frequent_cobidders_4(year, month);

-- 5. Add month column to customer_supplier_pairs
TRUNCATE TABLE customer_supplier_pairs RESTART IDENTITY CASCADE;
ALTER TABLE customer_supplier_pairs ADD COLUMN IF NOT EXISTS month INTEGER NOT NULL DEFAULT 0;

-- Drop old unique constraint and create new one with month
DROP INDEX IF EXISTS idx_customer_supplier_pairs_customer_supplier_year;
CREATE UNIQUE INDEX idx_customer_supplier_pairs_customer_supplier_year_month
    ON customer_supplier_pairs(customer_bin, supplier_bin, year, month);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_year_month
    ON customer_supplier_pairs(year, month);

-- +goose Down
-- +goose NO TRANSACTION
-- Revert month column additions

-- 5. customer_supplier_pairs
DROP INDEX IF EXISTS idx_customer_supplier_pairs_year_month;
DROP INDEX IF EXISTS idx_customer_supplier_pairs_customer_supplier_year_month;
CREATE UNIQUE INDEX idx_customer_supplier_pairs_customer_supplier_year
    ON customer_supplier_pairs(customer_bin, supplier_bin, year);
ALTER TABLE customer_supplier_pairs DROP COLUMN IF EXISTS month;

-- 4. frequent_cobidders_4
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_4_year_month;
ALTER TABLE frequent_cobidders_4 DROP CONSTRAINT IF EXISTS frequent_cobidders_4_unique_with_month;
-- squawk:ignore-next-statement (restoring old constraint on rollback)
ALTER TABLE frequent_cobidders_4 ADD CONSTRAINT frequent_cobidders_4_participant_bin_1_participant_bin_2_pa_key
    UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year);
ALTER TABLE frequent_cobidders_4 DROP COLUMN IF EXISTS month;

-- 3. frequent_cobidders_3
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_3_year_month;
ALTER TABLE frequent_cobidders_3 DROP CONSTRAINT IF EXISTS frequent_cobidders_3_unique_with_month;
-- squawk:ignore-next-statement (restoring old constraint on rollback)
ALTER TABLE frequent_cobidders_3 ADD CONSTRAINT frequent_cobidders_3_participant_bin_1_participant_bin_2_pa_key
    UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3, year);
ALTER TABLE frequent_cobidders_3 DROP COLUMN IF EXISTS month;

-- 2. frequent_cobidders
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_year_month;
ALTER TABLE frequent_cobidders DROP CONSTRAINT IF EXISTS frequent_cobidders_unique_with_month;
-- squawk:ignore-next-statement (restoring old constraint on rollback)
ALTER TABLE frequent_cobidders ADD CONSTRAINT frequent_cobidders_participant_bin_1_participant_bin_2_year_key
    UNIQUE (participant_bin_1, participant_bin_2, year);
ALTER TABLE frequent_cobidders DROP COLUMN IF EXISTS month;

-- 1. anomalous_prices
DROP INDEX CONCURRENTLY IF EXISTS idx_anomalous_prices_year_month;
ALTER TABLE anomalous_prices DROP COLUMN IF EXISTS month;
