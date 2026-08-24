-- +goose NO TRANSACTION
-- +goose Up
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_partnership_intensity_default_score;
CREATE INDEX CONCURRENTLY idx_partnership_intensity_default_score
    ON partnerships.partnership_intensity_years (year, customer_percentage DESC, id)
    WHERE hidden = false;

DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_joint_bidders_2_default_score;
CREATE INDEX CONCURRENTLY idx_joint_bidders_2_default_score
    ON partnerships.joint_bidders_2_years (generation, year, max_percentage DESC, id);

DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_unit_quantity_anomalies_abs_zscore;
CREATE INDEX CONCURRENTLY idx_unit_quantity_anomalies_abs_zscore
    ON indicators.unit_quantity_anomalies (year, ABS(zscore) DESC, id)
    WHERE hidden = false;

DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_fragmentation_total_sum;
CREATE INDEX CONCURRENTLY idx_contract_fragmentation_total_sum
    ON indicators.contract_fragmentation (year, total_sum DESC, id)
    WHERE hidden = false;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_partnership_intensity_default_score;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_joint_bidders_2_default_score;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_unit_quantity_anomalies_abs_zscore;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_fragmentation_total_sum;
