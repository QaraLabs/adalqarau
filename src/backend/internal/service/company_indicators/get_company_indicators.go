package companyindicators

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
)

const defaultPageLimit = export.DefaultLimit

type GetCompanyIndicatorsRequest struct {
	BIN           string
	Year          int32
	IndicatorType *companyindicators.IndicatorType
	Page          int32
	Limit         int32
}

type PageDescriptor struct {
	CurrentPage  int32
	TotalPages   int32
	TotalCount   int32
	CurrentLimit int32
}

type GetCompanyIndicatorsResult struct {
	Company     *company.Company
	Appearances []companyindicators.IndicatorAppearance
	Page        PageDescriptor
	LastUpdated *time.Time
}

func (s *Service) GetCompanyIndicators(
	ctx context.Context,
	req GetCompanyIndicatorsRequest,
) (*GetCompanyIndicatorsResult, error) {
	if req.BIN == "" {
		return nil, apperror.BadRequest(nil, apperror.ReasonCompanyBINRequired)
	}

	normalized, err := normalizeIndicatorDetailsRequest(req)
	if err != nil {
		return nil, err
	}

	var (
		companyInfo        *company.Company
		companyNotFoundErr error
		appearances        []companyindicators.IndicatorAppearance
		summary            *companyindicators.IndicatorSummary
		lastUpdated        *time.Time
	)

	g, gctx := errgroup.WithContext(ctx)

	if cached, ok := s.cachedCompanyInfo(req.BIN); ok {
		companyInfo = cached
	} else {
		g.Go(func() error {
			info, getErr := s.customerSupplierRepo.GetCompanyByBIN(gctx, req.BIN)
			if getErr != nil || info == nil {
				companyNotFoundErr = apperror.NotFound(getErr, apperror.ReasonCompanyInformationFailed)
				return companyNotFoundErr
			}
			s.cacheCompanyInfo(info)
			companyInfo = info
			return nil
		})
	}

	g.Go(func() error {
		rows, listErr := s.repo.GetCompanyIndicators(
			gctx,
			normalized.BIN,
			normalized.Year,
			normalized.IndicatorType,
			uint64(normalized.Limit),
			uint64((normalized.Page-1)*normalized.Limit),
		)
		if listErr != nil {
			return apperror.Internal(listErr, apperror.ReasonCompanyAppearancesFailed)
		}
		enriched, enrichErr := s.enrichAppearancesWithCounterparties(gctx, rows)
		if enrichErr != nil {
			return fmt.Errorf("enrich appearances: %w", enrichErr)
		}
		appearances = enriched
		return nil
	})

	g.Go(func() error {
		var sumErr error
		summary, sumErr = s.repo.GetCompanyIndicatorsSummary(gctx, normalized.BIN, normalized.Year)
		if sumErr != nil {
			return apperror.Internal(sumErr, apperror.ReasonCompanySummaryFailed)
		}
		return nil
	})

	if cached, ok := s.cachedLastUpdated(); ok {
		lastUpdated = cached
	} else {
		g.Go(func() error {
			var tsErr error
			lastUpdated, tsErr = s.repo.GetLastUpdatedAt(gctx)
			if tsErr != nil {
				return fmt.Errorf("freshness: %w", apperror.Internal(tsErr, apperror.ReasonCompanySummaryFailed))
			}
			s.cacheLastUpdated(lastUpdated)
			return nil
		})
	}

	if err = g.Wait(); err != nil {
		if companyNotFoundErr != nil {
			return nil, companyNotFoundErr
		}
		return nil, err
	}

	totalCount := s.calculateTotalCount(summary, normalized.IndicatorType)
	totalPages := (totalCount + normalized.Limit - 1) / normalized.Limit

	return &GetCompanyIndicatorsResult{
		Company:     companyInfo,
		Appearances: appearances,
		Page: PageDescriptor{
			CurrentPage:  normalized.Page,
			TotalPages:   totalPages,
			TotalCount:   totalCount,
			CurrentLimit: normalized.Limit,
		},
		LastUpdated: lastUpdated,
	}, nil
}

