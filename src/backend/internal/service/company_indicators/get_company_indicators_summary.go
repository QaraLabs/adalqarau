package companyindicators

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
)

type GetCompanyIndicatorsSummaryRequest struct {
	BIN  string
	Year int32
}

type GetCompanyIndicatorsSummaryResult struct {
	Company     *company.Company
	Summary     *companyindicators.IndicatorSummary
	Risk        *companyindicators.RiskSummary
	LastUpdated *time.Time
}

func (s *Service) GetCompanyIndicatorsSummary(
	ctx context.Context,
	req GetCompanyIndicatorsSummaryRequest,
) (*GetCompanyIndicatorsSummaryResult, error) {
	const op = "company_indicators.Service.GetCompanyIndicatorsSummary"

	if req.BIN == "" {
		return nil, apperror.BadRequest(nil, apperror.ReasonCompanyBINRequired)
	}
	if req.Year <= 0 {
		return nil, apperror.BadRequest(nil, apperror.ReasonReportYearRequired)
	}

	companyInfo, ok := s.cachedCompanyInfo(req.BIN)
	if !ok {
		var err error
		companyInfo, err = s.customerSupplierRepo.GetCompanyByBIN(ctx, req.BIN)
		if err != nil {
			return nil, fmt.Errorf(
				"%s: %w",
				op,
				apperror.NotFound(err, apperror.ReasonCompanyInformationFailed),
			)
		}
		s.cacheCompanyInfo(companyInfo)
	}

	summary, err := s.repo.GetCompanyIndicatorsSummary(ctx, req.BIN, req.Year)
	if err != nil {
		return nil, fmt.Errorf(
			"%s: %w",
			op,
			apperror.Internal(err, apperror.ReasonCompanySummaryFailed),
		)
	}

	riskSummary, err := s.repo.GetCompanyRiskSummary(ctx, req.BIN, req.Year)
	if err != nil {
		return nil, fmt.Errorf(
			"%s: %w",
			op,
			apperror.Internal(err, apperror.ReasonCompanyRiskIndexFailed),
		)
	}

	lastUpdated, ok := s.cachedLastUpdated()
	if !ok {
		lastUpdated, err = s.repo.GetLastUpdatedAt(ctx)
		if err != nil {
			return nil, fmt.Errorf("%s: freshness: %w", op, apperror.Internal(err, apperror.ReasonCompanySummaryFailed))
		}
		s.cacheLastUpdated(lastUpdated)
	}

	return &GetCompanyIndicatorsSummaryResult{
		Company:     companyInfo,
		Summary:     summary,
		Risk:        riskSummary,
		LastUpdated: lastUpdated,
	}, nil
}
