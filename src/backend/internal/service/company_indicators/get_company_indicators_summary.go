package companyindicators

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/rnu"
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
	RNUEntries  []rnu.Entry
}

func (s *Service) GetCompanyIndicatorsSummary(
	ctx context.Context,
	req GetCompanyIndicatorsSummaryRequest,
) (*GetCompanyIndicatorsSummaryResult, error) {
	if req.BIN == "" {
		return nil, apperror.BadRequest(nil, apperror.ReasonCompanyBINRequired)
	}
	if req.Year < 0 {
		return nil, apperror.BadRequest(nil, apperror.ReasonReportYearRequired)
	}

	var (
		companyInfo        *company.Company
		companyNotFoundErr error
		summary            *companyindicators.IndicatorSummary
		riskSummary        *companyindicators.RiskSummary
		lastUpdated        *time.Time
		rnuEntries         []rnu.Entry
	)

	g, gctx := errgroup.WithContext(ctx)

	if cached, ok := s.cachedCompanyInfo(req.BIN); ok {
		companyInfo = cached
	} else {
		g.Go(func() error {
			info, err := s.customerSupplierRepo.GetCompanyByBIN(gctx, req.BIN)
			if err != nil || info == nil {
				companyNotFoundErr = fmt.Errorf("get company indicators summary: %w", apperror.NotFound(err, apperror.ReasonCompanyInformationFailed))
				return companyNotFoundErr
			}
			s.cacheCompanyInfo(info)
			companyInfo = info
			return nil
		})
	}

	g.Go(func() error {
		var err error
		summary, err = s.repo.GetCompanyIndicatorsSummary(gctx, req.BIN, req.Year)
		if err != nil {
			return fmt.Errorf("get company indicators summary: %w", apperror.Internal(err, apperror.ReasonCompanySummaryFailed))
		}
		return nil
	})

	g.Go(func() error {
		var err error
		riskSummary, err = s.repo.GetCompanyRiskSummary(gctx, req.BIN, req.Year)
		if err != nil {
			return fmt.Errorf("get company indicators summary: %w", apperror.Internal(err, apperror.ReasonCompanyRiskIndexFailed))
		}
		return nil
	})

	if cached, ok := s.cachedLastUpdated(); ok {
		lastUpdated = cached
	} else {
		g.Go(func() error {
			var err error
			lastUpdated, err = s.repo.GetLastUpdatedAt(gctx)
			if err != nil {
				return fmt.Errorf("freshness: %w", apperror.Internal(err, apperror.ReasonCompanySummaryFailed))
			}
			s.cacheLastUpdated(lastUpdated)
			return nil
		})
	}

	if regions, available := authctx.GetRegions(ctx); available && s.rnuRepo != nil {
		allowed, hasAll := regions.AccessFilterInt32s()
		g.Go(func() error {
			var err error
			rnuEntries, err = s.rnuRepo.ListCompany(gctx, req.BIN, allowed, hasAll)
			if err != nil {
				return fmt.Errorf("RNU registry: %w", apperror.Internal(err, apperror.ReasonCompanySummaryFailed))
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		if companyNotFoundErr != nil {
			return nil, companyNotFoundErr
		}
		return nil, err
	}

	return &GetCompanyIndicatorsSummaryResult{
		Company:     companyInfo,
		Summary:     summary,
		Risk:        riskSummary,
		LastUpdated: lastUpdated,
		RNUEntries:  rnuEntries,
	}, nil
}
