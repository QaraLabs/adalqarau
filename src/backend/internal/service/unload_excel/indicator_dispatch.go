package unloadexcel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

func (s *Service) generateExcelFile(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	if s.workbookRenderer == nil {
		return nil, "", errors.New("workbook renderer is not configured")
	}
	if _, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey); err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}

	var (
		reader   *io.PipeReader
		fileName string
		err      error
	)
	switch unload.Indicator {
	case export.IndicatorContractDiff:
		reader, fileName, err = s.handleContractDiff(ctx, unload)
	case export.IndicatorCustomerSupplierPairs:
		reader, fileName, err = s.handleCustomerSupplierPairs(ctx, unload)
	case export.IndicatorProblematicContracts:
		reader, fileName, err = s.handleProblematicContracts(ctx, unload)
	case export.IndicatorAllIndicators:
		reader, fileName, err = s.handlerAllIndicators(ctx, unload)
	case export.IndicatorDumpingContracts:
		reader, fileName, err = s.handleDumpingContracts(ctx, unload)
	case export.IndicatorMinimalDumpingContracts:
		reader, fileName, err = s.handleMinimalDumpingContracts(ctx, unload)
	case export.IndicatorFrequentCobidders:
		reader, fileName, err = s.handleFrequentCobidders(ctx, unload)
	case export.IndicatorAnomalousPrices:
		reader, fileName, err = s.handleAnomalousPrices(ctx, unload)
	case export.IndicatorContractFragmentation:
		reader, fileName, err = s.handleContractFragmentation(ctx, unload)
	case export.IndicatorSuspiciousContracts:
		reader, fileName, err = s.handleSuspiciousContracts(ctx, unload)
	case export.IndicatorSeasonalYearEndSpike:
		reader, fileName, err = s.handleSeasonalYearEndSpikes(ctx, unload)
	case export.IndicatorDuplicatePlanCosts:
		reader, fileName, err = s.handleDuplicatePlanCosts(ctx, unload)
	case export.IndicatorUnitQuantityAnomalies:
		reader, fileName, err = s.handleUnitQuantityAnomalies(ctx, unload)
	case export.IndicatorDirectAwardConcentration:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "direct_award_concentration")
	case export.IndicatorRepeatedNeed:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "repeated_need")
	case export.IndicatorMultiSupplierFragmentation:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "multi_supplier_fragmentation")
	case export.IndicatorPaymentWithoutAct:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "payment_without_act")
	case export.IndicatorSharedSupplierContacts:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "shared_supplier_contacts")
	case export.IndicatorAnomalousPrepayment:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "anomalous_prepayment")
	case export.IndicatorUnknown:
		return nil, "", fmt.Errorf("unknown indicator: %v", unload.Indicator)
	default:
		return nil, "", fmt.Errorf("unknown indicator: %v", unload.Indicator)
	}

	return reader, fileName, err
}

