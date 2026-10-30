-- name: ListHomeRegions :many
SELECT region_id, COALESCE(values[1], '')::text AS region_name
FROM regions
WHERE region_id > 0
ORDER BY region_id;

-- name: ListHomeCompanyNames :many
SELECT DISTINCT ON (bin) bin, COALESCE(name_ru, '')::text AS name
FROM company
WHERE bin = ANY(sqlc.arg(bins)::text[]);
