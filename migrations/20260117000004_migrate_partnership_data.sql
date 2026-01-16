-- +goose Up
-- +goose StatementBegin

-- =============================================
-- MIGRATE PARTNERSHIP INTENSITY DATA (ex customer_supplier_pairs)
-- =============================================

-- Migrate all-time data (year=0) to main table
INSERT INTO partnerships.partnership_intensity (
    customer_bin, supplier_bin, count, supplier_percentage, customer_percentage,
    region_id, status, reason, hidden, assigned_to, assigned_at, created_at, updated_at
)
SELECT
    customer_bin, supplier_bin, count, supplier_percentage, customer_percentage,
    region_id, status, reason, hidden, assigned_to, assigned_at,
    COALESCE(created_at, CURRENT_TIMESTAMP), COALESCE(updated_at, CURRENT_TIMESTAMP)
FROM public.customer_supplier_pairs
WHERE year = 0
ON CONFLICT (customer_bin, supplier_bin) DO NOTHING;

-- Migrate by-year data (year>0) to _years table
INSERT INTO partnerships.partnership_intensity_years (
    customer_bin, supplier_bin, year, count, supplier_percentage, customer_percentage,
    region_id, hidden, created_at, updated_at
)
SELECT
    customer_bin, supplier_bin, year, count, supplier_percentage, customer_percentage,
    region_id, hidden,
    COALESCE(created_at, CURRENT_TIMESTAMP), COALESCE(updated_at, CURRENT_TIMESTAMP)
FROM public.customer_supplier_pairs
WHERE year > 0
ON CONFLICT (customer_bin, supplier_bin, year) DO NOTHING;

-- =============================================
-- MIGRATE JOINT BIDDERS (PAIRS) DATA
-- =============================================

-- Migrate all-time data (year=0) to main table (joint_bidders_2)
INSERT INTO partnerships.joint_bidders_2 (
    participant_bin_1, participant_bin_2,
    joint_tender_count, participant_1_total, participant_2_total,
    participant_1_percentage, participant_2_percentage, max_percentage,
    region_id, status, reason, hidden, assigned_to, assigned_at, created_at, updated_at
)
SELECT
    participant_bin_1, participant_bin_2,
    joint_tender_count, participant_1_total, participant_2_total,
    participant_1_percentage, participant_2_percentage, max_percentage,
    region_id, status, reason, hidden, assigned_to, assigned_at,
    COALESCE(created_at, CURRENT_TIMESTAMP), COALESCE(updated_at, CURRENT_TIMESTAMP)
FROM public.frequent_cobidders
WHERE year = 0
ON CONFLICT (participant_bin_1, participant_bin_2) DO NOTHING;

-- Migrate by-year data (year>0) to _years table
-- Group by year only (remove month distinction)
INSERT INTO partnerships.joint_bidders_2_years (
    participant_bin_1, participant_bin_2, year,
    joint_tender_count, participant_1_total, participant_2_total,
    participant_1_percentage, participant_2_percentage, max_percentage,
    region_id, hidden, created_at, updated_at
)
SELECT
    participant_bin_1, participant_bin_2, year,
    SUM(joint_tender_count),
    MAX(participant_1_total),
    MAX(participant_2_total),
    MAX(participant_1_percentage),
    MAX(participant_2_percentage),
    MAX(max_percentage),
    MODE() WITHIN GROUP (ORDER BY region_id),
    BOOL_OR(hidden),
    MIN(created_at), MAX(updated_at)
FROM public.frequent_cobidders
WHERE year > 0
GROUP BY participant_bin_1, participant_bin_2, year
ON CONFLICT (participant_bin_1, participant_bin_2, year) DO NOTHING;

-- =============================================
-- MIGRATE JOINT BIDDERS (TRIPLES) DATA
-- =============================================

-- Migrate all-time data (year=0) to main table
INSERT INTO partnerships.joint_bidders_3 (
    participant_bin_1, participant_bin_2, participant_bin_3,
    joint_tender_count, participant_1_total, participant_2_total, participant_3_total,
    participant_1_percentage, participant_2_percentage, participant_3_percentage, max_percentage,
    region_id, status, reason, hidden, assigned_to, assigned_at, created_at, updated_at
)
SELECT
    participant_bin_1, participant_bin_2, participant_bin_3,
    joint_tender_count, participant_1_total, participant_2_total, participant_3_total,
    participant_1_percentage, participant_2_percentage, participant_3_percentage, max_percentage,
    region_id, status, reason, hidden, assigned_to, assigned_at,
    COALESCE(created_at, CURRENT_TIMESTAMP), COALESCE(updated_at, CURRENT_TIMESTAMP)