func (s *Service) handleContractDiff(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]analysis.ContractDiff) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, sources.ContractDiff.GetContractDiffs, yield)
	})
	reader, err := s.workbookRenderer.ContractDiffs(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for contract diffs: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleCustomerSupplierPairs(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]analysis.CustomerSupplierPair) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, sources.CustomerSupplierPair.GetCustomerSupplierPairs, yield)
	})
	reader, err := s.workbookRenderer.CustomerSupplierPairs(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for pairs: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleProblematicContracts(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]analysis.ProblematicContract) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, sources.ProblematicContracts.GetProblematicContracts, yield)
	})
	reader, err := s.workbookRenderer.ProblematicContracts(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for problematic contracts: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleDumpingContracts(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]analysis.DumpingContract) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, sources.DumpingContracts.GetDumpingContracts, yield)
	})
	reader, err := s.workbookRenderer.DumpingContracts(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for dumping contracts: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleMinimalDumpingContracts(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]analysis.MinimalDumpingContract) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, sources.MinimalDumping.GetMinimalDumpingContracts, yield)
	})
	reader, err := s.workbookRenderer.MinimalDumpingContracts(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf(
			"generate Excel for minimal dumping contracts: %w",
			err,
		)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleFrequentCobidders(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	participantCount := unload.Request.ParticipantCount
	if participantCount == 0 {
		participantCount = 2
	}
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]analysis.FrequentCobidder) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, sources.FrequentCobidders.GetFrequentCobidders, yield)
	})
	reader, err := s.workbookRenderer.FrequentCobidders(ctx, participantCount, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for frequent cobidders: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleAnomalousPrices(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]export.AnomalousPrice) error) error {
		if !unload.Request.IsFetchAll {
			prices, _, err := sources.AnomalousPrices.GetAnomalousPricesForExport(
				ctx,
				anomalousExportParams(unload.Request),
			)
			if err != nil || len(prices) == 0 {
				return err
			}
			return yield(prices)
		}
		return streamSortedOffsetExportBatches(ctx, unload.Request,
			func(ctx context.Context, filter export.GetIndicatorFilter) ([]export.AnomalousPrice, int, error) {
				params := anomalousExportParams(filter)
				return sources.AnomalousPrices.GetAnomalousPricesForExport(ctx, params)
			}, yield)
	})
	reader, err := s.workbookRenderer.AnomalousPrices(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for anomalous prices: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func anomalousExportParams(filter export.GetIndicatorFilter) export.AnomalousPriceCriteria {
	limit := filter.Limit
	if limit <= 0 {
		limit = allIndicatorsExportBatchSize
	}
	params := export.AnomalousPriceCriteria{
		Page:           int(filter.Offset/limit) + 1,
		Limit:          int(limit),
		Years:          append([]int32(nil), filter.Years...),
		Months:         append([]int32(nil), filter.Months...),
		TradeMethods:   append([]string(nil), filter.TradeMethods...),
		CustomerSearch: filter.SearchText.Customer,
		CustomerBIN:    filter.SearchText.CustomerBIN,
		SupplierSearch: filter.SearchText.Supplier,
		SupplierBIN:    filter.SearchText.SupplierBIN,
		IDSearch:       filter.SearchText.ID,
		ContractID:     filter.SearchText.ContractID,
		Regions:        make([]int, 0, len(filter.Regions)),
		MinDeviation:   filter.MinDeviation,
		MaxDeviation:   filter.MaxDeviation,
	}
	if len(params.Years) == 0 && filter.Year != 0 {
		year := int(filter.Year)
		params.Year = &year
	}
	for _, regionID := range filter.Regions.ToInt32s() {
		params.Regions = append(params.Regions, int(regionID))
	}
	if filter.DeviationType != 0 {
		deviationType := int(filter.DeviationType)
		params.DeviationType = &deviationType
	}
	if filter.TruCode != "" {
		params.TruCode = &filter.TruCode
	}
	if filter.Sort != nil && filter.Sort.Indicator == export.SortIndicatorAnomalousPrices {
		sortField := filter.Sort.SortField
		params.SortField = &sortField
		sortOrder := "ASC"
		if filter.Sort.SortOrder == export.SortOrderDescending {
			sortOrder = "DESC"
		}
		params.SortOrder = &sortOrder
	}
	return params
}

func (s *Service) handleContractFragmentation(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]analysis.ContractFragmentation) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, sources.ContractFragmentation.GetContractFragmentations, yield)
	})
	reader, err := s.workbookRenderer.ContractFragmentations(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for contract fragmentations: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleSuspiciousContracts(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	filter := suspiciousExportFilter(unload.Request)
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]suspicious_contracts.Contract) error) error {
		filter.PageSize = 100
		limitedYield := limitBatchSourceRows(unloadMaxExportRows, yield)
		for filter.Page = 1; ; filter.Page++ {
			items, _, _, _, err := sources.SuspiciousContracts.ListContracts(ctx, filter)
			if err != nil {
				return err
			}
			if len(items) == 0 {
				return nil
			}
			if err = limitedYield(items); err != nil {
				if errors.Is(err, errExportRowLimitReached) {
					return nil
				}
				return err
			}
			if len(items) < filter.PageSize {
				return nil
			}
		}
	})
	reader, err := s.workbookRenderer.SuspiciousContracts(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for suspicious contracts: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func suspiciousExportFilter(request export.GetIndicatorFilter) suspicious_contracts.ListFilter {
	filter := suspicious_contracts.ListFilter{
		Years: request.Years, Months: request.Months,
		RegionIDs: request.Regions.ToInt32s(), TradeMethods: request.TradeMethods,
		CustomerName: request.SearchText.Customer, CustomerBIN: request.SearchText.CustomerBIN,
		SupplierName: request.SearchText.Supplier, SupplierBIN: request.SearchText.SupplierBIN,
		ContractID: parseOptionalInt64(firstStringValue(request.SearchText.ContractID, request.SearchText.ID)),
		TenderID:   request.SearchText.TenderID,
		MinScore:   floatToInt(request.MinRiskScore), MaxScore: floatToInt(request.MaxRiskScore),
		FromDate: request.SuspiciousFromDate, ToDate: request.SuspiciousToDate,
		StatusIDs: append([]int64(nil), request.SuspiciousStatusIDs...),
	}
	filter.SortBy, filter.SortOrder = suspiciousExportSort(request.SortCriteria)
	if len(filter.Years) == 0 && request.Year > 0 {
		filter.Years = []int32{request.Year}
	}
	filter.AllowedRegionIDs = make([]int64, 0, len(request.Regions))
	for _, regionID := range request.Regions.ToInt32s() {
		filter.AllowedRegionIDs = append(filter.AllowedRegionIDs, int64(regionID))
	}
	return filter
}

func suspiciousExportSort(criteria []string) (string, string) {
	if len(criteria) == 0 {
		return "score", "desc"
	}
	criterion := criteria[0]
	sortBy := "score"
	switch {
	case strings.Contains(criterion, "lastUpdateDate"):
		sortBy = "lastUpdateDate"
	case strings.Contains(criterion, "contractSum"):
		sortBy = "contractSum"
	}
	if strings.Contains(strings.ToUpper(criterion), " ASC") {
		return sortBy, "asc"
	}
	return sortBy, "desc"
}

func firstStringValue(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

func floatToInt(value *float64) *int {
	if value == nil {
		return nil
	}
	converted := int(*value)
	return &converted
}

func (s *Service) handleSeasonalYearEndSpikes(ctx context.Context, unload export.Unload) (*io.PipeReader, string, error) {
	if s.riskIndicators == nil {
		return nil, "", errors.New("risk indicator export source is not configured")
	}
	filter := riskExportFilter(unload.Request, "seasonal")
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]indicatormodel.SeasonalYearEndSpikeRecord) error) error {
		return streamPagedRiskExport(ctx, filter, sources.RiskIndicators.ListSeasonal, yield)
	})
	reader, err := s.workbookRenderer.SeasonalYearEndSpikes(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate seasonal year-end spike export: %w", err)
	}
	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	return reader, fileName, err
}

