package company_indicators

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company_indicators"
	"github.com/Masterminds/squirrel"
)

// GetCompanyIndicatorsSummary retrieves summary statistics for a company's appearances.
func (r *Repository) GetCompanyIndicatorsSummary(
	ctx context.Context,
	bin string,
	year int32,
) (*company_indicators.IndicatorSummary, error) {
	const op = "Repository.GetCompanyIndicatorsSummary"

	summary := &company_indicators.IndicatorSummary{}

	// Get dumping contracts count
	dumpingCount, err := r.getIndicatorCount(ctx, "dumping_contracts", bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: dumping contracts: %w", op, err)
	}
	summary.DumpingContractsCount = dumpingCount

	// Get minimal dumping contracts count
	minimalDumpingCount, err := r.getIndicatorCount(ctx, "minimal_dumping_contracts", bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: minimal dumping contracts: %w", op, err)
	}
	summary.MinimalDumpingContractsCount = minimalDumpingCount

	// Get contract diffs count
	contractDiffCount, err := r.getIndicatorCount(ctx, "contract_diffs", bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: contract diffs: %w", op, err)
	}
	summary.ContractDiffCount = contractDiffCount

	// Get customer supplier pairs count
	pairCount, err := r.getIndicatorCount(ctx, "customer_supplier_pairs", bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: customer supplier pairs: %w", op, err)
	}
	summary.CustomerSupplierPairCount = pairCount

	// Get problematic contracts count
	problematicCount, err := r.getIndicatorCount(ctx, "problematic_contracts", bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: problematic contracts: %w", op, err)
	}
	summary.ProblematicContractsCount = problematicCount

	// Get frequent cobidders count
	frequentCobiddersCount, err := r.getFrequentCobiddersCount(ctx, bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: frequent cobidders: %w", op, err)
	}
	summary.FrequentCobiddersCount = frequentCobiddersCount

	// Get anomalous prices count
	anomalousPricesCount, err := r.getAnomalousPricesCount(ctx, bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: anomalous prices: %w", op, err)
	}
	summary.AnomalousPricesCount = anomalousPricesCount

	// Calculate total
	summary.TotalCount = summary.DumpingContractsCount +
		summary.MinimalDumpingContractsCount +
		summary.ContractDiffCount +
		summary.CustomerSupplierPairCount +
		summary.ProblematicContractsCount +
		summary.FrequentCobiddersCount +
		summary.AnomalousPricesCount

	return summary, nil
}

// getIndicatorCount is a helper function to get count from a specific indicator table.
func (r *Repository) getIndicatorCount(
	ctx context.Context,
	tableName string,
	bin string,
	year int32,
) (int32, error) {
	const op = "Repository.getIndicatorCount"

	queryBuilder := squirrel.Select("COUNT(*)").
		From(tableName).
		Where(squirrel.Eq{"status": common.InReview}).
		Where(squirrel.Or{
			squirrel.Eq{"customer_bin": bin},
			squirrel.Eq{"supplier_bin": bin},
		})

	// Add hidden=false filter for tables that have this column
	if tableName == "customer_supplier_pairs" {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"hidden": false})
	}

	if year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"year": year})
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	var count int32
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

// getFrequentCobiddersCount is a helper function to get count from frequent_cobidders table.
// This table uses participant_bin_1 and participant_bin_2 instead of customer_bin/supplier_bin.
func (r *Repository) getFrequentCobiddersCount(
	ctx context.Context,
	bin string,
	year int32,
) (int32, error) {
	const op = "Repository.getFrequentCobiddersCount"

	queryBuilder := squirrel.Select("COUNT(*)").
		From("frequent_cobidders").
		Where(squirrel.Eq{"status": common.InReview}).
		Where(squirrel.Eq{"hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"participant_bin_1": bin},
			squirrel.Eq{"participant_bin_2": bin},
		})

	if year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"year": year})
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	var count int32
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

// getAnomalousPricesCount is a helper function to get count from anomalous_prices table.
func (r *Repository) getAnomalousPricesCount(
	ctx context.Context,
	bin string,
	year int32,
) (int32, error) {
	const op = "Repository.getAnomalousPricesCount"

	queryBuilder := squirrel.Select("COUNT(*)").
		From("anomalous_prices").
		Where(squirrel.Eq{"status": common.InReview}).
		Where(squirrel.Or{
			squirrel.Eq{"customer_bin": bin},
			squirrel.Eq{"supplier_bin": bin},
		})

	if year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"year": year})
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	var count int32
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}
