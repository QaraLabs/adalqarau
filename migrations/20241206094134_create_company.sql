-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS company (
        pid BIGINT PRIMARY KEY,
        bin TEXT NOT NULL,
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
        type_supplier TEXT,
        company_type TEXT
    );

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_bin ON company (bin);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_inclusive ON company (bin) INCLUDE (
    name_ru,
    full_name_ru,
    email,
    phone,
    website,
    country_code,
    qvazi,
    customer,
    organizer,
    mark_national_company,
    year,
    supplier,
    type_supplier,
    company_type
);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
--
-- DROP TABLE IF EXISTS company;
--
-- +goose StatementEnd
