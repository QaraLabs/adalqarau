package repository

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (r *CustomerSupplierPairRepository) GetPairsByCustomer(ctx context.Context, customerBIN string) ([]models.CustomerSupplierPair, error) {
	return r.getPairs(ctx, "customer_bin", customerBIN)
}

func (r *CustomerSupplierPairRepository) GetPairsBySupplier(ctx context.Context, supplierBIN string) ([]models.CustomerSupplierPair, error) {
	return r.getPairs(ctx, "supplier_bin", supplierBIN)
}

func (r *CustomerSupplierPairRepository) getPairs(ctx context.Context, column, value string) ([]models.CustomerSupplierPair, error) {
	query := `
        SELECT id, customer_bin, supplier_bin, count, customer_percentage, supplier_percentage
        FROM customer_supplier_pairs
        WHERE ` + column + ` = $1
        AND is_deleted = false
        AND hidden = false;
    `

	rows, err := r.db.QueryContext(ctx, query, value)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pairs []models.CustomerSupplierPair
	for rows.Next() {
		var pair models.CustomerSupplierPair
		err := rows.Scan(
			&pair.ID,
			&pair.CustomerBIN,
			&pair.SupplierBIN,
			&pair.Count,
			&pair.CustomerPercentage,
			&pair.SupplierPercentage,
		)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, pair)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return pairs, nil
}

func (r *CustomerSupplierPairRepository) GetPairByID(ctx context.Context, id int64) (models.CustomerSupplierPair, error) {
	query := `
        SELECT id, customer_bin, supplier_bin, count, customer_percentage, supplier_percentage
        FROM customer_supplier_pairs
        WHERE id = $1
        AND is_deleted = false
        AND hidden = false;
    `

	var pair models.CustomerSupplierPair
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&pair.ID,
		&pair.CustomerBIN,
		&pair.SupplierBIN,
		&pair.Count,
		&pair.CustomerPercentage,
		&pair.SupplierPercentage,
	)
	if err != nil {
		return pair, err
	}

	return pair, nil
}
