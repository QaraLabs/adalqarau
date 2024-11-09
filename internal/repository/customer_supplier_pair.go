package repository

import (
	"context"
	"database/sql"

	"github.com/Masterminds/squirrel"
	"github.com/RomanVassilchenko/DACA/internal/models"
)

type CustomerSupplierPairRepository struct {
	db *sql.DB
	sb squirrel.StatementBuilderType
}

func NewCustomerSupplierPairRepository(db *sql.DB) *CustomerSupplierPairRepository {
	return &CustomerSupplierPairRepository{
		db: db,
		sb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar).RunWith(db),
	}
}

func (r *CustomerSupplierPairRepository) ProcessContractsForPairs(ctx context.Context) error {
	insert := r.sb.Insert("customer_supplier_pairs").
		Columns("customer_bin", "supplier_bin", "count", "is_deleted").
		Select(
			squirrel.Select("customer_bin", "supplier_bin", "COUNT(*)", "false").
				From("contracts AS c").
				Where(squirrel.And{
					squirrel.Expr("customer_bin IS NOT NULL"),
					squirrel.Expr("supplier_bin IS NOT NULL"),
					squirrel.Eq{"ref_contract_year_type_id": 1},
					squirrel.Expr("root_id = id"),
				}).
				GroupBy("customer_bin", "supplier_bin").
				Having("COUNT(*) >= ?", 5).
				Having("COUNT(*) >= 0.7 * (SELECT COUNT(*) FROM contracts AS c_total WHERE c_total.customer_bin = c.customer_bin)"),
		).
		Suffix("ON CONFLICT (customer_bin, supplier_bin) DO UPDATE SET count = EXCLUDED.count WHERE customer_supplier_pairs.count <> EXCLUDED.count")

	_, err := insert.ExecContext(ctx)
	return err
}

func (r *CustomerSupplierPairRepository) SaveContractsCustomerSupplierRaw(ctx context.Context, contracts models.ContractsCustomerSupplierRaw) error {
	if len(contracts.Contract) == 0 {
		return nil
	}

	insert := r.sb.Insert("contracts_customer_supplier_raw").
		Columns("contract_id", "customer_bin", "supplier_bin", "crdate", "last_update_date", "fin_year", "ref_contract_type_id", "root_id").
		Suffix("ON CONFLICT (contract_id, customer_bin, supplier_bin, ref_contract_type_id, root_id) DO NOTHING")

	for _, contract := range contracts.Contract {
		insert = insert.Values(
			contract.ContractID,
			contract.CustomerBIN,
			contract.SupplierBIN,
			contract.CrDate,
			contract.LastUpdateDate,
			contract.FinYear,
			contract.RefContractTypeId,
			contract.RootID,
		)
	}

	_, err := insert.ExecContext(ctx)
	return err
}

func (r *CustomerSupplierPairRepository) GetCommonPairs(ctx context.Context) ([]models.CustomerSupplierPair, error) {
	query := r.sb.Select("id", "customer_bin", "supplier_bin", "count").
		From("customer_supplier_pairs").
		Where(squirrel.Eq{"is_deleted": false}).
		OrderBy("count DESC")

	rows, err := query.QueryContext(ctx)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pairs []models.CustomerSupplierPair
	for rows.Next() {
		var pair models.CustomerSupplierPair
		err := rows.Scan(&pair.ID, &pair.CustomerBIN, &pair.SupplierBIN, &pair.Count)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, pair)
	}
	return pairs, nil
}

func (r *CustomerSupplierPairRepository) DeleteCustomerSupplierPair(ctx context.Context, id int64) error {
	query := `
        UPDATE customer_supplier_pairs
				SET is_deleted = true
        WHERE id = $1
    `
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
