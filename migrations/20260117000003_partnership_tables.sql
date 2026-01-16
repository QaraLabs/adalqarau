-- +goose Up
-- +goose StatementBegin

-- =============================================
-- PARTNERSHIP INTENSITY (ex customer_supplier_pairs)
-- =============================================

-- All-time table (no year column)
CREATE TABLE partnerships.partnership_intensity (
    id SERIAL PRIMARY KEY,
    customer_bin TEXT NOT NULL,
    supplier_bin TEXT NOT NULL,
    count INTEGER DEFAULT 0,
    supplier_percentage NUMERIC DEFAULT 0,
    customer_percentage NUMERIC DEFAULT 0,
    region_id INTEGER NOT NULL DEFAULT 0,
    status INTEGER NOT NULL DEFAULT 1,
    reason TEXT,
    hidden BOOLEAN DEFAULT FALSE,
    assigned_to TEXT,
    assigned_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (customer_bin, supplier_bin)
);

CREATE INDEX idx_pi_status_hidden ON partnerships.partnership_intensity(status, hidden);
CREATE INDEX idx_pi_region ON partnerships.partnership_intensity(region_id) WHERE region_id > 0;
CREATE INDEX idx_pi_customer_trgm ON partnerships.partnership_intensity USING gin(customer_bin gin_trgm_ops);
CREATE INDEX idx_pi_supplier_trgm ON partnerships.partnership_intensity USING gin(supplier_bin gin_trgm_ops);
CREATE INDEX idx_pi_assigned_to ON partnerships.partnership_intensity(assigned_to) WHERE assigned_to IS NOT NULL;

-- By-year table
CREATE TABLE partnerships.partnership_intensity_years (
    id SERIAL PRIMARY KEY,
    customer_bin TEXT NOT NULL,
    supplier_bin TEXT NOT NULL,
    year INTEGER NOT NULL,
    count INTEGER DEFAULT 0,
    supplier_percentage NUMERIC DEFAULT 0,
    customer_percentage NUMERIC DEFAULT 0,
    region_id INTEGER NOT NULL DEFAULT 0,
    hidden BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (customer_bin, supplier_bin, year)
);

CREATE INDEX idx_pi_years_year ON partnerships.partnership_intensity_years(year);
CREATE INDEX idx_pi_years_region ON partnerships.partnership_intensity_years(region_id) WHERE region_id > 0;

-- =============================================
-- JOINT BIDDERS (PAIRS - _2)
-- =============================================

-- All-time pairs
CREATE TABLE partnerships.joint_bidders_2 (
    id SERIAL PRIMARY KEY,
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    joint_tender_count INTEGER NOT NULL DEFAULT 0,
    participant_1_total INTEGER NOT NULL DEFAULT 0,
    participant_2_total INTEGER NOT NULL DEFAULT 0,
    participant_1_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_2_percentage NUMERIC NOT NULL DEFAULT 0,
    max_percentage NUMERIC NOT NULL DEFAULT 0,
    region_id INTEGER NOT NULL DEFAULT 0,
    status INTEGER NOT NULL DEFAULT 1,
    reason TEXT,
    hidden BOOLEAN DEFAULT FALSE,
    assigned_to TEXT,
    assigned_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (participant_bin_1, participant_bin_2)
);

CREATE INDEX idx_jb2_status_hidden ON partnerships.joint_bidders_2(status, hidden);
CREATE INDEX idx_jb2_max_pct ON partnerships.joint_bidders_2(max_percentage DESC);
CREATE INDEX idx_jb2_region ON partnerships.joint_bidders_2(region_id) WHERE region_id > 0;
CREATE INDEX idx_jb2_bin1_trgm ON partnerships.joint_bidders_2 USING gin(participant_bin_1 gin_trgm_ops);
CREATE INDEX idx_jb2_bin2_trgm ON partnerships.joint_bidders_2 USING gin(participant_bin_2 gin_trgm_ops);
CREATE INDEX idx_jb2_assigned_to ON partnerships.joint_bidders_2(assigned_to) WHERE assigned_to IS NOT NULL;

-- Pairs by-year
CREATE TABLE partnerships.joint_bidders_2_years (
    id SERIAL PRIMARY KEY,
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    year INTEGER NOT NULL,
    month INTEGER NOT NULL DEFAULT 0,
    joint_tender_count INTEGER NOT NULL DEFAULT 0,
    participant_1_total INTEGER NOT NULL DEFAULT 0,
    participant_2_total INTEGER NOT NULL DEFAULT 0,
    participant_1_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_2_percentage NUMERIC NOT NULL DEFAULT 0,
    max_percentage NUMERIC NOT NULL DEFAULT 0,
    region_id INTEGER NOT NULL DEFAULT 0,
    hidden BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (participant_bin_1, participant_bin_2, year, month)
);

CREATE INDEX idx_jb2_years_year ON partnerships.joint_bidders_2_years(year);
CREATE INDEX idx_jb2_years_hidden ON partnerships.joint_bidders_2_years(hidden) WHERE hidden = false;

-- =============================================
-- JOINT BIDDERS (TRIPLES - _3)
-- =============================================

