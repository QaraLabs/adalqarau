-- +goose Up
ALTER TABLE partnerships.joint_bidders_recalculation_runs
    ADD COLUMN through_month INTEGER NOT NULL DEFAULT 0
        CHECK (through_month BETWEEN 0 AND 12);

CREATE TABLE partnerships.joint_bidders_collusion_shadow (
    run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs (id) ON DELETE CASCADE,
    participant_count SMALLINT NOT NULL CHECK (participant_count IN (2, 3)),
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    participant_bin_3 TEXT NOT NULL DEFAULT '',
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    joint_tender_count INTEGER NOT NULL CHECK (joint_tender_count >= 5),
    participant_1_total INTEGER NOT NULL CHECK (participant_1_total > 0),
    participant_2_total INTEGER NOT NULL CHECK (participant_2_total > 0),
    participant_3_total INTEGER,
    participant_1_percentage NUMERIC NOT NULL,
    participant_2_percentage NUMERIC NOT NULL,
    participant_3_percentage NUMERIC,
    distinct_winner_count INTEGER NOT NULL CHECK (distinct_winner_count >= 2),
    winner_switch_count INTEGER NOT NULL CHECK (winner_switch_count >= 0),
    distinct_customer_count INTEGER NOT NULL CHECK (distinct_customer_count >= 0),
    single_customer BOOLEAN NOT NULL,
    joint_tender_ids BIGINT[] NOT NULL DEFAULT '{}',
    market_enstru_family TEXT,
    market_tender_count INTEGER,
    market_supplier_count INTEGER,
    PRIMARY KEY (run_id, participant_count, participant_bin_1, participant_bin_2, participant_bin_3)
);

CREATE TABLE partnerships.joint_bidders_collusion_years (
    generation BIGINT NOT NULL,
    participant_count SMALLINT NOT NULL CHECK (participant_count IN (2, 3)),
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    participant_bin_3 TEXT NOT NULL DEFAULT '',
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    joint_tender_count INTEGER NOT NULL CHECK (joint_tender_count >= 5),
    participant_1_total INTEGER NOT NULL CHECK (participant_1_total > 0),
    participant_2_total INTEGER NOT NULL CHECK (participant_2_total > 0),
    participant_3_total INTEGER,
    participant_1_percentage NUMERIC NOT NULL,
    participant_2_percentage NUMERIC NOT NULL,
    participant_3_percentage NUMERIC,
    distinct_winner_count INTEGER NOT NULL CHECK (distinct_winner_count >= 2),
    winner_switch_count INTEGER NOT NULL CHECK (winner_switch_count >= 0),
    distinct_customer_count INTEGER NOT NULL CHECK (distinct_customer_count >= 0),
    single_customer BOOLEAN NOT NULL,
    joint_tender_ids BIGINT[] NOT NULL DEFAULT '{}',
    market_enstru_family TEXT,
    market_tender_count INTEGER,
    market_supplier_count INTEGER,
    PRIMARY KEY (generation, participant_count, participant_bin_1, participant_bin_2, participant_bin_3)
);

CREATE VIEW partnerships.joint_bidders_collusion_active AS
SELECT live.*
FROM partnerships.joint_bidders_collusion_years live
WHERE EXISTS (
    SELECT 1
    FROM partnerships.joint_bidders_recalculation_request request
    WHERE request.singleton
      AND live.generation = request.active_serving_generation
);

CREATE INDEX joint_bidders_collusion_active_key_idx
    ON partnerships.joint_bidders_collusion_years
        (generation, participant_count, participant_bin_1, participant_bin_2, participant_bin_3);
CREATE INDEX joint_bidders_collusion_tenders_idx
    ON partnerships.joint_bidders_collusion_years USING GIN (joint_tender_ids);

-- +goose Down
DROP VIEW IF EXISTS partnerships.joint_bidders_collusion_active;
DROP TABLE IF EXISTS partnerships.joint_bidders_collusion_years;
DROP TABLE IF EXISTS partnerships.joint_bidders_collusion_shadow;
ALTER TABLE partnerships.joint_bidders_recalculation_runs DROP COLUMN IF EXISTS through_month;
