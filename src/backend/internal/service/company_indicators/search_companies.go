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

	// Get excluded indicators
	excludedIndicators := req.Msg.GetExcludedIndicators()

	// Search companies
	result, err := s.repo.SearchCompanies(
		ctx,
		normalized.query,
		excludedIndicators,
		int32(req.Msg.GetSortBy()),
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
				ContractSumIncrease:   c.ContractSumIncrease,
				PartnershipIntensity:  c.PartnershipIntensity,
				AcceleratedPayments:   c.AcceleratedPayments,
				SuperDumping:          c.SuperDumping,
				MinimalDumping:        c.MinimalDumping,
				JointBidders:          c.JointBidders,
				AnomalousPrices:       c.AnomalousPrices,
				ContractFragmentation: c.ContractFragmentation,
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

func companySearchTotalPages(totalCount, limit int32) int32 {
	totalPages := int32((int64(totalCount) + int64(limit) - 1) / int64(limit))
	if totalPages < 1 {
		return 1
	}
	return totalPages
}

func normalizeCompanySearch(req *pb.SearchCompaniesRequest) (normalizedCompanySearch, error) {
	query := req.GetQuery()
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
