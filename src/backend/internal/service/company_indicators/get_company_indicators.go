package companyindicators

import (
	"context"
	"fmt"
	"time"

	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const (
	defaultPageLimit = 20
)

func (s *Service) GetCompanyIndicators(
	ctx context.Context,
	req *pb.GetCompanyIndicatorsRequest,
) (*pb.GetCompanyIndicatorsResponse, error) {
	const op = "company_indicators.Service.GetCompanyIndicators"

	// Validate BIN
	if req.GetBin() == "" {
		return nil, human_error.BadRequest(nil, "БИН компании не может быть пустым")
	}

	companyInfo, ok := s.cachedCompanyInfo(req.GetBin())
	if !ok {
		var err error
		companyInfo, err = s.customerSupplierRepo.GetCompanyByBIN(ctx, req.GetBin())
		if err != nil {
			return nil, human_error.NotFound(err, "Не удалось получить информацию о компании")
		}
	}

	// Set pagination defaults
	page := int32(1)
	limit := int32(defaultPageLimit)
	if req.GetPagination() != nil {
		if req.GetPagination().GetPage() > 0 {
			page = req.GetPagination().GetPage()
		}
		if req.GetPagination().GetLimit() > 0 {
			limit = req.GetPagination().GetLimit()
		}
	}

	if req.Year == nil || req.GetYear() <= 0 {
		return nil, human_error.BadRequest(nil, "Необходимо указать год")
	}
	year := req.GetYear()

	bin := req.GetBin()
	var indicatorType *pbshared.SortIndicator
	if req.GetIndicatorType() != pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED {
		it := req.GetIndicatorType()
		indicatorType = &it
		if isAdminGatedCompanyIndicator(it) {
			roles, rolesFound := context_info.GetRoles(ctx)
			if !rolesFound || !roles.IsAdmin() {
				return nil, human_error.AccessDenied(
					nil,
					"Индикатор доступен только администратору",
				)
			}
		}
	}

	// Get appearances from repository
	appearances, err := s.repo.GetCompanyIndicators(
		ctx,
		bin,
		year,
		indicatorType,
		uint64(limit),
		uint64((page-1)*limit),
	)
	if err != nil {
		return nil, human_error.Internal(
			err,
			"Не удалось получить появления компании в индикаторах",
		)
	}

	// Prepare response with counterparty information
	pbAppearances, err := s.enrichAppearancesWithCounterparties(ctx, appearances)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Get total count for pagination
	summary, err := s.repo.GetCompanyIndicatorsSummary(ctx, bin, year)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить сводку по компании")
	}

	totalCount := s.calculateTotalCount(summary, indicatorType)
	totalPages := (int(totalCount) + int(limit) - 1) / int(limit)

	pageDescriptor := &pbshared.PageDescriptor{
		CurrentPage:  page,
		TotalPages:   int32(totalPages),
		TotalCount:   totalCount,
		CurrentLimit: limit,
	}

	lastUpdated, ok := s.cachedLastUpdated()
	if !ok {
		lastUpdated, _ = s.repo.GetLastUpdatedAt(ctx)
	}

	return &pb.GetCompanyIndicatorsResponse{
		Company: &pb.CompanyInfo{
			Bin:      companyInfo.BIN,
			Name:     companyInfo.NameRu,
			FullName: companyInfo.FullNameRu,
			Pid:      companyInfo.PID,
		},
		Appearances: pbAppearances,
		Page:        pageDescriptor,
		LastUpdated: handlers.ToProtoTimestamp(lastUpdated),
	}, nil
}

// enrichAppearancesWithCounterparties enriches appearances with counterparty information.
func (s *Service) enrichAppearancesWithCounterparties(
	ctx context.Context,
	appearances []company_indicators.IndicatorAppearance,
) ([]*pb.IndicatorAppearance, error) {
	// Get all unique counterparty BINs
	counterpartyBINs := make(map[string]struct{})
	for _, app := range appearances {
		counterpartyBINs[app.CounterpartyBIN] = struct{}{}
	}

	// Convert to slice
	bins := make([]string, 0, len(counterpartyBINs))
	for bin := range counterpartyBINs {
		bins = append(bins, bin)
	}

	// Get all counterparty companies
	companies, err := s.customerSupplierRepo.GetCompaniesByBINs(ctx, bins)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить информацию о контрагентах")
	}

	// Convert to proto appearances
	pbAppearances := make([]*pb.IndicatorAppearance, 0, len(appearances))
	for _, app := range appearances {
		counterparty := companies[app.CounterpartyBIN]
		counterpartyName := ""
		if counterparty != nil {
			counterpartyName = counterparty.NameRu
		}

		pbApp := &pb.IndicatorAppearance{
			Id:            app.ID,
			IndicatorType: app.IndicatorType,
			Role:          app.Role,
			Counterparty: &pb.Counterparty{
				Bin:  app.CounterpartyBIN,
				Name: counterpartyName,
			},
			Year:      app.Year,
			Details:   s.buildIndicatorDetails(app),
			CreatedAt: app.CreatedAt,
		}

		pbAppearances = append(pbAppearances, pbApp)
	}

	return pbAppearances, nil
}

