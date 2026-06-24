-- +goose Up
-- +goose StatementBegin
WITH old_users AS (
    SELECT id
    FROM users
    WHERE provider <> 'google'
)
DELETE FROM indicator_feedback
WHERE created_by IN (SELECT id FROM old_users);

WITH old_users AS (
    SELECT id
    FROM users
    WHERE provider <> 'google'
)
DELETE FROM suspicious_contract_verdict_history
WHERE created_by IN (SELECT id FROM old_users);

WITH old_users AS (
    SELECT id
    FROM users
    WHERE provider <> 'google'
)
DELETE FROM suspicious_contract_verdicts
WHERE updated_by IN (SELECT id FROM old_users);

DELETE FROM users
WHERE provider <> 'google';

ALTER TABLE users
    ALTER COLUMN provider DROP DEFAULT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users
    ALTER COLUMN provider SET DEFAULT 'password';
-- +goose StatementEnd