FROM public.frequent_cobidders_3
WHERE year = 0
ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3) DO NOTHING;

-- Migrate by-year data (year>0) to _years table
INSERT INTO partnerships.joint_bidders_3_years (
    participant_bin_1, participant_bin_2, participant_bin_3, year,
    joint_tender_count, participant_1_total, participant_2_total, participant_3_total,
    participant_1_percentage, participant_2_percentage, participant_3_percentage, max_percentage,
    region_id, hidden, created_at, updated_at
)
SELECT
    participant_bin_1, participant_bin_2, participant_bin_3, year,
    SUM(joint_tender_count),
    MAX(participant_1_total),
    MAX(participant_2_total),
    MAX(participant_3_total),
    MAX(participant_1_percentage),
    MAX(participant_2_percentage),
    MAX(participant_3_percentage),
    MAX(max_percentage),
    MODE() WITHIN GROUP (ORDER BY region_id),
    BOOL_OR(hidden),
    MIN(created_at), MAX(updated_at)
FROM public.frequent_cobidders_3
WHERE year > 0
GROUP BY participant_bin_1, participant_bin_2, participant_bin_3, year
ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, year) DO NOTHING;

-- =============================================
-- MIGRATE JOINT BIDDERS (QUADRUPLES) DATA
-- =============================================

-- Migrate all-time data (year=0) to main table
INSERT INTO partnerships.joint_bidders_4 (
    participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4,
    joint_tender_count, participant_1_total, participant_2_total, participant_3_total, participant_4_total,
    participant_1_percentage, participant_2_percentage, participant_3_percentage, participant_4_percentage, max_percentage,
    region_id, status, reason, hidden, assigned_to, assigned_at, created_at, updated_at
)
SELECT
    participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4,
    joint_tender_count, participant_1_total, participant_2_total, participant_3_total, participant_4_total,
    participant_1_percentage, participant_2_percentage, participant_3_percentage, participant_4_percentage, max_percentage,
    region_id, status, reason, hidden, assigned_to, assigned_at,
    COALESCE(created_at, CURRENT_TIMESTAMP), COALESCE(updated_at, CURRENT_TIMESTAMP)
FROM public.frequent_cobidders_4
WHERE year = 0
ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4) DO NOTHING;

-- Migrate by-year data (year>0) to _years table
INSERT INTO partnerships.joint_bidders_4_years (
    participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year,
    joint_tender_count, participant_1_total, participant_2_total, participant_3_total, participant_4_total,
    participant_1_percentage, participant_2_percentage, participant_3_percentage, participant_4_percentage, max_percentage,
    region_id, hidden, created_at, updated_at
)
SELECT
    participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year,
    SUM(joint_tender_count),
    MAX(participant_1_total),
    MAX(participant_2_total),
    MAX(participant_3_total),
    MAX(participant_4_total),
    MAX(participant_1_percentage),
    MAX(participant_2_percentage),
    MAX(participant_3_percentage),
    MAX(participant_4_percentage),
    MAX(max_percentage),
    MODE() WITHIN GROUP (ORDER BY region_id),
    BOOL_OR(hidden),
    MIN(created_at), MAX(updated_at)
FROM public.frequent_cobidders_4
WHERE year > 0
GROUP BY participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year
ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Data migration cannot be easily reversed
-- The DROP in 20260117000003 will handle table cleanup
TRUNCATE partnerships.joint_bidders_4_years;
TRUNCATE partnerships.joint_bidders_4;
TRUNCATE partnerships.joint_bidders_3_years;
TRUNCATE partnerships.joint_bidders_3;
TRUNCATE partnerships.joint_bidders_2_years;
TRUNCATE partnerships.joint_bidders_2;
TRUNCATE partnerships.partnership_intensity_years;
TRUNCATE partnerships.partnership_intensity;
-- +goose StatementEnd
