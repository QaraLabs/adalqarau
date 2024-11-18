package repository

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (r *CustomerSupplierPairRepository) GetPairsByCustomer(ctx context.Context, customerBIN string) ([]models.CustomerSupplierPair, error) {
	query := `
        SELECT id, customer_bin, supplier_bin, count, customer_percentage, supplier_percentage
        FROM customer_supplier_pairs
        WHERE customer_bin = $1
        AND is_deleted = false
        AND hidden = false;
    `
	rows, err := r.db.QueryContext(ctx, query, customerBIN)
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

func (r *CustomerSupplierPairRepository) GetPairsBySupplier(ctx context.Context, supplierBIN string) ([]models.CustomerSupplierPair, error) {
	query := `
        SELECT id, customer_bin, supplier_bin, count, customer_percentage, supplier_percentage
        FROM customer_supplier_pairs
        WHERE supplier_bin = $1
        AND is_deleted = false
        AND hidden = false;
    `
	rows, err := r.db.QueryContext(ctx, query, supplierBIN)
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
