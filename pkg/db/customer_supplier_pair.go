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

func (r *CustomerSupplierPairRepository) UpdatePairCounts(ctx context.Context, pairs []models.CustomerSupplierPair) error {
	if len(pairs) == 0 {
		return nil
	}

	query := `
        INSERT INTO customer_supplier_pairs (customer_bin, supplier_bin, count)
        VALUES %s
        ON CONFLICT (customer_bin, supplier_bin) DO UPDATE
        SET count = customer_supplier_pairs.count + EXCLUDED.count;
    `

	valueStrings := make([]string, 0, len(pairs))
	valueArgs := make([]interface{}, 0, len(pairs)*3)

	for i, pair := range pairs {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d)",
			i*3+1, i*3+2, i*3+3))
		valueArgs = append(valueArgs,
			pair.CustomerBIN,
			pair.SupplierBIN,
			pair.Count)
	}

	fullQuery := fmt.Sprintf(query, strings.Join(valueStrings, ", "))

	_, err := r.db.ExecContext(ctx, fullQuery, valueArgs...)
	return err
}

func (r *CustomerSupplierPairRepository) GetCommonPairs(ctx context.Context, threshold int) ([]models.CustomerSupplierPair, error) {
	query := `
        SELECT customer_bin, supplier_bin, count
        FROM customer_supplier_pairs
        WHERE count >= $1
        ORDER BY count DESC;
    `
	rows, err := r.db.QueryContext(ctx, query, threshold)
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
