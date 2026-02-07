-- +goose Up
-- +goose StatementBegin
-- Set VassilchenkoA as admin (role_id 2 = USER_ROLE_ADMIN)
UPDATE
  users
SET
  role_ids = ARRAY[2]
WHERE
  username = 'VassilchenkoA';

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
-- Revert to user role (role_id 1 = USER_ROLE_USER)
UPDATE
  users
SET
  role_ids = ARRAY[1]
WHERE
  username = 'VassilchenkoA';

-- +goose StatementEnd
