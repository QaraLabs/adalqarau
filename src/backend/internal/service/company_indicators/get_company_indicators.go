package companyindicators

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const defaultPageLimit = 20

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
	const op = "company_indicators.Service.GetCompanyIndicators"

	if req.BIN == "" {
		return nil, human_error.BadRequest(nil, "БИН компании не может быть пустым")
	}

	companyInfo, ok := s.cachedCompanyInfo(req.BIN)
	if !ok {
		var err error
		companyInfo, err = s.customerSupplierRepo.GetCompanyByBIN(ctx, req.BIN)
		if err != nil {
			return nil, human_error.NotFound(err, "Не удалось получить информацию о компании")
		}
		s.cacheCompanyInfo(companyInfo)
	}

	normalized, err := normalizeIndicatorDetailsRequest(req)
	if err != nil {
		return nil, err
	}

	appearances, err := s.repo.GetCompanyIndicators(
		ctx,
		normalized.BIN,
		normalized.Year,
		normalized.IndicatorType,
		uint64(normalized.Limit),
		uint64((normalized.Page-1)*normalized.Limit),
	)
	if err != nil {
		return nil, human_error.Internal(
			err,
			"Не удалось получить появления компании в индикаторах",
		)
	}

	appearances, err = s.enrichAppearancesWithCounterparties(ctx, appearances)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	summary, err := s.repo.GetCompanyIndicatorsSummary(ctx, normalized.BIN, normalized.Year)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить сводку по компании")
	}

	lastUpdated, ok := s.cachedLastUpdated()
	if !ok {
		lastUpdated, _ = s.repo.GetLastUpdatedAt(ctx)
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
	if req.Year <= 0 {
		return GetCompanyIndicatorsRequest{}, human_error.BadRequest(nil, "Необходимо указать год")
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = defaultPageLimit
	}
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
		return nil, human_error.Internal(err, "Не удалось получить информацию о контрагентах")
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
		companyindicators.IndicatorSharedSupplierContacts,
		companyindicators.IndicatorAnomalousPrepayment:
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
	const op = "company_indicators.Service.GetLastUpdatedAt"

	lastUpdatedAt, err := s.repo.GetLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lastUpdatedAt, nil
}
