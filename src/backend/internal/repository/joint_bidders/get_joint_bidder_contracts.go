package joint_bidders

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (r *Repository) GetJointBidderContracts(
	ctx context.Context,
	bins []string,
	year int32,
	regions []int32,
	limit int32,
	offset int32,
) ([]contract.Contract, int64, error) {
	const op = "joint_bidders.Repository.GetJointBidderContracts"

	const jointTenders = `
		SELECT tp.trd_buy_id
		FROM tender_participants tp
		WHERE tp.supplier_bin = ANY($1::text[])
		GROUP BY tp.trd_buy_id
		HAVING COUNT(DISTINCT tp.supplier_bin) = cardinality($1::text[])`
	const where = `
		c.trd_buy_id IN (` + jointTenders + `)
		AND c.id = c.root_id AND c.parent_id = 0
		AND ($2::integer = 0 OR c.fin_year = $2)
		AND c.region_id = ANY($3::integer[])`
	query := `
		SELECT c.id, c.contract_sum, c.fakt_sum, c.root_id, c.parent_id, c.customer_bin, c.supplier_bin,
			COALESCE(c.crdate::text, ''), COALESCE(c.last_update_date::text, ''), c.fin_year, c.fakt_trade_name
		FROM contracts c
		WHERE ` + where + `
		ORDER BY c.crdate DESC NULLS LAST, c.id DESC
		LIMIT $4 OFFSET $5`

	rows, err := r.pool.Query(ctx, query, bins, year, regions, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var contracts []contract.Contract
	for rows.Next() {
		var item contract.Contract
		if err = rows.Scan(
			&item.ID,
			&item.ContractSum,
			&item.FaktSum,
			&item.RootID,
			&item.ParentID,
			&item.CustomerBIN,
			&item.SupplierBIN,
			&item.CrDate,
			&item.LastUpdateDate,
			&item.FinYear,
			&item.FaktTradeName,
		); err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}
		contracts = append(contracts, item)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	var total int64
	if err = r.pool.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM contracts c WHERE "+where,
		bins,
		year,
		regions,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	return contracts, total, nil
}