func normalizeIndicatorDetailsRequest(
	req GetCompanyIndicatorsRequest,
) (GetCompanyIndicatorsRequest, error) {
	if req.Year < 0 {
		return GetCompanyIndicatorsRequest{}, apperror.BadRequest(nil, apperror.ReasonReportYearRequired)
	}
	pagination, err := export.NormalizePagination(req.Page, req.Limit)
	if err != nil {
		return GetCompanyIndicatorsRequest{}, apperror.BadRequest(err, apperror.ReasonInvalidPagination)
	}
	req.Page = pagination.Page
	req.Limit = pagination.Limit
	if req.IndicatorType != nil && *req.IndicatorType == companyindicators.IndicatorUnspecified {
		req.IndicatorType = nil
	}
	return req, nil
}

func (s *Service) enrichAppearancesWithCounterparties(
	ctx context.Context,
	appearances []companyindicators.IndicatorAppearance,
) ([]companyindicators.IndicatorAppearance, error) {
	counterpartyBINs := make(map[string]struct{})
	for _, appearance := range appearances {
		counterpartyBINs[appearance.CounterpartyBIN] = struct{}{}
	}

	bins := make([]string, 0, len(counterpartyBINs))
	for bin := range counterpartyBINs {
		bins = append(bins, bin)
	}

	companies, err := s.customerSupplierRepo.GetCompaniesByBINs(ctx, bins)
	if err != nil {
		return nil, apperror.Internal(err, apperror.ReasonCounterpartyInformationFailed)
	}

	result := make([]companyindicators.IndicatorAppearance, len(appearances))
	copy(result, appearances)
	for i := range result {
		if counterparty := companies[result[i].CounterpartyBIN]; counterparty != nil {
			result[i].CounterpartyName = counterparty.NameRu
		}
	}
	return result, nil
}

func (*Service) calculateTotalCount(
	summary *companyindicators.IndicatorSummary,
	indicatorType *companyindicators.IndicatorType,
) int32 {
	if indicatorType == nil {
		return summary.TotalCount
	}

	switch *indicatorType {
	case companyindicators.IndicatorSuperDumping:
		return summary.DumpingContractsCount
	case companyindicators.IndicatorMinimalDumping:
		return summary.MinimalDumpingContractsCount
	case companyindicators.IndicatorContractSumIncrease:
		return summary.ContractDiffCount
	case companyindicators.IndicatorContractFragmentation:
		return summary.ContractFragmentationCount
	case companyindicators.IndicatorPartnershipIntensity:
		return summary.CustomerSupplierPairCount
	case companyindicators.IndicatorAcceleratedPayments:
		return summary.ProblematicContractsCount
	case companyindicators.IndicatorJointBidders:
		return summary.FrequentCobiddersCount
	case companyindicators.IndicatorAnomalousPrices:
		return summary.AnomalousPricesCount
	case companyindicators.IndicatorSeasonalYearEndSpike:
		return summary.SeasonalYearEndSpikeCount
	case companyindicators.IndicatorDuplicatePlanCosts:
		return summary.DuplicatePlanCostsCount
	case companyindicators.IndicatorUnitQuantityAnomalies:
		return summary.UnitQuantityAnomaliesCount
	case companyindicators.IndicatorDirectAwardConcentration,
		companyindicators.IndicatorRepeatedNeed,
		companyindicators.IndicatorMultiSupplierFragmentation,
		companyindicators.IndicatorPaymentWithoutAct,
		companyindicators.IndicatorSharedSupplierContacts:
		for _, stat := range summary.IndicatorStats {
			if stat.IndicatorType == *indicatorType {
				return stat.SelectedYearCount
			}
		}
		return 0
	case companyindicators.IndicatorUnspecified, companyindicators.IndicatorAll:
		return summary.TotalCount
	default:
		return summary.TotalCount
	}
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	lastUpdatedAt, err := s.repo.GetLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("get last updated at: %w", err)
	}

	return lastUpdatedAt, nil
}
