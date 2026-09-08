-- +goose NO TRANSACTION
-- +goose Up
-- Exact ID search also accepts contract IDs. Both sides of the OR need an
-- index; otherwise PostgreSQL scans the entire selected year.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_unit_quantity_anomalies_contract_id
    ON indicators.unit_quantity_anomalies (contract_id)
    WHERE hidden = false;

-- Detail pages include the latest calculation timestamp even for one record.
-- Keep that metadata lookup independent of the size of the evidence table.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_unit_quantity_anomalies_calculated_at
    ON indicators.unit_quantity_anomalies (calculated_at)
    WHERE hidden = false;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_duplicate_plan_costs_calculated_at
    ON indicators.duplicate_plan_costs (calculated_at)
    WHERE hidden = false;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_repeated_need_calculated_at
    ON indicators.repeated_need (calculated_at)
    WHERE hidden = false;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_multi_supplier_fragmentation_calculated_at
    ON indicators.multi_supplier_fragmentation (calculated_at)
    WHERE hidden = false;

-- Company lookup searches every participant position. The publication keys
-- lead with the first participant and cannot bound the other BIN branches.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_joint_bidders_2_participant_2_bin
    ON partnerships.joint_bidders_2_years (participant_bin_2, year DESC, id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_joint_bidders_3_participant_2_bin
    ON partnerships.joint_bidders_3_years (participant_bin_2, year DESC, id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_joint_bidders_3_participant_3_bin
    ON partnerships.joint_bidders_3_years (participant_bin_3, year DESC, id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_supplier_bin
    ON indicators.contract_fragmentation (supplier_bin, year DESC, id)
    WHERE hidden = false;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_duplicate_plan_costs_customer_bin
    ON indicators.duplicate_plan_costs (customer_bin, year DESC, id)
    WHERE hidden = false;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_duplicate_plan_costs_supplier_bin
    ON indicators.duplicate_plan_costs (supplier_bin, year DESC, id)
    WHERE hidden = false;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_duplicate_plan_costs_supplier_bin;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_duplicate_plan_costs_customer_bin;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_contract_fragmentation_supplier_bin;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_joint_bidders_3_participant_3_bin;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_joint_bidders_3_participant_2_bin;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_joint_bidders_2_participant_2_bin;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_multi_supplier_fragmentation_calculated_at;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_repeated_need_calculated_at;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_duplicate_plan_costs_calculated_at;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_unit_quantity_anomalies_calculated_at;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_unit_quantity_anomalies_contract_id;