func (s *Service) handleDuplicatePlanCosts(ctx context.Context, unload export.Unload) (*io.PipeReader, string, error) {
	if s.riskIndicators == nil {
		return nil, "", errors.New("risk indicator export source is not configured")
	}
	filter := riskExportFilter(unload.Request, "duplicate")
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]indicatormodel.DuplicatePlanCost) error) error {
		return streamPagedRiskExport(ctx, filter, sources.RiskIndicators.ListDuplicate, yield)
	})
	reader, err := s.workbookRenderer.DuplicatePlanCosts(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate duplicate plan cost export: %w", err)
	}
	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	return reader, fileName, err
}

func (s *Service) handleUnitQuantityAnomalies(ctx context.Context, unload export.Unload) (*io.PipeReader, string, error) {
	if s.riskIndicators == nil {
		return nil, "", errors.New("risk indicator export source is not configured")
	}
	filter := riskExportFilter(unload.Request, "unit")
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]indicatormodel.UnitQuantityAnomaly) error) error {
		return streamPagedRiskExport(ctx, filter, sources.RiskIndicators.ListUnitQuantity, yield)
	})
	reader, err := s.workbookRenderer.UnitQuantityAnomalies(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate unit quantity anomaly export: %w", err)
	}
	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	return reader, fileName, err
}

func (s *Service) handleRoadmapIndicator(ctx context.Context, unload export.Unload, indicator string) (*io.PipeReader, string, error) {
	if s.riskIndicators == nil {
		return nil, "", errors.New("risk indicator export source is not configured")
	}
	filter := riskExportFilter(unload.Request, "")
	source := withIndicatorSnapshot(s, func(ctx context.Context, sources IndicatorExportSources, yield func([]indicatormodel.RoadmapExportRow) error) error {
		filter.Limit = allIndicatorsExportBatchSize
		for filter.Offset = 0; filter.Offset < unloadMaxExportRows; filter.Offset += filter.Limit {
			rows, err := sources.RiskIndicators.ListRoadmapExport(ctx, indicator, filter)
			if err != nil {
				return err
			}
			if len(rows) == 0 {
				return nil
			}
			if err = yield(rows); err != nil {
				return err
			}
		}
		return nil
	})
	reader, err := s.workbookRenderer.RoadmapIndicator(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate roadmap indicator export: %w", err)
	}
	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	return reader, fileName, err
}

