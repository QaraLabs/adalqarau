-- +goose NO TRANSACTION
-- +goose Up
DROP INDEX CONCURRENTLY IF EXISTS users_e2e_singleton_idx;
CREATE UNIQUE INDEX CONCURRENTLY users_e2e_singleton_idx
    ON users ((TRUE))
    WHERE provider = 'e2e';

DROP INDEX CONCURRENTLY IF EXISTS unload_requests_e2e_run_id_idx;
CREATE INDEX CONCURRENTLY unload_requests_e2e_run_id_idx
    ON unload_requests (e2e_run_id)
    WHERE e2e_run_id IS NOT NULL;

DROP INDEX CONCURRENTLY IF EXISTS indicator_events_e2e_run_id_idx;
CREATE INDEX CONCURRENTLY indicator_events_e2e_run_id_idx
    ON indicator_events (e2e_run_id)
    WHERE e2e_run_id IS NOT NULL;

DROP INDEX CONCURRENTLY IF EXISTS suspicious_contract_verdict_history_e2e_run_id_idx;
CREATE INDEX CONCURRENTLY suspicious_contract_verdict_history_e2e_run_id_idx
    ON suspicious_contract_verdict_history (e2e_run_id)
    WHERE e2e_run_id IS NOT NULL;

DROP INDEX CONCURRENTLY IF EXISTS indicator_feedback_e2e_run_id_idx;
CREATE INDEX CONCURRENTLY indicator_feedback_e2e_run_id_idx
    ON indicator_feedback (e2e_run_id)
    WHERE e2e_run_id IS NOT NULL;

-- +goose Down
-- These security-boundary indexes are intentionally retained during rollback.
SELECT 1;
