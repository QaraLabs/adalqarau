package repository

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewMonitoringRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) GetContractsCount(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM contracts`
	var count int
	err := r.pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get contracts count: %w", err)
	}
	return count, nil
}

func (r *Repository) GetContractDiffCount(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM contract_diffs`
	var count int
	err := r.pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get contract diffs count: %w", err)
	}
	return count, nil
}

func (r *Repository) GetCustomerSupplierPairsCount(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM customer_supplier_pairs WHERE hidden = false`
	var count int
	err := r.pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get customer-supplier pairs count: %w", err)
	}
	return count, nil
}

func (r *Repository) GetProblematicContractsCount(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM problematic_contracts`
	var count int
	err := r.pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get problematic contracts count: %w", err)
	}
	return count, nil
}

func (r *Repository) SaveMonitoringInfo(ctx context.Context, info models.MonitoringInfo) error {
	query := `
		INSERT INTO monitoring_info
		(contract_count, contract_diff_count, customer_supplier_pairs_count, problematic_contracts_count, calculated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	var id int
	err := r.pool.QueryRow(ctx, query, info.ContractsCount, info.ContractDiffCount, info.CustomerSupplierPairsCount, info.ProblematicContractsCount, info.CalculatedAt).
		Scan(&id)
	if err != nil {
		return fmt.Errorf("failed to save monitoring info: %w", err)
	}
	return nil
}

func (r *Repository) GetLatestMonitoringInfo(ctx context.Context) (models.MonitoringInfo, error) {
	query := `
		SELECT contract_count, contract_diff_count, customer_supplier_pairs_count, problematic_contracts_count, calculated_at
		FROM monitoring_info
		ORDER BY calculated_at DESC
		LIMIT 1`

	var info models.MonitoringInfo
	err := r.pool.QueryRow(ctx, query).
		Scan(&info.ContractsCount, &info.ContractDiffCount, &info.CustomerSupplierPairsCount, &info.ProblematicContractsCount, &info.CalculatedAt)
	if err != nil {
		return models.MonitoringInfo{}, fmt.Errorf("failed to get latest monitoring info: %w", err)
	}
	return info, nil
}
