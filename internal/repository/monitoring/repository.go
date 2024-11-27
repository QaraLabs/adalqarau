package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Masterminds/squirrel"
)

type Repository struct {
	db *sql.DB
	sb squirrel.StatementBuilderType
}

func NewMonitoringRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
		sb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar).RunWith(db),
	}
}

func (r *Repository) GetContractsCount(ctx context.Context) (int, error) {
	query := r.sb.
		Select("COUNT(*)").
		From("contracts")

	var count int
	if err := query.QueryRowContext(ctx).Scan(&count); err != nil {
		return 0, fmt.Errorf("failed to get contracts count: %w", err)
	}
	return count, nil
}

func (r *Repository) GetContractDiffCount(ctx context.Context) (int, error) {
	query := r.sb.
		Select("COUNT(*)").
		From("contract_diffs")

	var count int
	if err := query.QueryRowContext(ctx).Scan(&count); err != nil {
		return 0, fmt.Errorf("failed to get contract diffs count: %w", err)
	}
	return count, nil
}

func (r *Repository) GetCustomerSupplierPairsCount(ctx context.Context) (int, error) {
	query := r.sb.
		Select("COUNT(*)").
		From("customer_supplier_pairs").
		Where("hidden = false")

	var count int
	if err := query.QueryRowContext(ctx).Scan(&count); err != nil {
		return 0, fmt.Errorf("failed to get customer-supplier pairs count: %w", err)
	}
	return count, nil
}

func (r *Repository) GetProblematicContractsCount(ctx context.Context) (int, error) {
	query := r.sb.
		Select("COUNT(*)").
		From("problematic_contracts")

	var count int
	if err := query.QueryRowContext(ctx).Scan(&count); err != nil {
		return 0, fmt.Errorf("failed to get problematic contracts count: %w", err)
	}
	return count, nil
}
