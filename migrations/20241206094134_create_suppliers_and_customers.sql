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
    qvazi BOOLEAN DEFAULT FALSE,
    customer BOOLEAN DEFAULT FALSE,
    organizer BOOLEAN DEFAULT FALSE,
    mark_national_company BOOLEAN DEFAULT FALSE,
    year INT NOT NULL,
    supplier BOOLEAN DEFAULT FALSE,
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
    qvazi BOOLEAN DEFAULT FALSE,
    customer BOOLEAN DEFAULT FALSE,
    organizer BOOLEAN DEFAULT FALSE,
    mark_national_company BOOLEAN DEFAULT FALSE,
    year INT NOT NULL,
    supplier BOOLEAN DEFAULT FALSE,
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