// buildIndicatorDetails builds proto IndicatorDetails based on appearance type.
func (s *Service) buildIndicatorDetails(
	app company_indicators.IndicatorAppearance,
) *pb.IndicatorDetails {
	details := &pb.IndicatorDetails{}

	if app.Details == nil {
		return details
	}

	switch d := app.Details.(type) {
	case company_indicators.DumpingContractAppearance:
		details.DumpingContract = &pb.DumpingContractDetails{
			DumpingPercentage: d.DumpingPercentage,
			TotalPlannedSum:   d.TotalPlannedSum,
			TotalContractSum:  d.TotalContractSum,
			FaktTradeMethod:   d.FaktTradeMethod,
		}
	case company_indicators.ContractDiffAppearance:
		details.ContractDiff = &pb.ContractDiffDetails{
			ContractSumDiffPercent: d.ContractSumDiffPercent,
			ContractCount:          d.ContractCount,
			FaktTradeMethod:        d.FaktTradeMethod,
		}
	case company_indicators.ContractFragmentationAppearance:
		details.ContractFragmentation = &pb.ContractFragmentationDetails{
			RefEnstruCode:   d.RefEnstruCode,
			FaktTradeMethod: d.FaktTradeMethod,
			MonthStart:      d.MonthStart,
			MonthEnd:        d.MonthEnd,
			TotalSum:        d.TotalSum,
			AvgMonthSum:     d.AvgMonthSum,
			MonthsCount:     d.MonthsCount,
			ContractCount:   d.ContractCount,
		}
	case company_indicators.CustomerSupplierPairAppearance:
		details.CustomerSupplierPair = &pb.CustomerSupplierPairDetails{
			Count:              d.Count,
			CustomerPercentage: d.CustomerPercentage,
			SupplierPercentage: d.SupplierPercentage,
		}
	case company_indicators.ProblematicContractAppearance:
		details.ProblematicContract = &pb.ProblematicContractDetails{
			ContractNumberSys: d.ContractNumberSys,
			Crdate:            d.Crdate,
			PayDate:           d.PayDate,
			ActTypes:          d.ActTypes,
			PaySum:            d.PaySum,
			FaktTradeMethod:   d.FaktTradeMethod,
		}
	case company_indicators.FrequentCobiddersAppearance:
		details.FrequentCobidders = &pb.FrequentCobiddersDetails{
			JointTenderCount:       d.JointTenderCount,
			ParticipantTotal:       d.ParticipantTotal,
			ParticipantPercentage:  d.ParticipantPercentage,
			CounterpartyPercentage: d.CounterpartyPercentage,
			MaxPercentage:          d.MaxPercentage,
		}
	case company_indicators.AnomalousPricesAppearance:
		details.AnomalousPrices = &pb.AnomalousPricesDetails{
			ContractId:                  d.ContractID,
			RefEnstruCode:               d.RefEnstruCode,
			ActualPrice:                 d.ActualPrice,
			EnstruDeviationPercentage:   d.EnstruDeviationPct,
			GoszakupDeviationPercentage: d.GoszakupDeviationPct,
		}
	}

	return details
}

// calculateTotalCount calculates total count based on indicator type.
func (s *Service) calculateTotalCount(
	summary *company_indicators.IndicatorSummary,
	indicatorType *pbshared.SortIndicator,
) int32 {
	if indicatorType == nil {
		return summary.TotalCount
	}

	switch *indicatorType {
	case pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING:
		return summary.DumpingContractsCount
	case pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING:
		return summary.MinimalDumpingContractsCount
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE:
		return summary.ContractDiffCount
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:
		return summary.ContractFragmentationCount
	case pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY:
		return summary.CustomerSupplierPairCount
	case pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS:
		return summary.ProblematicContractsCount
	case pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS:
		return summary.FrequentCobiddersCount
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:
		return summary.AnomalousPricesCount
	case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:
		return summary.SeasonalYearEndSpikeCount
	case pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:
		return summary.DuplicatePlanCostsCount
	case pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		return summary.UnitQuantityAnomaliesCount
	case pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
		pbshared.SortIndicator_SORT_INDICATOR_ALL:
		return summary.TotalCount
	}
	return summary.TotalCount
}

func isAdminGatedCompanyIndicator(indicator pbshared.SortIndicator) bool {
	switch indicator {
	case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		return true
	default:
		return false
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
