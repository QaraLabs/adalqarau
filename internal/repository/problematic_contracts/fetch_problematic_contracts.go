package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
	"github.com/lib/pq"
)

func (r *Repository) FetchProblematicContracts(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ProblematicContract, error) {
	queryBuilder := sq.Select(
		"id",
		"contract_number_sys",
		"crdate",
		"pay_date",
		"pay_sum",
		"COALESCE(act_types, ARRAY[]::text[]) AS act_types",
	).
		From("problematic_contracts").
		Where(sq.Eq{"is_deleted": false})

	for _, criterion := range sortCriteria {
		queryBuilder = queryBuilder.OrderBy(criterion)
	}

	queryBuilder = queryBuilder.Limit(uint64(limit)).Offset(uint64(offset))

	return r.fetchProblematicContracts(ctx, queryBuilder)
}

func (r *Repository) FetchProblematicContractsByCustomer(ctx context.Context, customerBIN string) ([]models.ProblematicContract, error) {
	queryBuilder := sq.Select(
		"pc.id",
		"pc.contract_number_sys",
		"pc.crdate",
		"pc.pay_date",
		"pay_sum",
		"COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types",
	).
		From("problematic_contracts pc").
		Join("contracts c ON c.id = pc.id").
		Where(sq.Eq{"c.customer_bin": customerBIN, "pc.is_deleted": false})

	return r.fetchProblematicContracts(ctx, queryBuilder)
}

func (r *Repository) FetchProblematicContractsBySupplier(ctx context.Context, supplierBIN string) ([]models.ProblematicContract, error) {
	queryBuilder := sq.Select(
		"pc.id",
		"pc.contract_number_sys",
		"pc.crdate",
		"pc.pay_date",
		"pay_sum",
		"COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types",
	).
		From("problematic_contracts pc").
		Join("contracts c ON c.id = pc.id").
		Where(sq.Eq{"c.supplier_bin": supplierBIN, "pc.is_deleted": false})

	return r.fetchProblematicContracts(ctx, queryBuilder)
}

func (r *Repository) fetchProblematicContracts(ctx context.Context, queryBuilder sq.SelectBuilder) ([]models.ProblematicContract, error) {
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
			&contract.PaySum,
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

func (r *Repository) FetchProblematicContractByID(ctx context.Context, id int64) (models.ProblematicContract, error) {
	var contract models.ProblematicContract

	err := r.db.QueryRowContext(ctx, `
		SELECT
			id,
			contract_number_sys,
			crdate,
			pay_date,
			pay_sum,
			act_types
		FROM problematic_contracts
		WHERE id = $1
	`, id).Scan(
		&contract.ID,
		&contract.ContractNumberSys,
		&contract.CrDate,
		&contract.PayDate,
		&contract.PaySum,
		&contract.ActTypes,
	)

	if err != nil {
		return models.ProblematicContract{}, err
	}

	return contract, nil
}

func (r *Repository) GetAllProblematicContracts(ctx context.Context) ([]models.ProblematicContract, error) {
	queryBuilder := sq.Select(
		"id",
		"contract_number_sys",
		"crdate",
		"pay_date",
		"pay_sum",
		"COALESCE(act_types, ARRAY[]::text[]) AS act_types",
	).
		From("problematic_contracts").
		Where(sq.Eq{"is_deleted": false})

	return r.fetchProblematicContracts(ctx, queryBuilder)
}
