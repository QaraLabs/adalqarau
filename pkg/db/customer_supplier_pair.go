package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/RomanVassilchenko/DACA/models"
)

type CustomerSupplierPairRepository struct {
	db *sql.DB
}

func NewCustomerSupplierPairRepository(db *sql.DB) *CustomerSupplierPairRepository {
	return &CustomerSupplierPairRepository{db: db}
}

func (r *CustomerSupplierPairRepository) ProcessContractsForPairs(ctx context.Context) error {
	query := `
        INSERT INTO customer_supplier_pairs (
            customer_bin, supplier_bin, count, is_deleted
        )
        SELECT customer_bin, supplier_bin, COUNT(*) AS count, false AS is_deleted
        FROM contracts AS c
        WHERE
            customer_bin IS NOT NULL
            AND supplier_bin IS NOT NULL
            AND ref_contract_year_type_id = 1
            AND root_id = id
        GROUP BY customer_bin, supplier_bin
        HAVING
            COUNT(*) >= 5
            AND COUNT(*) >= 0.7 * (SELECT COUNT(*) FROM contracts AS c_total WHERE c_total.customer_bin = c.customer_bin)
        ON CONFLICT (customer_bin, supplier_bin) DO UPDATE
        SET count = EXCLUDED.count
        WHERE customer_supplier_pairs.count <> EXCLUDED.count;
    `

	_, err := r.db.ExecContext(ctx, query)
	return err
}

func (r *CustomerSupplierPairRepository) SaveContractsCustomerSupplierRaw(ctx context.Context, contracts models.ContractsCustomerSupplierRaw) error {
	if len(contracts.Contract) == 0 {
		return nil
	}

	query := `
        INSERT INTO contracts_customer_supplier_raw (
            contract_id, customer_bin, supplier_bin, crdate, last_update_date, fin_year, ref_contract_type_id, root_id
        )
        VALUES %s
        ON CONFLICT (contract_id, customer_bin, supplier_bin, ref_contract_type_id, root_id) DO NOTHING;
    `

	valueStrings := make([]string, 0, len(contracts.Contract))
	valueArgs := make([]interface{}, 0, len(contracts.Contract)*8)

	for i, contract := range contracts.Contract {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			i*8+1, i*8+2, i*8+3, i*8+4, i*8+5, i*8+6, i*8+7, i*8+8))

		valueArgs = append(valueArgs,
			contract.ContractID,
			contract.CustomerBIN,
			contract.SupplierBIN,
			contract.CrDate,
			contract.LastUpdateDate,
			contract.FinYear,
			contract.RefContractTypeId,
			contract.RootID)
	}

	fullQuery := fmt.Sprintf(query, strings.Join(valueStrings, ", "))

	_, err := r.db.ExecContext(ctx, fullQuery, valueArgs...)
	return err
}

func (r *CustomerSupplierPairRepository) GetCommonPairs(ctx context.Context) ([]models.CustomerSupplierPair, error) {
	query := `
        SELECT customer_bin, supplier_bin, count
        FROM customer_supplier_pairs
        WHERE is_deleted = false
        ORDER BY count DESC;
    `
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pairs []models.CustomerSupplierPair
	for rows.Next() {
		var pair models.CustomerSupplierPair
		err := rows.Scan(&pair.CustomerBIN, &pair.SupplierBIN, &pair.Count)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, pair)
	}
	return pairs, nil
}
