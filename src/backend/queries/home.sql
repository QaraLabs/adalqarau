-- name: ListHomeRegions :many
SELECT region_id, COALESCE(values[1], '')::text AS region_name
FROM regions
WHERE region_id > 0
ORDER BY region_id;

