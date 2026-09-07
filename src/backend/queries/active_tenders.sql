-- name: ListActiveTenders :many
SELECT id, number, name_ru, name_kk, customer_bin, customer_name_ru,
       customer_name_kk, customer_region_id, published_at, application_deadline, status_id,
       status_ru, status_kk, total_sum
FROM active_tenders
WHERE application_deadline > now() AND id > sqlc.arg(after_id)
  AND (sqlc.arg(all_regions)::boolean OR customer_region_id = ANY(sqlc.arg(region_ids)::integer[]))
ORDER BY id LIMIT sqlc.arg(page_size);

-- name: ListActiveTenderItems :many
WITH page_items AS MATERIALIZED (
    SELECT * FROM active_tender_items
    WHERE tender_id = ANY(sqlc.arg(tender_ids)::bigint[])
), historical_prices AS MATERIALIZED (
    -- Reuse the historical average for lots sharing the same code and unit.
    -- Missing source codes have no comparable historical price.
    SELECT codes.enstru_code, codes.unit_code, history.average_price
    FROM (
        SELECT DISTINCT enstru_code, unit_code FROM page_items
        WHERE enstru_code <> '' AND unit_code <> ''
    ) codes
    CROSS JOIN LATERAL (
        SELECT avg(cp.price)::double precision AS average_price
        FROM contract_plans cp
        WHERE cp.ref_enstru_code = codes.enstru_code
          AND cp.ref_units_code = codes.unit_code
          AND cp.price > 0 AND cp.is_active = 1 AND coalesce(cp.is_deleted, 0) = 0
          AND cp.date_create >= now() - make_interval(days => sqlc.arg(history_days)::int)
          AND EXISTS (
              SELECT 1 FROM contracts c
              WHERE c.id = cp.contract_id
                AND c.deleted = 0
                AND (sqlc.arg(all_regions)::boolean OR c.region_id = ANY(sqlc.arg(region_ids)::integer[]))
          )
    ) history
)
SELECT i.id, i.tender_id, i.lot_id, i.name_ru, i.name_kk, i.enstru_code, i.unit_code,
       i.quantity, i.amount,
       coalesce(h.average_price, 0)::double precision AS historical_average_price,
       (h.average_price IS NOT NULL)::boolean AS has_historical_average_price
FROM page_items i
LEFT JOIN historical_prices h ON h.enstru_code = i.enstru_code AND h.unit_code = i.unit_code
ORDER BY i.tender_id, i.id, i.lot_id;

-- name: UpsertActiveTender :exec
INSERT INTO active_tenders (
    id, number, name_ru, name_kk, customer_bin, customer_name_ru,
    customer_name_kk, customer_region_id, published_at, application_deadline,
    status_id, status_ru, status_kk, total_sum, synced_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,now())
ON CONFLICT (id) DO UPDATE SET
    number=excluded.number, name_ru=excluded.name_ru, name_kk=excluded.name_kk,
    customer_bin=excluded.customer_bin, customer_name_ru=excluded.customer_name_ru,
    customer_name_kk=excluded.customer_name_kk, customer_region_id=excluded.customer_region_id,
    published_at=excluded.published_at,
    application_deadline=excluded.application_deadline, status_id=excluded.status_id,
    status_ru=excluded.status_ru, status_kk=excluded.status_kk,
    total_sum=excluded.total_sum, synced_at=now()
WHERE (active_tenders.number, active_tenders.name_ru, active_tenders.name_kk,
       active_tenders.customer_bin, active_tenders.customer_name_ru,
       active_tenders.customer_name_kk, active_tenders.customer_region_id, active_tenders.published_at,
       active_tenders.application_deadline, active_tenders.status_id,
       active_tenders.status_ru, active_tenders.status_kk, active_tenders.total_sum)
IS DISTINCT FROM
      (excluded.number, excluded.name_ru, excluded.name_kk,
       excluded.customer_bin, excluded.customer_name_ru,
       excluded.customer_name_kk, excluded.customer_region_id, excluded.published_at,
       excluded.application_deadline, excluded.status_id,
       excluded.status_ru, excluded.status_kk, excluded.total_sum);

-- name: DeleteActiveTenderItems :exec
DELETE FROM active_tender_items WHERE tender_id = $1;

-- name: InsertActiveTenderItem :exec
INSERT INTO active_tender_items
    (id,tender_id,name_ru,name_kk,enstru_code,unit_code,quantity,amount,lot_id)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9);

-- name: ReconcileActiveTenders :exec
DELETE FROM active_tenders
WHERE published_at >= sqlc.arg(window_start)
  AND NOT (id = ANY(sqlc.arg(seen_ids)::bigint[]));
