-- +goose Up
-- +goose NO TRANSACTION

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_joint_bidders_2_years_status_max_active
ON partnerships.joint_bidders_2_years (status, max_percentage DESC, id DESC)
WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_joint_bidders_3_years_status_max_active
ON partnerships.joint_bidders_3_years (status, max_percentage DESC, id DESC)
WHERE hidden = false;

-- +goose Down
-- +goose NO TRANSACTION

DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_joint_bidders_3_years_status_max_active;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_joint_bidders_2_years_status_max_active;
