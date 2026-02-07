-- +goose Up
-- +goose NO TRANSACTION
-- Frequent Co-bidders Groups: Tables for 3 and 4 participant combinations
-- This extends the existing frequent_cobidders (pairs) to detect larger collusion groups.

-- Table for triples (3 participants)
CREATE TABLE IF NOT EXISTS frequent_cobidders_3 (
    id SERIAL PRIMARY KEY,
    -- Participants (alphabetically sorted BINs)
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    participant_bin_3 TEXT NOT NULL,
    -- Number of tenders where all three participants appeared together
    joint_tender_count INTEGER NOT NULL DEFAULT 0,
    -- Total tenders for each participant
    participant_1_total INTEGER NOT NULL DEFAULT 0,
    participant_2_total INTEGER NOT NULL DEFAULT 0,
    participant_3_total INTEGER NOT NULL DEFAULT 0,
    -- Percentage of each participant's tenders that are joint
    participant_1_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_2_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_3_percentage NUMERIC NOT NULL DEFAULT 0,
    -- Maximum percentage among all participants (used for filtering)
    max_percentage NUMERIC NOT NULL DEFAULT 0,
    -- Region ID (from the majority of their joint tenders)
    region_id INTEGER NOT NULL DEFAULT 0,
    -- Year of analysis
    year INTEGER NOT NULL DEFAULT 0,
    -- Indicator status: 1=open, 2=in_review, 3=done
    status INTEGER NOT NULL DEFAULT 1,
    -- Reason for closing the indicator
    reason TEXT,
    -- Login of user who took this indicator in progress
    assigned_to TEXT,
    -- Hide from UI
    hidden BOOLEAN DEFAULT FALSE,
    -- Timestamps
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    -- Ensure unique triples (BINs are sorted to avoid duplicates)
    UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3, year)
);

-- Indexes for triples
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_3_bin1 ON frequent_cobidders_3 (participant_bin_1);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_3_bin2 ON frequent_cobidders_3 (participant_bin_2);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_3_bin3 ON frequent_cobidders_3 (participant_bin_3);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_3_percentage ON frequent_cobidders_3 (max_percentage DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_3_status ON frequent_cobidders_3 (status);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_3_region ON frequent_cobidders_3 (region_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_3_year ON frequent_cobidders_3 (year);

-- Table for quadruples (4 participants)
CREATE TABLE IF NOT EXISTS frequent_cobidders_4 (
    id SERIAL PRIMARY KEY,
    -- Participants (alphabetically sorted BINs)
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    participant_bin_3 TEXT NOT NULL,
    participant_bin_4 TEXT NOT NULL,
    -- Number of tenders where all four participants appeared together
    joint_tender_count INTEGER NOT NULL DEFAULT 0,
    -- Total tenders for each participant
    participant_1_total INTEGER NOT NULL DEFAULT 0,
    participant_2_total INTEGER NOT NULL DEFAULT 0,
    participant_3_total INTEGER NOT NULL DEFAULT 0,
    participant_4_total INTEGER NOT NULL DEFAULT 0,
    -- Percentage of each participant's tenders that are joint
    participant_1_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_2_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_3_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_4_percentage NUMERIC NOT NULL DEFAULT 0,
    -- Maximum percentage among all participants (used for filtering)
    max_percentage NUMERIC NOT NULL DEFAULT 0,
    -- Region ID (from the majority of their joint tenders)
    region_id INTEGER NOT NULL DEFAULT 0,
    -- Year of analysis
    year INTEGER NOT NULL DEFAULT 0,
    -- Indicator status: 1=open, 2=in_review, 3=done
    status INTEGER NOT NULL DEFAULT 1,
    -- Reason for closing the indicator
    reason TEXT,
    -- Login of user who took this indicator in progress
    assigned_to TEXT,
    -- Hide from UI
    hidden BOOLEAN DEFAULT FALSE,
    -- Timestamps
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    -- Ensure unique quadruples (BINs are sorted to avoid duplicates)
    UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year)
);

-- Indexes for quadruples
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_4_bin1 ON frequent_cobidders_4 (participant_bin_1);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_4_bin2 ON frequent_cobidders_4 (participant_bin_2);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_4_bin3 ON frequent_cobidders_4 (participant_bin_3);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_4_bin4 ON frequent_cobidders_4 (participant_bin_4);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_4_percentage ON frequent_cobidders_4 (max_percentage DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_4_status ON frequent_cobidders_4 (status);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_4_region ON frequent_cobidders_4 (region_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_4_year ON frequent_cobidders_4 (year);

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_4_year;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_4_region;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_4_status;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_4_percentage;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_4_bin4;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_4_bin3;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_4_bin2;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_4_bin1;
DROP TABLE IF EXISTS frequent_cobidders_4;

DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_3_year;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_3_region;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_3_status;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_3_percentage;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_3_bin3;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_3_bin2;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_3_bin1;
DROP TABLE IF EXISTS frequent_cobidders_3;
