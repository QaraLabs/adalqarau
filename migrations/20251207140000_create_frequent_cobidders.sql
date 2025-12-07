-- +goose Up
-- +goose NO TRANSACTION
-- Frequent Co-bidders: Companies that frequently appear together in tenders
-- This indicator detects potential collusion by identifying pairs of suppliers
-- that consistently bid together on the same tenders.
CREATE TABLE IF NOT EXISTS frequent_cobidders (
    id SERIAL PRIMARY KEY,
    -- First participant (alphabetically sorted BIN)
    participant_bin_1 TEXT NOT NULL,
    -- Second participant (alphabetically sorted BIN)
    participant_bin_2 TEXT NOT NULL,
    -- Number of tenders where both participants appeared together
    joint_tender_count INTEGER NOT NULL DEFAULT 0,
    -- Total tenders where participant 1 appeared
    participant_1_total INTEGER NOT NULL DEFAULT 0,
    -- Total tenders where participant 2 appeared
    participant_2_total INTEGER NOT NULL DEFAULT 0,
    -- Percentage of participant 1's tenders that include participant 2
    participant_1_percentage NUMERIC NOT NULL DEFAULT 0,
    -- Percentage of participant 2's tenders that include participant 1
    participant_2_percentage NUMERIC NOT NULL DEFAULT 0,
    -- Maximum percentage between the two (used for filtering)
    max_percentage NUMERIC NOT NULL DEFAULT 0,
    -- Region ID (from the majority of their joint tenders)
    region_id INTEGER NOT NULL DEFAULT 0,
    -- Year of analysis
    year INTEGER NOT NULL DEFAULT 0,
    -- Indicator status: 1=open, 2=in_review, 3=done
    status INTEGER NOT NULL DEFAULT 1,
    -- Reason for closing the indicator
    reason TEXT,
    -- Hide from UI
    hidden BOOLEAN DEFAULT FALSE,
    -- Creation timestamp
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    -- Last update timestamp
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    -- Ensure unique pairs (BINs are sorted to avoid duplicates)
    UNIQUE (participant_bin_1, participant_bin_2, year)
);

-- Add indexes for efficient querying
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_bin1 ON frequent_cobidders (participant_bin_1);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_bin2 ON frequent_cobidders (participant_bin_2);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_percentage ON frequent_cobidders (max_percentage DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_status ON frequent_cobidders (status);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_region ON frequent_cobidders (region_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_year ON frequent_cobidders (year);

-- Add threshold configuration
INSERT INTO service_config (key, value, value_type, description)
VALUES ('frequent_cobidders_threshold', '70', 'float', 'Minimum percentage threshold for frequent co-bidders detection')
ON CONFLICT (key) DO NOTHING;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_year;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_region;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_status;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_percentage;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_bin2;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_bin1;
DROP TABLE IF EXISTS frequent_cobidders;
DELETE FROM service_config WHERE key = 'frequent_cobidders_threshold';
