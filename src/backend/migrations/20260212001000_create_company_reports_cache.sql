-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS company_reports_cache (
    id BIGSERIAL PRIMARY KEY,
    bin VARCHAR(12) NOT NULL,
    report_date DATE NOT NULL,
    regions_scope TEXT NOT NULL,
    indicators_scope TEXT NOT NULL,
    bucket TEXT NOT NULL,
    object_key TEXT NOT NULL,
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_company_reports_cache_scope UNIQUE (
        bin,
        report_date,
        regions_scope,
        indicators_scope
    )
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS company_reports_cache;
-- +goose StatementEnd
