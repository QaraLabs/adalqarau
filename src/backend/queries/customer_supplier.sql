-- name: GetCompanyByBIN :one
SELECT
    pid,
    bin,
    name_ru,
    COALESCE(full_name_ru, '') AS full_name_ru,
    COALESCE(name_kk, '') AS name_kk,
    COALESCE(full_name_kk, '') AS full_name_kk,
    COALESCE(email, '') AS email,
    COALESCE(phone, '') AS phone,
    COALESCE(website, '') AS website,
    COALESCE(country_code, '') AS country_code,
    COALESCE(qvazi, 0)::int AS qvazi,
    COALESCE(customer, 0)::int AS customer,
    COALESCE(organizer, 0)::int AS organizer,
    COALESCE(mark_national_company, 0)::int AS mark_national_company,
    year,
    COALESCE(supplier, 0)::int AS supplier,
    COALESCE(type_supplier::int, 0)::int AS type_supplier
FROM company
WHERE bin = sqlc.arg('bin')
LIMIT 1;

-- name: CountCompanies :one
SELECT COUNT(*) FROM company;

-- name: ListCompaniesByBINs :many
SELECT
    pid,
    bin,
    name_ru,
    COALESCE(full_name_ru, '') AS full_name_ru,
    COALESCE(name_kk, '') AS name_kk,
    COALESCE(full_name_kk, '') AS full_name_kk,
    COALESCE(email, '') AS email,
    COALESCE(phone, '') AS phone,
    COALESCE(website, '') AS website,
    COALESCE(country_code, '') AS country_code,
    COALESCE(qvazi, 0)::int AS qvazi,
    COALESCE(customer, 0)::int AS customer,
    COALESCE(organizer, 0)::int AS organizer,
    COALESCE(mark_national_company, 0)::int AS mark_national_company,
    year,
    COALESCE(supplier, 0)::int AS supplier,
    COALESCE(type_supplier::int, 0)::int AS type_supplier
FROM company
WHERE bin = ANY(sqlc.arg('bins')::text[])
ORDER BY bin;

-- name: ListCompaniesByType :many
SELECT
    pid,
    bin,
    name_ru,
    COALESCE(full_name_ru, '') AS full_name_ru,
    COALESCE(name_kk, '') AS name_kk,
    COALESCE(full_name_kk, '') AS full_name_kk,
    COALESCE(email, '') AS email,
    COALESCE(phone, '') AS phone,
    COALESCE(website, '') AS website,
    COALESCE(country_code, '') AS country_code,
    COALESCE(qvazi, 0)::int AS qvazi,
    COALESCE(customer, 0)::int AS customer,
    COALESCE(organizer, 0)::int AS organizer,
    COALESCE(mark_national_company, 0)::int AS mark_national_company,
    year,
    COALESCE(supplier, 0)::int AS supplier,
    COALESCE(type_supplier::int, 0)::int AS type_supplier
FROM company
WHERE (sqlc.arg('is_customer')::bool AND customer <> 0)
    OR (sqlc.arg('is_supplier')::bool AND supplier <> 0)
ORDER BY name_ru;
