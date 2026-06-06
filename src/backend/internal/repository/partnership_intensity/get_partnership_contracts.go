package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetPartnershipContracts(
	ctx context.Context,
	customerBIN string,
	supplierBIN string,
	year int32,
	regions []int32,
	limit int32,
	offset int32,
) ([]contract.Contract, int64, error) {
	const op = "repository.Repository.GetPartnershipContracts"

	const where = `
		customer_bin = $1 AND supplier_bin = $2
		AND id = root_id AND parent_id = 0
		AND ($3::integer = 0 OR fin_year = $3)
		AND region_id = ANY($4)`
	query := `
		SELECT id, contract_sum, fakt_sum, root_id, parent_id, customer_bin, supplier_bin,
			COALESCE(crdate::text, ''), COALESCE(last_update_date::text, ''), fin_year, fakt_trade_name
		FROM contracts
		WHERE ` + where + `
		ORDER BY crdate DESC NULLS LAST, id DESC
		LIMIT $5 OFFSET $6`

	rows, err := r.pool.Query(ctx, query, customerBIN, supplierBIN, year, regions, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	contracts, err := scanRelatedContracts(rows)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	var total int64
	if err = r.pool.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM contracts WHERE "+where,
		customerBIN,
		supplierBIN,
		year,
		regions,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return contracts, total, nil
}

func scanRelatedContracts(rows pgx.Rows) ([]contract.Contract, error) {
	var contracts []contract.Contract
	for rows.Next() {
		var item contract.Contract
		if err := rows.Scan(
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
			return nil, err
		}
		contracts = append(contracts, item)
	}
	return contracts, rows.Err()
}
