package companyindicators

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

const (
	defaultSearchLimit = 20
	maxSearchLimit     = 100
	minQueryLength     = 2
)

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
	req *connect.Request[pb.SearchCompaniesRequest],
) (*connect.Response[pb.SearchCompaniesResponse], error) {
	const op = "company_indicators.Service.SearchCompanies"

	normalized, err := normalizeCompanySearch(req.Msg)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	excludedIndicators := excludedCompanyIndicators(req.Msg.GetIndicators())
	roles, hasRoles := context_info.GetRoles(ctx)
	isAdmin := hasRoles && roles.IsAdmin()
	if !isAdmin {
		excludedIndicators = append(excludedIndicators, adminOnlyCompanyIndicators()...)
	} else {
		accessible, accessErr := s.repo.AccessibleAdminGatedIndicators(ctx)
		if accessErr != nil {
			return nil, connect.NewError(connect.CodeInternal, accessErr)
		}
		for _, indicator := range adminOnlyCompanyIndicators() {
			if !accessible[indicator] {
				excludedIndicators = append(excludedIndicators, indicator)
			}
		}
	}
	sortBy := int32(pb.CompanySearchSort_COMPANY_SEARCH_SORT_TOTAL_INDICATORS)
	if req.Msg.GetSort().GetSortField() == "risk_score" {
		sortBy = int32(pb.CompanySearchSort_COMPANY_SEARCH_SORT_RISK_SCORE)
	}

	// Search companies
	result, err := s.repo.SearchCompanies(
		ctx,
		normalized.query,
		excludedIndicators,
		sortBy,
		req.Msg.GetMinimumSignalCount(),
		uint64(normalized.limit),
		normalized.offset,
	)
	if err != nil {
		return nil, connect.NewError(
			connect.CodeInternal,
			fmt.Errorf("%s: search: %w", op, err),
		)
	}

	// Build response
	companies := make([]*pb.CompanyWithIndicators, 0, len(result.Companies))
	for _, c := range result.Companies {
		if !isAdmin {
			c.SeasonalYearEndSpike = 0
			c.DuplicatePlanCosts = 0
			c.UnitQuantityAnomalies = 0
			c.DirectAwardConcentration = 0
			c.RepeatedNeed = 0
			c.MultiSupplierFragmentation = 0
			c.PaymentWithoutAct = 0
			c.SharedSupplierContacts = 0
			c.AnomalousPrepayment = 0
		}
		companies = append(companies, &pb.CompanyWithIndicators{
			Company: &pb.CompanyInfo{
				Bin:        c.BIN,
				Name:       c.NameRu,
				FullName:   c.FullNameRu,
				NameKk:     c.NameKk,
				FullNameKk: c.FullNameKk,
				Pid:        c.PID,
				RiskScore:  c.RiskScore,
				RiskLevel:  riskLevelToProto(c.RiskLevel),
			},
			TotalIndicatorCount: c.TotalCount,
			IndicatorCounts: &pb.IndicatorCounts{
				ContractSumIncrease:        c.ContractSumIncrease,
				PartnershipIntensity:       c.PartnershipIntensity,
				AcceleratedPayments:        c.AcceleratedPayments,
				SuperDumping:               c.SuperDumping,
				MinimalDumping:             c.MinimalDumping,
				JointBidders:               c.JointBidders,
				AnomalousPrices:            c.AnomalousPrices,
				ContractFragmentation:      c.ContractFragmentation,
				SeasonalYearEndSpike:       c.SeasonalYearEndSpike,
				DuplicatePlanCosts:         c.DuplicatePlanCosts,
				UnitQuantityAnomalies:      c.UnitQuantityAnomalies,
				DirectAwardConcentration:   c.DirectAwardConcentration,
				RepeatedNeed:               c.RepeatedNeed,
				MultiSupplierFragmentation: c.MultiSupplierFragmentation,
				PaymentWithoutAct:          c.PaymentWithoutAct,
				SharedSupplierContacts:     c.SharedSupplierContacts,
				AnomalousPrepayment:        c.AnomalousPrepayment,
			},
		})
	}

	totalPages := companySearchTotalPages(result.TotalCount, normalized.limit)

	lastUpdated, ok := s.cachedLastUpdated()
	if context_info.IsE2E(ctx) || !ok {
		lastUpdated, _ = s.repo.GetLastUpdatedAt(ctx)
		if !context_info.IsE2E(ctx) {
			s.cacheLastUpdated(lastUpdated)
		}
	}

	resp := &pb.SearchCompaniesResponse{
		Companies: companies,
		Page: &pbshared.PageDescriptor{
			CurrentPage:  normalized.page,
			TotalPages:   totalPages,
			TotalCount:   result.TotalCount,
			CurrentLimit: normalized.limit,
		},
		LastUpdated: handlers.ToProtoTimestamp(lastUpdated),
	}

	return connect.NewResponse(resp), nil
}

func adminOnlyCompanyIndicators() []pbshared.SortIndicator {
	return []pbshared.SortIndicator{
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
		pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION,
		pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED,
		pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION,
		pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT,
		pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS,
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT,
	}
}

func companySearchTotalPages(totalCount, limit int32) int32 {
	totalPages := int32((int64(totalCount) + int64(limit) - 1) / int64(limit))
	if totalPages < 1 {
		return 1
	}
	return totalPages
}

func normalizeCompanySearch(req *pb.SearchCompaniesRequest) (normalizedCompanySearch, error) {
	query := req.GetCommonFilters().GetSearch().GetCustomer()
	if query == "" {
		query = req.GetCommonFilters().GetSearch().GetCustomerBin()
	}
	if query != "" && len(query) < minQueryLength {
		return normalizedCompanySearch{}, errors.New("query must be at least 2 characters")
	}

	page := int32(1)
	limit := int32(defaultSearchLimit)
	if pagination := req.GetPagination(); pagination != nil {
		if pagination.GetPage() > 0 {
			page = pagination.GetPage()
		}
		if pagination.GetLimit() > 0 {
			limit = pagination.GetLimit()
		}
	}
	if limit > maxSearchLimit {
		limit = maxSearchLimit
	}

	offset := uint64(int64(page-1) * int64(limit))
	return normalizedCompanySearch{
		query:  query,
		page:   page,
		limit:  limit,
		offset: offset,
	}, nil
}

func excludedCompanyIndicators(included []pbshared.SortIndicator) []pbshared.SortIndicator {
	if len(included) == 0 {
		return nil
	}
	includedSet := make(map[pbshared.SortIndicator]struct{}, len(included))
	for _, indicator := range included {
		includedSet[indicator] = struct{}{}
	}
	all := []pbshared.SortIndicator{
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
		pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
		pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
		pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
		pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION,
		pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED,
		pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION,
		pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT,
		pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS,
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT,
	}
	excluded := make([]pbshared.SortIndicator, 0, len(all))
	for _, indicator := range all {
		if _, ok := includedSet[indicator]; !ok {
			excluded = append(excluded, indicator)
		}
	}
	return excluded
}
