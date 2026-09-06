-- +goose Up
CREATE TABLE IF NOT EXISTS company_report_requesters (
    report_id bigint NOT NULL REFERENCES company_reports(id) ON DELETE CASCADE,
    requested_by text NOT NULL,
    PRIMARY KEY (report_id, requested_by)
);
CREATE INDEX IF NOT EXISTS company_report_requesters_user_idx
    ON company_report_requesters (requested_by, report_id);

INSERT INTO company_report_requesters (report_id, requested_by)
SELECT id, created_by FROM company_reports
ON CONFLICT DO NOTHING;

-- +goose Down
-- Forward-only: requester history must survive application rollback.
