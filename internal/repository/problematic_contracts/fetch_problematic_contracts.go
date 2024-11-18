package repository

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"github.com/RomanVassilchenko/DACA/internal/models"
	"github.com/lib/pq"
)

func (r *Repository) FetchProblematicContracts(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ProblematicContract, error) {
	queryBuilder := sq.Select(
		"id",
		"contract_number_sys",
		"crdate",
		"pay_date",
		"COALESCE(act_types, ARRAY[]::text[]) AS act_types",
	).
		From("problematic_contracts").
		Where(sq.Eq{"is_deleted": false})

	for _, criterion := range sortCriteria {
		queryBuilder = queryBuilder.OrderBy(criterion)
	}

	queryBuilder = queryBuilder.Limit(uint64(limit)).Offset(uint64(offset))

	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []models.ProblematicContract
	for rows.Next() {
		var contract models.ProblematicContract
		err := rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.PayDate,
			pq.Array(&contract.ActTypes),
		)
		if err != nil {
			return nil, err
		}
		contracts = append(contracts, contract)
	}

	return contracts, nil
}

func (r *Repository) FetchProblematicContractsByCustomer(ctx context.Context, customerBIN string) ([]models.ProblematicContract, error) {
	query := `
        SELECT pc.id, pc.contract_number_sys, pc.crdate, pc.pay_date, COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types
        FROM problematic_contracts pc
        JOIN contracts c ON c.id = pc.id
        WHERE c.customer_bin = $1
        AND pc.is_deleted = false;
    `

	rows, err := r.db.QueryContext(ctx, query, customerBIN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []models.ProblematicContract
	for rows.Next() {
		var contract models.ProblematicContract
		err := rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.PayDate,
			pq.Array(&contract.ActTypes),
		)
		if err != nil {
			return nil, err
		}
		contracts = append(contracts, contract)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return contracts, nil
}

func (r *Repository) FetchProblematicContractsBySupplier(ctx context.Context, supplierBIN string) ([]models.ProblematicContract, error) {
	query := `
        SELECT pc.id, pc.contract_number_sys, pc.crdate, pc.pay_date, COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types
        FROM problematic_contracts pc
        JOIN contracts c ON c.id = pc.id
        WHERE c.supplier_bin = $1
        AND pc.is_deleted = false;
    `

	rows, err := r.db.QueryContext(ctx, query, supplierBIN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []models.ProblematicContract
	for rows.Next() {
		var contract models.ProblematicContract
		err := rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.PayDate,
			pq.Array(&contract.ActTypes),
		)
		if err != nil {
			return nil, err
		}
		contracts = append(contracts, contract)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return contracts, nil
}
