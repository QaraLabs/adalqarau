-- +goose Up
-- +goose StatementBegin

-- Add missing columns to partnership_intensity_years
ALTER TABLE partnerships.partnership_intensity_years
    ADD COLUMN IF NOT EXISTS status INTEGER NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS reason TEXT,
    ADD COLUMN IF NOT EXISTS assigned_to TEXT,
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP;

-- Add missing columns to joint_bidders_2_years
ALTER TABLE partnerships.joint_bidders_2_years
    ADD COLUMN IF NOT EXISTS status INTEGER NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS reason TEXT,
    ADD COLUMN IF NOT EXISTS assigned_to TEXT,
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP;

-- Add missing columns to joint_bidders_3_years
ALTER TABLE partnerships.joint_bidders_3_years
    ADD COLUMN IF NOT EXISTS status INTEGER NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS reason TEXT,
    ADD COLUMN IF NOT EXISTS assigned_to TEXT,
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP;

-- Add missing columns to joint_bidders_4_years
ALTER TABLE partnerships.joint_bidders_4_years
    ADD COLUMN IF NOT EXISTS status INTEGER NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS reason TEXT,
    ADD COLUMN IF NOT EXISTS assigned_to TEXT,
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP;

-- Add indexes for assigned_to on years tables
CREATE INDEX IF NOT EXISTS idx_pi_years_assigned_to ON partnerships.partnership_intensity_years(assigned_to) WHERE assigned_to IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_jb2_years_assigned_to ON partnerships.joint_bidders_2_years(assigned_to) WHERE assigned_to IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_jb3_years_assigned_to ON partnerships.joint_bidders_3_years(assigned_to) WHERE assigned_to IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_jb4_years_assigned_to ON partnerships.joint_bidders_4_years(assigned_to) WHERE assigned_to IS NOT NULL;

-- Add indexes for status on years tables
CREATE INDEX IF NOT EXISTS idx_pi_years_status ON partnerships.partnership_intensity_years(status, hidden);
CREATE INDEX IF NOT EXISTS idx_jb2_years_status ON partnerships.joint_bidders_2_years(status, hidden);
CREATE INDEX IF NOT EXISTS idx_jb3_years_status ON partnerships.joint_bidders_3_years(status, hidden);
CREATE INDEX IF NOT EXISTS idx_jb4_years_status ON partnerships.joint_bidders_4_years(status, hidden);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS partnerships.idx_jb4_years_status;
DROP INDEX IF EXISTS partnerships.idx_jb3_years_status;
DROP INDEX IF EXISTS partnerships.idx_jb2_years_status;
DROP INDEX IF EXISTS partnerships.idx_pi_years_status;

DROP INDEX IF EXISTS partnerships.idx_jb4_years_assigned_to;
DROP INDEX IF EXISTS partnerships.idx_jb3_years_assigned_to;
DROP INDEX IF EXISTS partnerships.idx_jb2_years_assigned_to;
DROP INDEX IF EXISTS partnerships.idx_pi_years_assigned_to;

ALTER TABLE partnerships.joint_bidders_4_years
    DROP COLUMN IF EXISTS assigned_at,
    DROP COLUMN IF EXISTS assigned_to,
    DROP COLUMN IF EXISTS reason,
    DROP COLUMN IF EXISTS status;

ALTER TABLE partnerships.joint_bidders_3_years
    DROP COLUMN IF EXISTS assigned_at,
    DROP COLUMN IF EXISTS assigned_to,
    DROP COLUMN IF EXISTS reason,
    DROP COLUMN IF EXISTS status;

ALTER TABLE partnerships.joint_bidders_2_years
    DROP COLUMN IF EXISTS assigned_at,
    DROP COLUMN IF EXISTS assigned_to,
    DROP COLUMN IF EXISTS reason,
    DROP COLUMN IF EXISTS status;

ALTER TABLE partnerships.partnership_intensity_years
    DROP COLUMN IF EXISTS assigned_at,
    DROP COLUMN IF EXISTS assigned_to,
    DROP COLUMN IF EXISTS reason,
    DROP COLUMN IF EXISTS status;

-- +goose StatementEnd
