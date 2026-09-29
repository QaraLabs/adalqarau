-- +goose Up
ALTER TABLE suspicious_contract_scores
    ADD COLUMN algorithm_version SMALLINT NOT NULL DEFAULT 1;

ALTER TABLE suspicious_contract_score_history
    ADD COLUMN algorithm_version SMALLINT NOT NULL DEFAULT 1;

INSERT INTO suspicious_recalculation_state (singleton, requested_generation, processed_generation)
VALUES (TRUE, 1, 0)
ON CONFLICT (singleton) DO UPDATE
SET requested_generation = suspicious_recalculation_state.requested_generation + 1,
    updated_at = NOW();

INSERT INTO cron_info (entity_type, last_processed_id)
VALUES ('suspicious_contracts', 0)
ON CONFLICT (entity_type) DO UPDATE SET last_processed_id = 0;

-- +goose Down
ALTER TABLE suspicious_contract_score_history
    DROP COLUMN algorithm_version;

ALTER TABLE suspicious_contract_scores
    DROP COLUMN algorithm_version;
