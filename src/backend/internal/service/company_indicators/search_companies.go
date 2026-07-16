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

// SearchCompanies searches for companies by BIN prefix or name and returns
// them sorted by total indicator count. If query is empty, returns top companies.
func (s *Service) SearchCompanies(
	ctx context.Context,
	req *connect.Request[pb.SearchCompaniesRequest],
) (*connect.Response[pb.SearchCompaniesResponse], error) {
	const op = "company_indicators.Service.SearchCompanies"

	query := req.Msg.GetQuery()
	// Allow empty query (returns top companies) or query with at least 2 chars
	if query != "" && len(query) < minQueryLength {
		return nil, connect.NewError(
			connect.CodeInvalidArgument,
			errors.New("query must be at least 2 characters"),
		)
	}

	// Parse pagination
	page := int32(1)
	limit := int32(defaultSearchLimit)
	if req.Msg.GetPagination() != nil {
		if req.Msg.GetPagination().GetPage() > 0 {
			page = req.Msg.GetPagination().GetPage()
		}
		if req.Msg.GetPagination().GetLimit() > 0 {
			limit = req.Msg.GetPagination().GetLimit()
		}
	}
	if limit > maxSearchLimit {
		limit = maxSearchLimit
	}
	offset := (page - 1) * limit

	// Get excluded indicators
	excludedIndicators := req.Msg.GetExcludedIndicators()

	// Search companies
	result, err := s.repo.SearchCompanies(
		ctx,
		query,
		excludedIndicators,
		int32(req.Msg.GetSortBy()),
		uint64(limit),
		uint64(offset),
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
		if !context_info.IsE2E(ctx) {
			s.cacheCompanyInfo(c)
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

	totalPages := (result.TotalCount + limit - 1) / limit
	if totalPages < 1 {
		totalPages = 1
	}

	lastUpdated, _ := s.repo.GetLastUpdatedAt(ctx)
	if !context_info.IsE2E(ctx) {
		s.cacheLastUpdated(lastUpdated)
	}

	resp := &pb.SearchCompaniesResponse{
		Companies: companies,
		Page: &pbshared.PageDescriptor{
			CurrentPage:  page,
			TotalPages:   totalPages,
			TotalCount:   result.TotalCount,
			CurrentLimit: limit,
		},
		LastUpdated: handlers.ToProtoTimestamp(lastUpdated),
	}

	return connect.NewResponse(resp), nil
}
