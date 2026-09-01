package companyindicators

import (
	"context"
	"errors"
	"fmt"

	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
)

const (
	defaultSearchLimit = 20
	maxSearchLimit     = 100
	minQueryLength     = 2
)

var ErrCompanySearchQueryTooShort = errors.New("query must be at least 2 characters")

type normalizedCompanySearch struct {
	query  string
	page   int32
	limit  int32
	offset uint64
}

// SearchCompanies searches for companies by BIN prefix or name and returns
// them sorted by total indicator count. If query is empty, returns top companies.
func (s *Service) SearchCompanies(
	ctx context.Context,
	req companyindicatorsmodel.SearchCompaniesRequest,
) (*companyindicatorsmodel.SearchCompaniesResult, error) {
	const op = "company_indicators.Service.SearchCompanies"

	normalized, err := normalizeCompanySearch(req)
	if err != nil {
		return nil, err
	}

	sortBy := req.Sort
	if sortBy != companyindicatorsmodel.CompanySearchSortRiskScore {
		sortBy = companyindicatorsmodel.CompanySearchSortTotalIndicators
	}

	result, err := s.repo.SearchCompanies(
		ctx,
		normalized.query,
		excludedCompanyIndicators(req.IncludedIndicators),
		sortBy,
		req.MinimumSignalCount,
		uint64(normalized.limit),
		normalized.offset,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: search: %w", op, err)
	}

	lastUpdated, ok := s.cachedLastUpdated()
	if !ok {
		lastUpdated, err = s.repo.GetLastUpdatedAt(ctx)
		if err != nil {
			return nil, fmt.Errorf("%s: get last updated: %w", op, err)
		}
		s.cacheLastUpdated(lastUpdated)
	}

	result.Page = normalized.page
	result.Limit = normalized.limit
	result.TotalPages = companySearchTotalPages(result.TotalCount, normalized.limit)
	result.LastUpdated = lastUpdated
	return result, nil
}

func companySearchTotalPages(totalCount, limit int32) int32 {
	totalPages := int32((int64(totalCount) + int64(limit) - 1) / int64(limit))
	if totalPages < 1 {
		return 1
	}
	return totalPages
}

func normalizeCompanySearch(req companyindicatorsmodel.SearchCompaniesRequest) (normalizedCompanySearch, error) {
	if req.Query != "" && len(req.Query) < minQueryLength {
		return normalizedCompanySearch{}, ErrCompanySearchQueryTooShort
	}

	page := int32(1)
	limit := int32(defaultSearchLimit)
	if req.Page > 0 {
		page = req.Page
	}
	if req.Limit > 0 {
		limit = req.Limit
	}
	if limit > maxSearchLimit {
		limit = maxSearchLimit
	}

	return normalizedCompanySearch{
		query:  req.Query,
		page:   page,
		limit:  limit,
		offset: uint64(int64(page-1) * int64(limit)),
	}, nil
}

func excludedCompanyIndicators(
	included []companyindicatorsmodel.IndicatorType,
) []companyindicatorsmodel.IndicatorType {
	if len(included) == 0 {
		return nil
	}
	includedSet := make(map[companyindicatorsmodel.IndicatorType]struct{}, len(included))
	for _, indicator := range included {
		includedSet[indicator] = struct{}{}
	}
	all := []companyindicatorsmodel.IndicatorType{
		companyindicatorsmodel.IndicatorContractSumIncrease,
		companyindicatorsmodel.IndicatorPartnershipIntensity,
		companyindicatorsmodel.IndicatorAcceleratedPayments,
		companyindicatorsmodel.IndicatorSuperDumping,
		companyindicatorsmodel.IndicatorMinimalDumping,
		companyindicatorsmodel.IndicatorJointBidders,
		companyindicatorsmodel.IndicatorAnomalousPrices,
		companyindicatorsmodel.IndicatorContractFragmentation,
		companyindicatorsmodel.IndicatorSeasonalYearEndSpike,
		companyindicatorsmodel.IndicatorDuplicatePlanCosts,
		companyindicatorsmodel.IndicatorUnitQuantityAnomalies,
		companyindicatorsmodel.IndicatorDirectAwardConcentration,
		companyindicatorsmodel.IndicatorRepeatedNeed,
		companyindicatorsmodel.IndicatorMultiSupplierFragmentation,
		companyindicatorsmodel.IndicatorPaymentWithoutAct,
		companyindicatorsmodel.IndicatorSharedSupplierContacts,
		companyindicatorsmodel.IndicatorAnomalousPrepayment,
	}
	excluded := make([]companyindicatorsmodel.IndicatorType, 0, len(all))
	for _, indicator := range all {
		if _, ok := includedSet[indicator]; !ok {
			excluded = append(excluded, indicator)
		}
	}
	return excluded
}
