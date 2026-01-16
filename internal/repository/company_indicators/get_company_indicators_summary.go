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
	dumpingCount, err := r.getIndicatorCount(ctx, "indicators.super_dumping", bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: dumping contracts: %w", op, err)
	}
	summary.DumpingContractsCount = dumpingCount

	// Get minimal dumping contracts count
	minimalDumpingCount, err := r.getIndicatorCount(ctx, "indicators.minimal_dumping", bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: minimal dumping contracts: %w", op, err)
	}
	summary.MinimalDumpingContractsCount = minimalDumpingCount

	// Get contract diffs count
	contractDiffCount, err := r.getIndicatorCount(ctx, "indicators.contract_sum_increase", bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: contract diffs: %w", op, err)
	}
	summary.ContractDiffCount = contractDiffCount

	// Get customer supplier pairs count
	pairCount, err := r.getIndicatorCount(ctx, "partnerships.partnership_intensity", bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: customer supplier pairs: %w", op, err)
	}
	summary.CustomerSupplierPairCount = pairCount

	// Get problematic contracts count
	problematicCount, err := r.getIndicatorCount(ctx, "indicators.accelerated_payments", bin, year)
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
	if tableName == "partnerships.partnership_intensity" {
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

// getFrequentCobiddersCount is a helper function to get count from all frequent_cobidders tables.
// Returns combined count from pairs, triples, and quadruples tables.
func (r *Repository) getFrequentCobiddersCount(
	ctx context.Context,
	bin string,
	year int32,
) (int32, error) {
	const op = "Repository.getFrequentCobiddersCount"

	var totalCount int32

	// Query pairs table (participant_bin_1, participant_bin_2)
	count1, err := r.getFrequentCobiddersCountForTable(
		ctx,
		"partnerships.joint_bidders_2",
		bin,
		year,
		common.ParticipantCountPairs,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: pairs: %w", op, err)
	}
	totalCount += count1

	// Query triples table (participant_bin_1, participant_bin_2, participant_bin_3)
	count2, err := r.getFrequentCobiddersCountForTable(
		ctx,
		"partnerships.joint_bidders_3",
		bin,
		year,
		common.ParticipantCountTriples,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: triples: %w", op, err)
	}
	totalCount += count2

	// Query quadruples table (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4)
	count3, err := r.getFrequentCobiddersCountForTable(
		ctx,
		"partnerships.joint_bidders_4",
		bin,
		year,
		common.ParticipantCountQuadruples,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: quadruples: %w", op, err)
	}
	totalCount += count3

	return totalCount, nil
}

// getFrequentCobiddersCountForTable gets count from a specific frequent_cobidders table.
func (r *Repository) getFrequentCobiddersCountForTable(
	ctx context.Context,
	tableName string,
	bin string,
	year int32,
	participantCount int32,
) (int32, error) {
	// Build OR condition for all participant BIN columns
	binConditions := squirrel.Or{
		squirrel.Eq{"participant_bin_1": bin},
		squirrel.Eq{"participant_bin_2": bin},
	}
	if participantCount >= common.ParticipantCountTriples {
		binConditions = append(binConditions, squirrel.Eq{"participant_bin_3": bin})
	}
	if participantCount >= common.ParticipantCountQuadruples {
		binConditions = append(binConditions, squirrel.Eq{"participant_bin_4": bin})
	}

	queryBuilder := squirrel.Select("COUNT(*)").
		From(tableName).
		Where(squirrel.Eq{"status": common.InReview}).
		Where(squirrel.Eq{"hidden": false}).
		Where(binConditions)

	if year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"year": year})
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, err
	}

	var count int32
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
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
		From("indicators.anomalous_prices").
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
