-- +goose Up
ALTER TABLE unload_requests
    ADD COLUMN output_bucket TEXT,
    ADD COLUMN output_key TEXT,
    ADD COLUMN output_expires_at TIMESTAMPTZ,
    ADD CONSTRAINT unload_requests_output_object_check CHECK (
        (output_bucket IS NULL AND output_key IS NULL AND output_expires_at IS NULL)
        OR (
            output_bucket IS NOT NULL
            AND output_key IS NOT NULL
            AND output_expires_at IS NOT NULL
            AND BTRIM(output_bucket) <> ''
            AND BTRIM(output_key) <> ''
        )
    );

ALTER TABLE company_reports
    ADD COLUMN expires_at TIMESTAMPTZ;

-- Preserve recoverable object identities from the former path-style public
-- URLs, then remove the durable bearer URLs from application state.
WITH legacy_objects AS (
    SELECT
        id,
        REGEXP_REPLACE(url, '^[a-zA-Z][a-zA-Z0-9+.-]*://[^/]+/?', '') AS object_path
    FROM unload_requests
    WHERE BTRIM(url) <> ''
)
UPDATE unload_requests AS unload
SET output_bucket = SPLIT_PART(legacy.object_path, '/', 1),
    output_key = SUBSTRING(legacy.object_path FROM POSITION('/' IN legacy.object_path) + 1),
    output_expires_at = unload.created_at + INTERVAL '24 hours',
    url = ''
FROM legacy_objects AS legacy
WHERE unload.id = legacy.id
  AND POSITION('/' IN legacy.object_path) > 1
  AND BTRIM(SUBSTRING(legacy.object_path FROM POSITION('/' IN legacy.object_path) + 1)) <> '';

UPDATE unload_requests
SET url = ''
WHERE BTRIM(url) <> '';

UPDATE company_reports
SET expires_at = created_at + INTERVAL '24 hours';

ALTER TABLE company_reports
    ALTER COLUMN expires_at SET NOT NULL,
    ALTER COLUMN expires_at SET DEFAULT (NOW() + INTERVAL '24 hours');

CREATE INDEX idx_unload_requests_expired_outputs
    ON unload_requests (output_expires_at, id)
    WHERE output_key IS NOT NULL;

CREATE INDEX idx_company_reports_expired_objects
    ON company_reports (expires_at, id)
    WHERE is_deleted = false;

-- +goose Down
-- Intentionally irreversible: permanent bearer URLs must not be restored.
SELECT 1;
