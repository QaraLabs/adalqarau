package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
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

func (r *Repository) SaveMonitoringInfo(ctx context.Context, info models.MonitoringInfo) error {
	query := r.sb.
		Insert("monitoring_info").
		Columns("contracts_count", "contract_diff_count", "customer_supplier_pairs_count", "problematic_contracts_count", "calculated_at").
		Values(info.ContractsCount, info.ContractDiffCount, info.CustomerSupplierPairsCount, info.ProblematicContractsCount, info.CalculatedAt).
		Suffix("RETURNING id")

	var id int
	if err := query.QueryRowContext(ctx).Scan(&id); err != nil {
		return fmt.Errorf("failed to save monitoring info: %w", err)
	}
	return nil
}

func (r *Repository) GetLatestMonitoringInfo(ctx context.Context) (models.MonitoringInfo, error) {
	query := r.sb.
		Select("contracts_count", "contract_diff_count", "customer_supplier_pairs_count", "problematic_contracts_count", "calculated_at").
		From("monitoring_info").
		OrderBy("calculated_at DESC").
		Limit(1)

	var info models.MonitoringInfo
	if err := query.QueryRowContext(ctx).Scan(&info.ContractsCount, &info.ContractDiffCount, &info.CustomerSupplierPairsCount, &info.ProblematicContractsCount, &info.CalculatedAt); err != nil {
		return models.MonitoringInfo{}, fmt.Errorf("failed to get latest monitoring info: %w", err)
	}
	return info, nil
}