-- All-time triples
CREATE TABLE partnerships.joint_bidders_3 (
    id SERIAL PRIMARY KEY,
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    participant_bin_3 TEXT NOT NULL,
    joint_tender_count INTEGER NOT NULL DEFAULT 0,
    participant_1_total INTEGER NOT NULL DEFAULT 0,
    participant_2_total INTEGER NOT NULL DEFAULT 0,
    participant_3_total INTEGER NOT NULL DEFAULT 0,
    participant_1_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_2_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_3_percentage NUMERIC NOT NULL DEFAULT 0,
    max_percentage NUMERIC NOT NULL DEFAULT 0,
    region_id INTEGER NOT NULL DEFAULT 0,
    status INTEGER NOT NULL DEFAULT 1,
    reason TEXT,
    hidden BOOLEAN DEFAULT FALSE,
    assigned_to TEXT,
    assigned_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3)
);

CREATE INDEX idx_jb3_status_hidden ON partnerships.joint_bidders_3(status, hidden);
CREATE INDEX idx_jb3_max_pct ON partnerships.joint_bidders_3(max_percentage DESC);
CREATE INDEX idx_jb3_region ON partnerships.joint_bidders_3(region_id) WHERE region_id > 0;
CREATE INDEX idx_jb3_assigned_to ON partnerships.joint_bidders_3(assigned_to) WHERE assigned_to IS NOT NULL;

-- Triples by-year
CREATE TABLE partnerships.joint_bidders_3_years (
    id SERIAL PRIMARY KEY,
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    participant_bin_3 TEXT NOT NULL,
    year INTEGER NOT NULL,
    month INTEGER NOT NULL DEFAULT 0,
    joint_tender_count INTEGER NOT NULL DEFAULT 0,
    participant_1_total INTEGER NOT NULL DEFAULT 0,
    participant_2_total INTEGER NOT NULL DEFAULT 0,
    participant_3_total INTEGER NOT NULL DEFAULT 0,
    participant_1_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_2_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_3_percentage NUMERIC NOT NULL DEFAULT 0,
    max_percentage NUMERIC NOT NULL DEFAULT 0,
    region_id INTEGER NOT NULL DEFAULT 0,
    hidden BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3, year, month)
);

CREATE INDEX idx_jb3_years_year ON partnerships.joint_bidders_3_years(year);
CREATE INDEX idx_jb3_years_hidden ON partnerships.joint_bidders_3_years(hidden) WHERE hidden = false;

-- =============================================
-- JOINT BIDDERS (QUADRUPLES - _4)
-- =============================================

-- All-time quadruples
CREATE TABLE partnerships.joint_bidders_4 (
    id SERIAL PRIMARY KEY,
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    participant_bin_3 TEXT NOT NULL,
    participant_bin_4 TEXT NOT NULL,
    joint_tender_count INTEGER NOT NULL DEFAULT 0,
    participant_1_total INTEGER NOT NULL DEFAULT 0,
    participant_2_total INTEGER NOT NULL DEFAULT 0,
    participant_3_total INTEGER NOT NULL DEFAULT 0,
    participant_4_total INTEGER NOT NULL DEFAULT 0,
    participant_1_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_2_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_3_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_4_percentage NUMERIC NOT NULL DEFAULT 0,
    max_percentage NUMERIC NOT NULL DEFAULT 0,
    region_id INTEGER NOT NULL DEFAULT 0,
    status INTEGER NOT NULL DEFAULT 1,
    reason TEXT,
    hidden BOOLEAN DEFAULT FALSE,
    assigned_to TEXT,
    assigned_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4)
);

CREATE INDEX idx_jb4_status_hidden ON partnerships.joint_bidders_4(status, hidden);
CREATE INDEX idx_jb4_max_pct ON partnerships.joint_bidders_4(max_percentage DESC);
CREATE INDEX idx_jb4_region ON partnerships.joint_bidders_4(region_id) WHERE region_id > 0;
CREATE INDEX idx_jb4_assigned_to ON partnerships.joint_bidders_4(assigned_to) WHERE assigned_to IS NOT NULL;

-- Quadruples by-year
CREATE TABLE partnerships.joint_bidders_4_years (
    id SERIAL PRIMARY KEY,
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    participant_bin_3 TEXT NOT NULL,
    participant_bin_4 TEXT NOT NULL,
    year INTEGER NOT NULL,
    month INTEGER NOT NULL DEFAULT 0,
    joint_tender_count INTEGER NOT NULL DEFAULT 0,
    participant_1_total INTEGER NOT NULL DEFAULT 0,
    participant_2_total INTEGER NOT NULL DEFAULT 0,
    participant_3_total INTEGER NOT NULL DEFAULT 0,
    participant_4_total INTEGER NOT NULL DEFAULT 0,
    participant_1_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_2_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_3_percentage NUMERIC NOT NULL DEFAULT 0,
    participant_4_percentage NUMERIC NOT NULL DEFAULT 0,
    max_percentage NUMERIC NOT NULL DEFAULT 0,
    region_id INTEGER NOT NULL DEFAULT 0,
    hidden BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year, month)
);

CREATE INDEX idx_jb4_years_year ON partnerships.joint_bidders_4_years(year);
CREATE INDEX idx_jb4_years_hidden ON partnerships.joint_bidders_4_years(hidden) WHERE hidden = false;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS partnerships.joint_bidders_4_years;
DROP TABLE IF EXISTS partnerships.joint_bidders_4;
DROP TABLE IF EXISTS partnerships.joint_bidders_3_years;
DROP TABLE IF EXISTS partnerships.joint_bidders_3;
DROP TABLE IF EXISTS partnerships.joint_bidders_2_years;
DROP TABLE IF EXISTS partnerships.joint_bidders_2;
DROP TABLE IF EXISTS partnerships.partnership_intensity_years;
DROP TABLE IF EXISTS partnerships.partnership_intensity;
-- +goose StatementEnd
