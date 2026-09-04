-- name: UpsertRNUEntry :exec
INSERT INTO rnu_entries (
    source_entry_id, rnu_id, supplier_bin, supplier_name_ru, supplier_name_kk,
    reason_id, source_system_id, start_date, end_date, index_date, synced_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
ON CONFLICT (source_entry_id) DO UPDATE SET
    rnu_id = EXCLUDED.rnu_id,
    supplier_bin = EXCLUDED.supplier_bin,
    supplier_name_ru = EXCLUDED.supplier_name_ru,
    supplier_name_kk = EXCLUDED.supplier_name_kk,
    reason_id = EXCLUDED.reason_id,
    source_system_id = EXCLUDED.source_system_id,
    start_date = EXCLUDED.start_date,
    end_date = EXCLUDED.end_date,
    index_date = EXCLUDED.index_date,
    synced_at = NOW();

-- name: ReconcileRNUEntries :execrows
DELETE FROM rnu_entries
WHERE NOT (source_entry_id = ANY(sqlc.arg(seen_ids)::text[]));

-- name: CountRNUEntries :one
SELECT COUNT(*)::bigint FROM rnu_entries;

-- name: ListCompanyRNUEntries :many
SELECT source_entry_id, rnu_id, supplier_bin, supplier_name_ru, supplier_name_kk,
       reason_id, source_system_id, start_date, end_date, index_date
FROM rnu_entries entry
WHERE entry.supplier_bin = sqlc.arg(supplier_bin)
  AND (
      sqlc.arg(has_all_regions)::boolean
      OR EXISTS (
          SELECT 1
          FROM contracts contract
          WHERE (contract.customer_bin = entry.supplier_bin OR contract.supplier_bin = entry.supplier_bin)
            AND contract.region_id = ANY(sqlc.arg(region_ids)::integer[])
            AND contract.deleted = 0
      )
  )
ORDER BY end_date DESC NULLS FIRST, rnu_id DESC, source_entry_id DESC;
