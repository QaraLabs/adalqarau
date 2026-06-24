-- +goose Up
-- +goose StatementBegin
TRUNCATE TABLE
    auth_token_blacklist,
    auth_user_token_invalidations,
    auth_refresh_sessions;

DELETE FROM indicator_feedback;
DELETE FROM suspicious_contract_verdict_history;
DELETE FROM suspicious_contract_verdicts;
DELETE FROM users;

ALTER SEQUENCE IF EXISTS users_id_seq RESTART WITH 1;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Auth/user state reset is intentionally irreversible.
-- +goose StatementEnd
