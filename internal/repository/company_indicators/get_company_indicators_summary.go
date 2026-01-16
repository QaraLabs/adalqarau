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
	contractDiffCount, err := r.getIndicatorCount(
		ctx,
		"indicators.contract_sum_increase",
		bin,
		year,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: contract diffs: %w", op, err)
	}
	summary.ContractDiffCount = contractDiffCount

	// Get partnership intensity count (all-time from partnership_intensity table)
	pairCount, err := r.getPartnershipIntensityCount(ctx, bin, false, 0)
	if err != nil {
		return nil, fmt.Errorf("%s: partnership intensity all-time: %w", op, err)
	}
	summary.CustomerSupplierPairCount = pairCount

	// Get partnership intensity yearly count (from partnership_intensity_years table)
	pairYearlyCount, err := r.getPartnershipIntensityCount(ctx, bin, true, year)
	if err != nil {
		return nil, fmt.Errorf("%s: partnership intensity yearly: %w", op, err)
	}
	summary.CustomerSupplierPairYearlyCount = pairYearlyCount

	// Get problematic contracts count
	problematicCount, err := r.getIndicatorCount(ctx, "indicators.accelerated_payments", bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: problematic contracts: %w", op, err)
	}
	summary.ProblematicContractsCount = problematicCount

	// Get frequent cobidders counts (all-time and yearly, broken down by group size)
	cobiddersCounts, err := r.getFrequentCobiddersCountsDetailed(ctx, bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: frequent cobidders: %w", op, err)
	}
	summary.FrequentCobiddersPairsCount = cobiddersCounts.PairsAllTime
	summary.FrequentCobiddersTriplesCount = cobiddersCounts.TriplesAllTime
	summary.FrequentCobiddersPairsYearlyCount = cobiddersCounts.PairsYearly
	summary.FrequentCobiddersTriplesYearlyCount = cobiddersCounts.TriplesYearly
	summary.FrequentCobiddersCount = cobiddersCounts.PairsAllTime + cobiddersCounts.TriplesAllTime

	// Get anomalous prices count
	anomalousPricesCount, err := r.getAnomalousPricesCount(ctx, bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: anomalous prices: %w", op, err)
	}
	summary.AnomalousPricesCount = anomalousPricesCount

	// Calculate total (using all-time values for partnership and joint bidders)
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

// getPartnershipIntensityCount gets count from partnership_intensity_years table.
// All data (including all-time with year=0) is stored in partnership_intensity_years.
// If yearly=false, counts records with year=0 (all-time aggregated records).
// If yearly=true and year=0, counts all records with year>0 (all yearly records).
// If yearly=true and year>0, counts records with that specific year.
func (r *Repository) getPartnershipIntensityCount(
	ctx context.Context,
	bin string,
	yearly bool,
	year int32,
) (int32, error) {
	const op = "Repository.getPartnershipIntensityCount"

	// All data is in partnership_intensity_years table
	// year=0 means all-time aggregated, year>0 means yearly data
	queryBuilder := squirrel.Select("COUNT(*)").
		From("partnerships.partnership_intensity_years").
		Where(squirrel.Eq{"status": common.InReview}).
		Where(squirrel.Eq{"hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"customer_bin": bin},
			squirrel.Eq{"supplier_bin": bin},
		})

	if yearly {
		// Yearly count: either specific year or all years > 0
		if year != 0 {
			queryBuilder = queryBuilder.Where(squirrel.Eq{"year": year})
		} else {
			queryBuilder = queryBuilder.Where(squirrel.Gt{"year": 0})
		}
	} else {
		// All-time count: year = 0
		queryBuilder = queryBuilder.Where(squirrel.Eq{"year": 0})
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

// frequentCobiddersCounts holds detailed counts for joint bidders (pairs and triples only).
type frequentCobiddersCounts struct {
	PairsAllTime   int32
	TriplesAllTime int32
	PairsYearly    int32
	TriplesYearly  int32
}

// getFrequentCobiddersCountsDetailed returns all joint bidders counts.
func (r *Repository) getFrequentCobiddersCountsDetailed(
	ctx context.Context,
	bin string,
	year int32,
) (*frequentCobiddersCounts, error) {
	const op = "Repository.getFrequentCobiddersCountsDetailed"

	counts := &frequentCobiddersCounts{}

	// All-time counts (from _years tables with year=0)
	pairsAllTime, err := r.getJointBiddersCountForYearsTable(
		ctx, "partnerships.joint_bidders_2_years", bin, false, 0, common.ParticipantCountPairs)
	if err != nil {
		return nil, fmt.Errorf("%s: pairs all-time: %w", op, err)
	}
	counts.PairsAllTime = pairsAllTime

	triplesAllTime, err := r.getJointBiddersCountForYearsTable(
		ctx, "partnerships.joint_bidders_3_years", bin, false, 0, common.ParticipantCountTriples)
	if err != nil {
		return nil, fmt.Errorf("%s: triples all-time: %w", op, err)
	}
	counts.TriplesAllTime = triplesAllTime

	// Yearly counts (from _years tables with year>0)
	pairsYearly, err := r.getJointBiddersCountForYearsTable(
		ctx, "partnerships.joint_bidders_2_years", bin, true, year, common.ParticipantCountPairs)
	if err != nil {
		return nil, fmt.Errorf("%s: pairs yearly: %w", op, err)
	}
	counts.PairsYearly = pairsYearly

	triplesYearly, err := r.getJointBiddersCountForYearsTable(
		ctx, "partnerships.joint_bidders_3_years", bin, true, year, common.ParticipantCountTriples)
	if err != nil {
		return nil, fmt.Errorf("%s: triples yearly: %w", op, err)
	}
	counts.TriplesYearly = triplesYearly

	return counts, nil
}

// getJointBiddersCountForYearsTable gets count from joint_bidders _years tables.
// All data (including all-time with year=0) is stored in _years tables.
// If yearly=false, counts records with year=0 (all-time aggregated records).
// If yearly=true and year=0, counts all records with year>0 (all yearly records).
// If yearly=true and year>0, counts records with that specific year.
func (r *Repository) getJointBiddersCountForYearsTable(
	ctx context.Context,
	tableName string,
	bin string,
	yearly bool,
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

	queryBuilder := squirrel.Select("COUNT(*)").
		From(tableName).
		Where(squirrel.Eq{"status": common.InReview}).
		Where(squirrel.Eq{"hidden": false}).
		Where(binConditions)

	if yearly {
		// Yearly count: either specific year or all years > 0
		if year != 0 {
			queryBuilder = queryBuilder.Where(squirrel.Eq{"year": year})
		} else {
			queryBuilder = queryBuilder.Where(squirrel.Gt{"year": 0})
		}
	} else {
		// All-time count: year = 0
		queryBuilder = queryBuilder.Where(squirrel.Eq{"year": 0})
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

// getJointBiddersCountForTable gets count from a specific joint_bidders table (DEPRECATED).
// For all-time tables (no _years suffix), year parameter is ignored.
// For yearly tables (_years suffix), year=0 means all years.
func (r *Repository) getJointBiddersCountForTable(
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

	// Only add year filter for yearly tables (they have _years suffix)
	isYearlyTable := len(tableName) > 6 && tableName[len(tableName)-6:] == "_years"
	if isYearlyTable && year != 0 {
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
