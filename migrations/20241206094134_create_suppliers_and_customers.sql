-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS suppliers (
    pid BIGINT PRIMARY KEY,
    bin TEXT NOT NULL,
    iin TEXT,
    inn TEXT,
    unp TEXT,
    name_ru TEXT NOT NULL,
    full_name_ru TEXT,
    email TEXT,
    phone TEXT,
    website TEXT,
    country_code TEXT,
    qvazi INT DEFAULT 0,
    customer INT DEFAULT 0,
    organizer INT DEFAULT 0,
    mark_national_company INT DEFAULT 0,
    year INT NOT NULL,
    supplier INT DEFAULT 0,
    type_supplier TEXT
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS customers (
    pid BIGINT PRIMARY KEY,
    bin TEXT NOT NULL,
    iin TEXT,
    inn TEXT,
    unp TEXT,
    name_ru TEXT NOT NULL,
    full_name_ru TEXT,
    email TEXT,
    phone TEXT,
    website TEXT,
    country_code TEXT,
    qvazi INT DEFAULT 0,
    customer INT DEFAULT 0,
    organizer INT DEFAULT 0,
    mark_national_company INT DEFAULT 0,
    year INT NOT NULL,
    supplier INT DEFAULT 0,
    type_supplier TEXT
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS suppliers;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS customers;
-- +goose StatementEnd