func riskExportFilter(filter export.GetIndicatorFilter, indicator string) indicatormodel.RiskListFilter {
	idSearch := optionalString(filter.SearchText.ID)
	years := append([]int32(nil), filter.Years...)
	if len(years) == 0 && filter.Year > 0 {
		years = []int32{filter.Year}
	}
	result := indicatormodel.RiskListFilter{
		Years: years, Months: filter.Months, TradeMethods: filter.TradeMethods,
		RegionIDs: filter.Regions.ToInt32s(), TruCode: optionalString(filter.TruCode),
		CustomerSearch: optionalString(filter.SearchText.Customer), CustomerBIN: optionalString(filter.SearchText.CustomerBIN),
		SupplierSearch: optionalString(filter.SearchText.Supplier), SupplierBIN: optionalString(filter.SearchText.SupplierBIN),
		IDSearch: idSearch, IDSearchID: parseOptionalInt64(filter.SearchText.ID),
		ContractID: optionalString(filter.SearchText.ContractID), TenderID: optionalString(filter.SearchText.TenderID),
	}
	result.SortField, result.SortAsc = riskExportSort(filter.SortCriteria, indicator)
	return result
}

func riskExportSort(criteria []string, indicator string) (*string, *bool) {
	if len(criteria) == 0 {
		return nil, nil
	}
	parts := strings.Fields(criteria[0])
	if len(parts) < 2 {
		return nil, nil
	}
	allowed := map[string]map[string]struct{}{
		"seasonal":  {"ID": {}, "SPIKE_MONTH": {}, "SPIKE_MONTH_SUM": {}, "AVERAGE_MONTH_SUM": {}, "SPIKE_RATIO": {}, "CONTRACT_COUNT": {}},
		"duplicate": {"ID": {}, "REF_ENSTRU_CODE": {}, "DUPLICATE_PRICE": {}, "DUPLICATE_COUNT": {}, "DUPLICATE_SUM": {}},
		"unit":      {"ID": {}, "REF_ENSTRU_CODE": {}, "QUANTITY": {}, "UNIT_PRICE": {}, "GROUP_AVG_UNIT_PRICE": {}, "ZSCORE": {}, "GROUP_SIZE": {}},
	}
	field := parts[0]
	if _, ok := allowed[indicator][field]; !ok {
		return nil, nil
	}
	ascending := strings.EqualFold(parts[1], "ASC")
	return &field, &ascending
}

func streamPagedRiskExport[T any](
	ctx context.Context,
	filter indicatormodel.RiskListFilter,
	fetch func(context.Context, indicatormodel.RiskListFilter) ([]T, int64, error),
	yield func([]T) error,
) error {
	// ponytail: risk lists have no composite cursor; add one only if large sorted exports regress.
	filter.Limit = allIndicatorsExportBatchSize
	for filter.Offset = 0; filter.Offset < unloadMaxExportRows; filter.Offset += filter.Limit {
		if err := ctx.Err(); err != nil {
			return err
		}
		batch, _, err := fetch(ctx, filter)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		if int64(filter.Offset)+int64(len(batch)) > unloadMaxExportRows {
			batch = batch[:unloadMaxExportRows-int(filter.Offset)]
		}
		if err = yield(batch); err != nil {
			return err
		}
		if len(batch) < int(filter.Limit) {
			return nil
		}
	}
	return nil
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func parseOptionalInt64(value string) *int64 {
	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return nil
	}
	return &parsed
}

// Open lazily in the renderer's batch source: returning a pipe does not finish
// extraction. Release the snapshot on every extraction outcome.
func withIndicatorSnapshot[T any](s *Service, stream func(context.Context, IndicatorExportSources, func([]T) error) error) BatchSource[T] {
	return func(ctx context.Context, yield func([]T) error) (err error) {
		if s.openIndicatorSnapshot == nil {
			return errors.New("individual indicator snapshot is not configured")
		}
		ctx, cancel := context.WithTimeout(ctx, s.allIndicatorsDeadline)
		defer cancel()
		sources, closeSnapshot, err := s.openIndicatorSnapshot(ctx, s.allIndicatorsDeadline)
		if err != nil {
			return fmt.Errorf("open individual indicator snapshot: %w", err)
		}
		defer func() { err = errors.Join(err, closeSnapshot()) }()
		return stream(ctx, sources, yield)
	}
}
