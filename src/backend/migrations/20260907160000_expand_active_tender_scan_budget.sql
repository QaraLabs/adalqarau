-- +goose Up
-- The status-filtered 365-day OWS window contains about 16,000 rows (80 pages).
-- Preserve operator overrides; incomplete scans still cannot replace the snapshot.
UPDATE service_config
SET value = '100'
WHERE key = 'active_tenders_sync_max_pages' AND value = '50';
