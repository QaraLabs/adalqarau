package companyindicators

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
)

// SearchCompanies searches for companies by BIN prefix or name (fuzzy search)
// and returns them sorted by indicator count. If query is empty, returns top companies.
// Uses pre-computed cache table analytics_company_indicator_counts for fast lookups.
func (r *Repository) SearchCompanies(
	ctx context.Context,
	query string,
	excludedIndicators []company_indicators.IndicatorType,
	sortBy company_indicators.CompanySearchSort,
	minimumSignalCount int32,
	limit, offset uint64,
) (*company_indicators.SearchCompaniesResult, error) {
	const op = "company_indicators.Repository.SearchCompanies"

	exclusions := buildCompanyIndicatorExclusions(excludedIndicators)
	limitCount := int64(limit)
	offsetCount := int64(offset)

	switch {
	case query == "":
		result, err := r.searchTopCompanies(ctx, exclusions, sortBy, minimumSignalCount, limitCount, offsetCount)
		if err != nil {
			return nil, fmt.Errorf("%s: top companies: %w", op, err)
		}
		return result, nil
	case isNumericQuery(query) && len(query) == 12:
		rows, err := r.searchQueries(ctx).SearchCompaniesByExactBin(
			ctx,
			db.SearchCompaniesByExactBinParams{
				RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
				HighRiskThreshold:                 companyRiskHighThreshold,
				HighRiskLabel:                     riskLevelHigh,
				MediumRiskThreshold:               companyRiskMediumThreshold,
				MediumRiskLabel:                   riskLevelMedium,
				LowRiskLabel:                      riskLevelLow,
				MinimumSignalCount:                minimumSignalCount,
				OffsetCount:                       offsetCount,
				LimitCount:                        limitCount,
				ExcludeContractSumIncrease:        exclusions.excludeContractSumIncrease,
				ExcludePartnershipIntensity:       exclusions.excludePartnershipIntensity,
				ExcludeAcceleratedPayments:        exclusions.excludeAcceleratedPayments,
				ExcludeSuperDumping:               exclusions.excludeSuperDumping,
				ExcludeMinimalDumping:             exclusions.excludeMinimalDumping,
				ExcludeJointBidders:               exclusions.excludeJointBidders,
				ExcludeAnomalousPrices:            exclusions.excludeAnomalousPrices,
				ExcludeContractFragmentation:      exclusions.excludeContractFragmentation,
				ExcludeSeasonalYearEndSpike:       exclusions.excludeSeasonalYearEndSpike,
				ExcludeDuplicatePlanCosts:         exclusions.excludeDuplicatePlanCosts,
				ExcludeUnitQuantityAnomalies:      exclusions.excludeUnitQuantityAnomalies,
				ExcludeDirectAwardConcentration:   exclusions.excludeDirectAwardConcentration,
				ExcludeRepeatedNeed:               exclusions.excludeRepeatedNeed,
				ExcludeMultiSupplierFragmentation: exclusions.excludeMultiSupplierFragmentation,
				ExcludePaymentWithoutAct:          exclusions.excludePaymentWithoutAct,
				ExcludeSharedSupplierContacts:     exclusions.excludeSharedSupplierContacts,
				ExcludeAnomalousPrepayment:        exclusions.excludeAnomalousPrepayment,
				Bin:                               query,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("%s: exact bin: %w", op, err)
		}
		return searchExactBinRowsToResult(rows), nil
	case isNumericQuery(query):
		rows, err := r.searchQueries(ctx).SearchCompaniesByBinPrefix(
			ctx,
			db.SearchCompaniesByBinPrefixParams{
				RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
				HighRiskThreshold:                 companyRiskHighThreshold,
				HighRiskLabel:                     riskLevelHigh,
				MediumRiskThreshold:               companyRiskMediumThreshold,
				MediumRiskLabel:                   riskLevelMedium,
				LowRiskLabel:                      riskLevelLow,
				MinimumSignalCount:                minimumSignalCount,
				SortBy:                            int32(sortBy),
				OffsetCount:                       offsetCount,
				LimitCount:                        limitCount,
				ExcludeContractSumIncrease:        exclusions.excludeContractSumIncrease,
				ExcludePartnershipIntensity:       exclusions.excludePartnershipIntensity,
				ExcludeAcceleratedPayments:        exclusions.excludeAcceleratedPayments,
				ExcludeSuperDumping:               exclusions.excludeSuperDumping,
				ExcludeMinimalDumping:             exclusions.excludeMinimalDumping,
				ExcludeJointBidders:               exclusions.excludeJointBidders,
				ExcludeAnomalousPrices:            exclusions.excludeAnomalousPrices,
				ExcludeContractFragmentation:      exclusions.excludeContractFragmentation,
				ExcludeSeasonalYearEndSpike:       exclusions.excludeSeasonalYearEndSpike,
				ExcludeDuplicatePlanCosts:         exclusions.excludeDuplicatePlanCosts,
				ExcludeUnitQuantityAnomalies:      exclusions.excludeUnitQuantityAnomalies,
				ExcludeDirectAwardConcentration:   exclusions.excludeDirectAwardConcentration,
				ExcludeRepeatedNeed:               exclusions.excludeRepeatedNeed,
				ExcludeMultiSupplierFragmentation: exclusions.excludeMultiSupplierFragmentation,
				ExcludePaymentWithoutAct:          exclusions.excludePaymentWithoutAct,
				ExcludeSharedSupplierContacts:     exclusions.excludeSharedSupplierContacts,
				ExcludeAnomalousPrepayment:        exclusions.excludeAnomalousPrepayment,
				BinPrefix:                         escapeLikePrefix(query),
			},
		)
		if err != nil {
			return nil, fmt.Errorf("%s: bin prefix: %w", op, err)
		}
		return searchBinPrefixRowsToResult(rows), nil
	default:
		rows, err := r.searchQueries(ctx).SearchCompaniesByName(
			ctx,
			db.SearchCompaniesByNameParams{
				RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
				HighRiskThreshold:                 companyRiskHighThreshold,
				HighRiskLabel:                     riskLevelHigh,
				MediumRiskThreshold:               companyRiskMediumThreshold,
				MediumRiskLabel:                   riskLevelMedium,
				LowRiskLabel:                      riskLevelLow,
				MinimumSignalCount:                minimumSignalCount,
				SortBy:                            int32(sortBy),
				OffsetCount:                       offsetCount,
				LimitCount:                        limitCount,
				ExcludeContractSumIncrease:        exclusions.excludeContractSumIncrease,
				ExcludePartnershipIntensity:       exclusions.excludePartnershipIntensity,
				ExcludeAcceleratedPayments:        exclusions.excludeAcceleratedPayments,
				ExcludeSuperDumping:               exclusions.excludeSuperDumping,
				ExcludeMinimalDumping:             exclusions.excludeMinimalDumping,
				ExcludeJointBidders:               exclusions.excludeJointBidders,
				ExcludeAnomalousPrices:            exclusions.excludeAnomalousPrices,
				ExcludeContractFragmentation:      exclusions.excludeContractFragmentation,
				ExcludeSeasonalYearEndSpike:       exclusions.excludeSeasonalYearEndSpike,
				ExcludeDuplicatePlanCosts:         exclusions.excludeDuplicatePlanCosts,
				ExcludeUnitQuantityAnomalies:      exclusions.excludeUnitQuantityAnomalies,
				ExcludeDirectAwardConcentration:   exclusions.excludeDirectAwardConcentration,
				ExcludeRepeatedNeed:               exclusions.excludeRepeatedNeed,
				ExcludeMultiSupplierFragmentation: exclusions.excludeMultiSupplierFragmentation,
				ExcludePaymentWithoutAct:          exclusions.excludePaymentWithoutAct,
				ExcludeSharedSupplierContacts:     exclusions.excludeSharedSupplierContacts,
				ExcludeAnomalousPrepayment:        exclusions.excludeAnomalousPrepayment,
				Query:                             query,
				LikeQuery:                         escapeLikeContains(query),
				UseLiteralMatch:                   hasLikeMetacharacters(query),
			},
		)
		if err != nil {
			return nil, fmt.Errorf("%s: name: %w", op, err)
		}
		return searchNameRowsToResult(rows), nil
	}
}

// isNumericQuery checks if the query consists only of digits (BIN search).
func isNumericQuery(query string) bool {
	for _, character := range query {
		if !unicode.IsDigit(character) {
			return false
		}
	}
	return len(query) > 0
}

func (r *Repository) searchTopCompanies(
	ctx context.Context,
	exclusions companyIndicatorExclusions,
	sortBy company_indicators.CompanySearchSort,
	minimumSignalCount int32,
	limitCount, offsetCount int64,
) (*company_indicators.SearchCompaniesResult, error) {
	if sortBy != company_indicators.CompanySearchSortRiskScore && exclusions == (companyIndicatorExclusions{}) {
		rows, err := r.searchQueries(ctx).ListTopCompaniesByCountNoExclusions(
			ctx,
			db.ListTopCompaniesByCountNoExclusionsParams{
				RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
				HighRiskThreshold:   companyRiskHighThreshold,
				HighRiskLabel:       riskLevelHigh,
				MediumRiskThreshold: companyRiskMediumThreshold,
				MediumRiskLabel:     riskLevelMedium,
				LowRiskLabel:        riskLevelLow,
				MinimumSignalCount:  minimumSignalCount,
				OffsetCount:         offsetCount,
				LimitCount:          limitCount,
			},
		)
		if err != nil {
			return nil, err
		}
		return topCountNoExclusionsRowsToResult(rows), nil
	}

	if sortBy != company_indicators.CompanySearchSortRiskScore && exclusions == (companyIndicatorExclusions{excludeContractSumIncrease: true}) {
		rows, err := r.searchQueries(ctx).ListTopCompaniesByCountWithoutContractSumIncrease(
			ctx,
			db.ListTopCompaniesByCountWithoutContractSumIncreaseParams{
				RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
				HighRiskThreshold:   companyRiskHighThreshold,
				HighRiskLabel:       riskLevelHigh,
				MediumRiskThreshold: companyRiskMediumThreshold,
				MediumRiskLabel:     riskLevelMedium,
				LowRiskLabel:        riskLevelLow,
				MinimumSignalCount:  minimumSignalCount,
				OffsetCount:         offsetCount,
				LimitCount:          limitCount,
			},
		)
		if err != nil {
			return nil, err
		}
		return topCountWithoutContractSumIncreaseRowsToResult(rows), nil
	}

	if sortBy == company_indicators.CompanySearchSortRiskScore {
		rows, err := r.searchQueries(ctx).ListTopCompaniesByRisk(
			ctx,
			db.ListTopCompaniesByRiskParams{
				RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
				HighRiskThreshold:                 companyRiskHighThreshold,
				HighRiskLabel:                     riskLevelHigh,
				MediumRiskThreshold:               companyRiskMediumThreshold,
				MediumRiskLabel:                   riskLevelMedium,
				LowRiskLabel:                      riskLevelLow,
				MinimumSignalCount:                minimumSignalCount,
				ExcludeContractSumIncrease:        exclusions.excludeContractSumIncrease,
				ExcludePartnershipIntensity:       exclusions.excludePartnershipIntensity,
				ExcludeAcceleratedPayments:        exclusions.excludeAcceleratedPayments,
				ExcludeSuperDumping:               exclusions.excludeSuperDumping,
				ExcludeMinimalDumping:             exclusions.excludeMinimalDumping,
				ExcludeJointBidders:               exclusions.excludeJointBidders,
				ExcludeAnomalousPrices:            exclusions.excludeAnomalousPrices,
				ExcludeContractFragmentation:      exclusions.excludeContractFragmentation,
				ExcludeSeasonalYearEndSpike:       exclusions.excludeSeasonalYearEndSpike,
				ExcludeDuplicatePlanCosts:         exclusions.excludeDuplicatePlanCosts,
				ExcludeUnitQuantityAnomalies:      exclusions.excludeUnitQuantityAnomalies,
				ExcludeDirectAwardConcentration:   exclusions.excludeDirectAwardConcentration,
				ExcludeRepeatedNeed:               exclusions.excludeRepeatedNeed,
				ExcludeMultiSupplierFragmentation: exclusions.excludeMultiSupplierFragmentation,
				ExcludePaymentWithoutAct:          exclusions.excludePaymentWithoutAct,
				ExcludeSharedSupplierContacts:     exclusions.excludeSharedSupplierContacts,
				ExcludeAnomalousPrepayment:        exclusions.excludeAnomalousPrepayment,
				OffsetCount:                       offsetCount,
				LimitCount:                        limitCount,
			},
		)
		if err != nil {
			return nil, err
		}
		return topRiskRowsToResult(rows), nil
	}

	rows, err := r.searchQueries(ctx).ListTopCompaniesByCount(
		ctx,
		db.ListTopCompaniesByCountParams{
			RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
			HighRiskThreshold:                 companyRiskHighThreshold,
			HighRiskLabel:                     riskLevelHigh,
			MediumRiskThreshold:               companyRiskMediumThreshold,
			MediumRiskLabel:                   riskLevelMedium,
			LowRiskLabel:                      riskLevelLow,
			MinimumSignalCount:                minimumSignalCount,
			ExcludeContractSumIncrease:        exclusions.excludeContractSumIncrease,
			ExcludePartnershipIntensity:       exclusions.excludePartnershipIntensity,
			ExcludeAcceleratedPayments:        exclusions.excludeAcceleratedPayments,
			ExcludeSuperDumping:               exclusions.excludeSuperDumping,
			ExcludeMinimalDumping:             exclusions.excludeMinimalDumping,
			ExcludeJointBidders:               exclusions.excludeJointBidders,
			ExcludeAnomalousPrices:            exclusions.excludeAnomalousPrices,
			ExcludeContractFragmentation:      exclusions.excludeContractFragmentation,
			ExcludeSeasonalYearEndSpike:       exclusions.excludeSeasonalYearEndSpike,
			ExcludeDuplicatePlanCosts:         exclusions.excludeDuplicatePlanCosts,
			ExcludeUnitQuantityAnomalies:      exclusions.excludeUnitQuantityAnomalies,
			ExcludeDirectAwardConcentration:   exclusions.excludeDirectAwardConcentration,
			ExcludeRepeatedNeed:               exclusions.excludeRepeatedNeed,
			ExcludeMultiSupplierFragmentation: exclusions.excludeMultiSupplierFragmentation,
			ExcludePaymentWithoutAct:          exclusions.excludePaymentWithoutAct,
			ExcludeSharedSupplierContacts:     exclusions.excludeSharedSupplierContacts,
			ExcludeAnomalousPrepayment:        exclusions.excludeAnomalousPrepayment,
			OffsetCount:                       offsetCount,
			LimitCount:                        limitCount,
		},
	)
	if err != nil {
		return nil, err
	}
	return topCountRowsToResult(rows), nil
}

type companyIndicatorExclusions struct {
	excludeContractSumIncrease        bool
	excludePartnershipIntensity       bool
	excludeAcceleratedPayments        bool
	excludeSuperDumping               bool
	excludeMinimalDumping             bool
	excludeJointBidders               bool
	excludeAnomalousPrices            bool
	excludeContractFragmentation      bool
	excludeSeasonalYearEndSpike       bool
	excludeDuplicatePlanCosts         bool
	excludeUnitQuantityAnomalies      bool
	excludeDirectAwardConcentration   bool
	excludeRepeatedNeed               bool
	excludeMultiSupplierFragmentation bool
	excludePaymentWithoutAct          bool
	excludeSharedSupplierContacts     bool
	excludeAnomalousPrepayment        bool
}

func buildCompanyIndicatorExclusions(
	excludedIndicators []company_indicators.IndicatorType,
) companyIndicatorExclusions {
	exclusions := companyIndicatorExclusions{}
	for _, indicator := range excludedIndicators {
		switch indicator {
		case company_indicators.IndicatorContractSumIncrease:
			exclusions.excludeContractSumIncrease = true
		case company_indicators.IndicatorPartnershipIntensity:
			exclusions.excludePartnershipIntensity = true
		case company_indicators.IndicatorAcceleratedPayments:
			exclusions.excludeAcceleratedPayments = true
		case company_indicators.IndicatorSuperDumping:
			exclusions.excludeSuperDumping = true
		case company_indicators.IndicatorMinimalDumping:
			exclusions.excludeMinimalDumping = true
		case company_indicators.IndicatorJointBidders:
			exclusions.excludeJointBidders = true
		case company_indicators.IndicatorAnomalousPrices:
			exclusions.excludeAnomalousPrices = true
		case company_indicators.IndicatorContractFragmentation:
			exclusions.excludeContractFragmentation = true
		case company_indicators.IndicatorSeasonalYearEndSpike:
			exclusions.excludeSeasonalYearEndSpike = true
		case company_indicators.IndicatorDuplicatePlanCosts:
			exclusions.excludeDuplicatePlanCosts = true
		case company_indicators.IndicatorUnitQuantityAnomalies:
			exclusions.excludeUnitQuantityAnomalies = true
		case company_indicators.IndicatorDirectAwardConcentration:
			exclusions.excludeDirectAwardConcentration = true
		case company_indicators.IndicatorRepeatedNeed:
			exclusions.excludeRepeatedNeed = true
		case company_indicators.IndicatorMultiSupplierFragmentation:
			exclusions.excludeMultiSupplierFragmentation = true
		case company_indicators.IndicatorPaymentWithoutAct:
			exclusions.excludePaymentWithoutAct = true
		case company_indicators.IndicatorSharedSupplierContacts:
			exclusions.excludeSharedSupplierContacts = true
		case company_indicators.IndicatorAnomalousPrepayment:
			exclusions.excludeAnomalousPrepayment = true
		case company_indicators.IndicatorUnspecified, company_indicators.IndicatorAll:
		}
	}
	return exclusions
}

func escapeLikePrefix(query string) string {
	return escapeLike(query) + "%"
}

func escapeLikeContains(query string) string {
	return "%" + escapeLike(query) + "%"
}

func escapeLike(query string) string {
	escaped := strings.ReplaceAll(query, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, "%", `\%`)
	escaped = strings.ReplaceAll(escaped, "_", `\_`)
	return escaped
}

func hasLikeMetacharacters(query string) bool {
	return strings.ContainsAny(query, `%_\`)
}

func searchExactBinRowsToResult(rows []db.SearchCompaniesByExactBinRow) *company_indicators.SearchCompaniesResult {
	companies := make([]company_indicators.CompanyWithIndicatorCounts, 0, len(rows))
	var totalCount int32
	for _, row := range rows {
		totalCount = row.ResultCount
		if row.HasRow {
			companies = append(companies, companyFromSearchExactBinRow(row))
		}
	}
	return &company_indicators.SearchCompaniesResult{Companies: companies, TotalCount: totalCount}
}

func searchBinPrefixRowsToResult(rows []db.SearchCompaniesByBinPrefixRow) *company_indicators.SearchCompaniesResult {
	companies := make([]company_indicators.CompanyWithIndicatorCounts, 0, len(rows))
	var totalCount int32
	for _, row := range rows {
		totalCount = row.ResultCount
		if row.HasRow {
			companies = append(companies, companyFromSearchBinPrefixRow(row))
		}
	}
	return &company_indicators.SearchCompaniesResult{Companies: companies, TotalCount: totalCount}
}

func searchNameRowsToResult(rows []db.SearchCompaniesByNameRow) *company_indicators.SearchCompaniesResult {
	companies := make([]company_indicators.CompanyWithIndicatorCounts, 0, len(rows))
	var totalCount int32
	for _, row := range rows {
		totalCount = row.ResultCount
		if row.HasRow {
			companies = append(companies, companyFromSearchNameRow(row))
		}
	}
	return &company_indicators.SearchCompaniesResult{Companies: companies, TotalCount: totalCount}
}

func topCountNoExclusionsRowsToResult(
	rows []db.ListTopCompaniesByCountNoExclusionsRow,
) *company_indicators.SearchCompaniesResult {
	companies := make([]company_indicators.CompanyWithIndicatorCounts, 0, len(rows))
	var totalCount int32
	for _, row := range rows {
		totalCount = row.ResultCount
		if row.HasRow {
			companies = append(companies, companyFromTopCountNoExclusionsRow(row))
		}
	}
	return &company_indicators.SearchCompaniesResult{Companies: companies, TotalCount: totalCount}
}

func topCountWithoutContractSumIncreaseRowsToResult(
	rows []db.ListTopCompaniesByCountWithoutContractSumIncreaseRow,
) *company_indicators.SearchCompaniesResult {
	companies := make([]company_indicators.CompanyWithIndicatorCounts, 0, len(rows))
	var totalCount int32
	for _, row := range rows {
		totalCount = row.ResultCount
		if row.HasRow {
			companies = append(companies, companyFromTopCountWithoutContractSumIncreaseRow(row))
		}
	}
	return &company_indicators.SearchCompaniesResult{Companies: companies, TotalCount: totalCount}
}

func topCountRowsToResult(rows []db.ListTopCompaniesByCountRow) *company_indicators.SearchCompaniesResult {
	companies := make([]company_indicators.CompanyWithIndicatorCounts, 0, len(rows))
	var totalCount int32
	for _, row := range rows {
		totalCount = row.ResultCount
		if row.HasRow {
			companies = append(companies, companyFromTopCountRow(row))
		}
	}
	return &company_indicators.SearchCompaniesResult{Companies: companies, TotalCount: totalCount}
}

func topRiskRowsToResult(rows []db.ListTopCompaniesByRiskRow) *company_indicators.SearchCompaniesResult {
	companies := make([]company_indicators.CompanyWithIndicatorCounts, 0, len(rows))
	var totalCount int32
	for _, row := range rows {
		totalCount = row.ResultCount
		if row.HasRow {
			companies = append(companies, companyFromTopRiskRow(row))
		}
	}
	return &company_indicators.SearchCompaniesResult{Companies: companies, TotalCount: totalCount}
}

func companyFromSearchExactBinRow(
	row db.SearchCompaniesByExactBinRow,
) company_indicators.CompanyWithIndicatorCounts {
	return company_indicators.CompanyWithIndicatorCounts{
		BIN:                        row.Bin,
		NameRu:                     row.NameRu,
		FullNameRu:                 row.FullNameRu,
		NameKk:                     row.NameKk,
		FullNameKk:                 row.FullNameKk,
		PID:                        row.Pid,
		RiskScore:                  row.RiskScore,
		RiskLevel:                  row.RiskLevel,
		ContractSumIncrease:        row.ContractSumIncrease,
		PartnershipIntensity:       row.PartnershipIntensity,
		AcceleratedPayments:        row.AcceleratedPayments,
		SuperDumping:               row.SuperDumping,
		MinimalDumping:             row.MinimalDumping,
		JointBidders:               row.JointBidders,
		AnomalousPrices:            row.AnomalousPrices,
		ContractFragmentation:      row.ContractFragmentation,
		SeasonalYearEndSpike:       row.SeasonalYearEndSpike,
		DuplicatePlanCosts:         row.DuplicatePlanCosts,
		UnitQuantityAnomalies:      row.UnitQuantityAnomalies,
		DirectAwardConcentration:   row.DirectAwardConcentration,
		RepeatedNeed:               row.RepeatedNeed,
		MultiSupplierFragmentation: row.MultiSupplierFragmentation,
		PaymentWithoutAct:          row.PaymentWithoutAct,
		SharedSupplierContacts:     row.SharedSupplierContacts,
		AnomalousPrepayment:        row.AnomalousPrepayment,
		TotalCount:                 row.TotalCount,
	}
}

func companyFromSearchBinPrefixRow(
	row db.SearchCompaniesByBinPrefixRow,
) company_indicators.CompanyWithIndicatorCounts {
	return company_indicators.CompanyWithIndicatorCounts{
		BIN:                        row.Bin,
		NameRu:                     row.NameRu,
		FullNameRu:                 row.FullNameRu,
		NameKk:                     row.NameKk,
		FullNameKk:                 row.FullNameKk,
		PID:                        row.Pid,
		RiskScore:                  row.RiskScore,
		RiskLevel:                  row.RiskLevel,
		ContractSumIncrease:        row.ContractSumIncrease,
		PartnershipIntensity:       row.PartnershipIntensity,
		AcceleratedPayments:        row.AcceleratedPayments,
		SuperDumping:               row.SuperDumping,
		MinimalDumping:             row.MinimalDumping,
		JointBidders:               row.JointBidders,
		AnomalousPrices:            row.AnomalousPrices,
		ContractFragmentation:      row.ContractFragmentation,
		SeasonalYearEndSpike:       row.SeasonalYearEndSpike,
		DuplicatePlanCosts:         row.DuplicatePlanCosts,
		UnitQuantityAnomalies:      row.UnitQuantityAnomalies,
		DirectAwardConcentration:   row.DirectAwardConcentration,
		RepeatedNeed:               row.RepeatedNeed,
		MultiSupplierFragmentation: row.MultiSupplierFragmentation,
		PaymentWithoutAct:          row.PaymentWithoutAct,
		SharedSupplierContacts:     row.SharedSupplierContacts,
		AnomalousPrepayment:        row.AnomalousPrepayment,
		TotalCount:                 row.TotalCount,
	}
}

func companyFromSearchNameRow(
	row db.SearchCompaniesByNameRow,
) company_indicators.CompanyWithIndicatorCounts {
	return company_indicators.CompanyWithIndicatorCounts{
		BIN:                        row.Bin,
		NameRu:                     row.NameRu,
		FullNameRu:                 row.FullNameRu,
		NameKk:                     row.NameKk,
		FullNameKk:                 row.FullNameKk,
		PID:                        row.Pid,
		RiskScore:                  row.RiskScore,
		RiskLevel:                  row.RiskLevel,
		ContractSumIncrease:        row.ContractSumIncrease,
		PartnershipIntensity:       row.PartnershipIntensity,
		AcceleratedPayments:        row.AcceleratedPayments,
		SuperDumping:               row.SuperDumping,
		MinimalDumping:             row.MinimalDumping,
		JointBidders:               row.JointBidders,
		AnomalousPrices:            row.AnomalousPrices,
		ContractFragmentation:      row.ContractFragmentation,
		SeasonalYearEndSpike:       row.SeasonalYearEndSpike,
		DuplicatePlanCosts:         row.DuplicatePlanCosts,
		UnitQuantityAnomalies:      row.UnitQuantityAnomalies,
		DirectAwardConcentration:   row.DirectAwardConcentration,
		RepeatedNeed:               row.RepeatedNeed,
		MultiSupplierFragmentation: row.MultiSupplierFragmentation,
		PaymentWithoutAct:          row.PaymentWithoutAct,
		SharedSupplierContacts:     row.SharedSupplierContacts,
		AnomalousPrepayment:        row.AnomalousPrepayment,
		TotalCount:                 row.TotalCount,
	}
}

func companyFromTopCountNoExclusionsRow(
	row db.ListTopCompaniesByCountNoExclusionsRow,
) company_indicators.CompanyWithIndicatorCounts {
	return company_indicators.CompanyWithIndicatorCounts{
		BIN:                        row.Bin,
		NameRu:                     row.NameRu,
		FullNameRu:                 row.FullNameRu,
		NameKk:                     row.NameKk,
		FullNameKk:                 row.FullNameKk,
		PID:                        row.Pid,
		RiskScore:                  row.RiskScore,
		RiskLevel:                  row.RiskLevel,
		ContractSumIncrease:        row.ContractSumIncrease,
		PartnershipIntensity:       row.PartnershipIntensity,
		AcceleratedPayments:        row.AcceleratedPayments,
		SuperDumping:               row.SuperDumping,
		MinimalDumping:             row.MinimalDumping,
		JointBidders:               row.JointBidders,
		AnomalousPrices:            row.AnomalousPrices,
		ContractFragmentation:      row.ContractFragmentation,
		SeasonalYearEndSpike:       row.SeasonalYearEndSpike,
		DuplicatePlanCosts:         row.DuplicatePlanCosts,
		UnitQuantityAnomalies:      row.UnitQuantityAnomalies,
		DirectAwardConcentration:   row.DirectAwardConcentration,
		RepeatedNeed:               row.RepeatedNeed,
		MultiSupplierFragmentation: row.MultiSupplierFragmentation,
		PaymentWithoutAct:          row.PaymentWithoutAct,
		SharedSupplierContacts:     row.SharedSupplierContacts,
		AnomalousPrepayment:        row.AnomalousPrepayment,
		TotalCount:                 row.TotalCount,
	}
}

func companyFromTopCountWithoutContractSumIncreaseRow(
	row db.ListTopCompaniesByCountWithoutContractSumIncreaseRow,
) company_indicators.CompanyWithIndicatorCounts {
	return company_indicators.CompanyWithIndicatorCounts{
		BIN:                        row.Bin,
		NameRu:                     row.NameRu,
		FullNameRu:                 row.FullNameRu,
		NameKk:                     row.NameKk,
		FullNameKk:                 row.FullNameKk,
		PID:                        row.Pid,
		RiskScore:                  row.RiskScore,
		RiskLevel:                  row.RiskLevel,
		ContractSumIncrease:        row.ContractSumIncrease,
		PartnershipIntensity:       row.PartnershipIntensity,
		AcceleratedPayments:        row.AcceleratedPayments,
		SuperDumping:               row.SuperDumping,
		MinimalDumping:             row.MinimalDumping,
		JointBidders:               row.JointBidders,
		AnomalousPrices:            row.AnomalousPrices,
		ContractFragmentation:      row.ContractFragmentation,
		SeasonalYearEndSpike:       row.SeasonalYearEndSpike,
		DuplicatePlanCosts:         row.DuplicatePlanCosts,
		UnitQuantityAnomalies:      row.UnitQuantityAnomalies,
		DirectAwardConcentration:   row.DirectAwardConcentration,
		RepeatedNeed:               row.RepeatedNeed,
		MultiSupplierFragmentation: row.MultiSupplierFragmentation,
		PaymentWithoutAct:          row.PaymentWithoutAct,
		SharedSupplierContacts:     row.SharedSupplierContacts,
		AnomalousPrepayment:        row.AnomalousPrepayment,
		TotalCount:                 row.TotalCount,
	}
}

func companyFromTopCountRow(
	row db.ListTopCompaniesByCountRow,
) company_indicators.CompanyWithIndicatorCounts {
	return company_indicators.CompanyWithIndicatorCounts{
		BIN:                        row.Bin,
		NameRu:                     row.NameRu,
		FullNameRu:                 row.FullNameRu,
		NameKk:                     row.NameKk,
		FullNameKk:                 row.FullNameKk,
		PID:                        row.Pid,
		RiskScore:                  row.RiskScore,
		RiskLevel:                  row.RiskLevel,
		ContractSumIncrease:        row.ContractSumIncrease,
		PartnershipIntensity:       row.PartnershipIntensity,
		AcceleratedPayments:        row.AcceleratedPayments,
		SuperDumping:               row.SuperDumping,
		MinimalDumping:             row.MinimalDumping,
		JointBidders:               row.JointBidders,
		AnomalousPrices:            row.AnomalousPrices,
		ContractFragmentation:      row.ContractFragmentation,
		SeasonalYearEndSpike:       row.SeasonalYearEndSpike,
		DuplicatePlanCosts:         row.DuplicatePlanCosts,
		UnitQuantityAnomalies:      row.UnitQuantityAnomalies,
		DirectAwardConcentration:   row.DirectAwardConcentration,
		RepeatedNeed:               row.RepeatedNeed,
		MultiSupplierFragmentation: row.MultiSupplierFragmentation,
		PaymentWithoutAct:          row.PaymentWithoutAct,
		SharedSupplierContacts:     row.SharedSupplierContacts,
		AnomalousPrepayment:        row.AnomalousPrepayment,
		TotalCount:                 row.TotalCount,
	}
}

func companyFromTopRiskRow(
	row db.ListTopCompaniesByRiskRow,
) company_indicators.CompanyWithIndicatorCounts {
	return company_indicators.CompanyWithIndicatorCounts{
		BIN:                        row.Bin,
		NameRu:                     row.NameRu,
		FullNameRu:                 row.FullNameRu,
		NameKk:                     row.NameKk,
		FullNameKk:                 row.FullNameKk,
		PID:                        row.Pid,
		RiskScore:                  row.RiskScore,
		RiskLevel:                  row.RiskLevel,
		ContractSumIncrease:        row.ContractSumIncrease,
		PartnershipIntensity:       row.PartnershipIntensity,
		AcceleratedPayments:        row.AcceleratedPayments,
		SuperDumping:               row.SuperDumping,
		MinimalDumping:             row.MinimalDumping,
		JointBidders:               row.JointBidders,
		AnomalousPrices:            row.AnomalousPrices,
		ContractFragmentation:      row.ContractFragmentation,
		SeasonalYearEndSpike:       row.SeasonalYearEndSpike,
		DuplicatePlanCosts:         row.DuplicatePlanCosts,
		UnitQuantityAnomalies:      row.UnitQuantityAnomalies,
		DirectAwardConcentration:   row.DirectAwardConcentration,
		RepeatedNeed:               row.RepeatedNeed,
		MultiSupplierFragmentation: row.MultiSupplierFragmentation,
		PaymentWithoutAct:          row.PaymentWithoutAct,
		SharedSupplierContacts:     row.SharedSupplierContacts,
		AnomalousPrepayment:        row.AnomalousPrepayment,
		TotalCount:                 row.TotalCount,
	}
}
