package companyindicators

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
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
		return nil, human_error.BadRequest(nil, "БИН компании не может быть пустым")
	}
	if req.Year <= 0 {
		return nil, human_error.BadRequest(nil, "Необходимо указать год")
	}

	companyInfo, ok := s.cachedCompanyInfo(req.BIN)
	if !ok {
		var err error
		companyInfo, err = s.customerSupplierRepo.GetCompanyByBIN(ctx, req.BIN)
		if err != nil {
			return nil, fmt.Errorf(
				"%s: %w",
				op,
				human_error.NotFound(err, "Не удалось получить информацию о компании"),
			)
		}
		s.cacheCompanyInfo(companyInfo)
	}

	summary, err := s.repo.GetCompanyIndicatorsSummary(ctx, req.BIN, req.Year)
	if err != nil {
		return nil, fmt.Errorf(
			"%s: %w",
			op,
			human_error.Internal(err, "Не удалось получить сводку по компании"),
		)
	}

	riskSummary, err := s.repo.GetCompanyRiskSummary(ctx, req.BIN, req.Year)
	if err != nil {
		return nil, fmt.Errorf(
			"%s: %w",
			op,
			human_error.Internal(err, "Не удалось получить индекс риска компании"),
		)
	}

	lastUpdated, ok := s.cachedLastUpdated()
	if !ok {
		lastUpdated, _ = s.repo.GetLastUpdatedAt(ctx)
	}

	return &GetCompanyIndicatorsSummaryResult{
		Company:     companyInfo,
		Summary:     summary,
		Risk:        riskSummary,
		LastUpdated: lastUpdated,
	}, nil
}
