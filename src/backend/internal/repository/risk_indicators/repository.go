package riskindicators

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

type Repository struct{ queries Queries }

func NewRepository(queries Queries) *Repository { return &Repository{queries: queries} }

func (r *Repository) CanAccess(ctx context.Context, roleIDs []int32, indicator string) (bool, error) {
	allowed, err := r.queries.CanAccessIndicator(ctx, db.CanAccessIndicatorParams{RoleIds: roleIDs, Indicator: indicator})
	if err != nil {
		return false, fmt.Errorf("check indicator access: %w", err)
	}
	return allowed, nil
}

func (r *Repository) CheckAccessFlags(ctx context.Context, roleIDs []int32) ([]indicatormodel.AccessFlag, error) {
	rows, err := r.queries.CheckIndicatorAccessFlags(ctx, roleIDs)
	if err != nil {
		return nil, fmt.Errorf("check indicator access flags: %w", err)
	}
	flags := make([]indicatormodel.AccessFlag, 0, len(rows))
	for _, row := range rows {
		flags = append(flags, indicatormodel.AccessFlag{Indicator: row.Indicator, Enabled: row.Enabled, AllowedRoleIDs: row.AllowedRoleIds, Description: row.Description, UpdatedAt: sqlcutil.TimestamptzPtr(row.UpdatedAt), Accessible: row.Accessible})
	}
	return flags, nil
}

func (r *Repository) ListYears(ctx context.Context, indicator string) ([]int32, error) {
	var years []int32
	var err error
	switch indicator {
	case indicatormodel.KeySeasonalYearEndSpike:
		years, err = r.queries.ListSeasonalYearEndSpikeYears(ctx)
	case indicatormodel.KeyDuplicatePlanCosts:
		years, err = r.queries.ListDuplicatePlanCostYears(ctx)
	case indicatormodel.KeyUnitQuantityAnomalies:
		years, err = r.queries.ListUnitQuantityAnomalyYears(ctx)
	case indicatormodel.KeyDirectAwardConcentration,
		indicatormodel.KeyRepeatedNeed,
		indicatormodel.KeyMultiSupplierFragmentation,
		indicatormodel.KeyPaymentWithoutAct,
		indicatormodel.KeySharedSupplierContacts,
		indicatormodel.KeyAnomalousPrepayment:
		years, err = r.queries.ListRoadmapSignalYears(ctx, indicator)
	default:
		return nil, fmt.Errorf("unsupported risk indicator %q", indicator)
	}
	if err != nil {
		return nil, fmt.Errorf("list %s years: %w", indicator, err)
	}
	return years, nil
}

func (r *Repository) ListTradeMethods(ctx context.Context, indicator string) ([]string, error) {
	methods, err := r.queries.ListRiskIndicatorTradeMethods(ctx, indicator)
	if err != nil {
		return nil, fmt.Errorf("list %s trade methods: %w", indicator, err)
	}
	return methods, nil
}

func (r *Repository) ListRoadmapSignals(
	ctx context.Context,
	indicator string,
	f indicatormodel.RiskListFilter,
) ([]indicatormodel.RoadmapSignal, int64, error) {
	row, err := r.queries.ListRoadmapSignals(ctx, db.ListRoadmapSignalsParams{
		Indicator:        indicator,
		YearIds:          f.Years,
		RegionIds:        f.RegionIDs,
		TradeMethodNames: f.TradeMethods,
		TruCode:          f.TruCode,
		CustomerSearch:   riskSearch(f.CustomerBIN, f.CustomerSearch),
		SupplierSearch:   riskSearch(f.SupplierBIN, f.SupplierSearch),
		IDSearch:         f.IDSearch,
		ContractIDSearch: f.ContractID,
		MonthIds:         f.Months,
		TenderIDSearch:   f.TenderID,
		SortField:        f.SortField,
		SortAsc:          f.SortAsc,
		LimitCount:       int64(f.Limit),
		OffsetCount:      int64(f.Offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list roadmap signals: %w", err)
	}
	var signals []indicatormodel.RoadmapSignal
	if decodeErr := json.Unmarshal([]byte(row.Signals), &signals); decodeErr != nil {
		return nil, 0, fmt.Errorf("decode roadmap signals: %w", decodeErr)
	}
	return signals, row.TotalCount, nil
}

func (r *Repository) ListSeasonal(ctx context.Context, f indicatormodel.RiskListFilter) ([]indicatormodel.SeasonalYearEndSpikeRecord, int64, error) {
	params := db.ListSeasonalYearEndSpikesParams{YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs, TradeMethodNames: f.TradeMethods, CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch), SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearch: f.IDSearch, ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID, SortField: f.SortField, SortAsc: f.SortAsc, OffsetCount: f.Offset, LimitCount: f.Limit}
	rows, err := r.queries.ListSeasonalYearEndSpikes(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list seasonal year-end spikes: %w", err)
	}
	count, err := r.queries.CountSeasonalYearEndSpikes(ctx, db.CountSeasonalYearEndSpikesParams{YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs, TradeMethodNames: f.TradeMethods, CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch), SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearch: f.IDSearch, ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID})
	if err != nil {
		return nil, 0, fmt.Errorf("count seasonal year-end spikes: %w", err)
	}
	items := make([]indicatormodel.SeasonalYearEndSpikeRecord, 0, len(rows))
	for _, row := range rows {
		items = append(items, indicatormodel.SeasonalYearEndSpikeRecord{ID: row.ID, Evidence: row.Evidence, Customer: company(row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk, row.CustomerFullNameKk), Supplier: company(row.SupplierBin, row.SupplierName, row.SupplierFullName, row.SupplierNameKk, row.SupplierFullNameKk), Year: row.Year, RegionID: row.RegionID, TotalSum: row.TotalSum, DecemberSum: row.DecemberSum, DecemberShare: row.DecemberShare, ContractCount: row.ContractCount})
	}
	return items, count, nil
}

func (r *Repository) ListDuplicate(ctx context.Context, f indicatormodel.RiskListFilter) ([]indicatormodel.DuplicatePlanCost, int64, error) {
	params := db.ListDuplicatePlanCostsParams{YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs, TradeMethodNames: f.TradeMethods, TruCode: f.TruCode, CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch), SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearch: f.IDSearch, ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID, SortField: f.SortField, SortAsc: f.SortAsc, OffsetCount: f.Offset, LimitCount: f.Limit}
	rows, err := r.queries.ListDuplicatePlanCosts(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list duplicate plan costs: %w", err)
	}
	count, err := r.queries.CountDuplicatePlanCosts(ctx, db.CountDuplicatePlanCostsParams{YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs, TradeMethodNames: f.TradeMethods, TruCode: f.TruCode, CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch), SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearch: f.IDSearch, ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID})
	if err != nil {
		return nil, 0, fmt.Errorf("count duplicate plan costs: %w", err)
	}
	items := make([]indicatormodel.DuplicatePlanCost, 0, len(rows))
	for _, row := range rows {
		items = append(items, indicatormodel.DuplicatePlanCost{ID: row.ID, Evidence: row.Evidence, Customer: company(row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk, row.CustomerFullNameKk), Supplier: company(row.SupplierBin, row.SupplierName, row.SupplierFullName, row.SupplierNameKk, row.SupplierFullNameKk), Year: row.Year, RegionID: row.RegionID, RefEnstruCode: row.RefEnstruCode, RefEnstruName: row.RefEnstruName, RefUnitsCode: row.RefUnitsCode, DuplicateSum: row.DuplicateSum, DuplicateCount: row.DuplicateCount})
	}
	return items, count, nil
}

func (r *Repository) ListUnitQuantity(ctx context.Context, f indicatormodel.RiskListFilter) ([]indicatormodel.UnitQuantityAnomaly, int64, error) {
	params := db.ListUnitQuantityAnomaliesParams{YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs, TradeMethodNames: f.TradeMethods, TruCode: f.TruCode, CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch), SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearchID: f.IDSearchID, IDSearchText: f.IDSearch, ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID, SortField: f.SortField, SortAsc: f.SortAsc, OffsetCount: f.Offset, LimitCount: f.Limit}
	rows, err := r.queries.ListUnitQuantityAnomalies(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list unit quantity anomalies: %w", err)
	}
	count, err := r.queries.CountUnitQuantityAnomalies(ctx, db.CountUnitQuantityAnomaliesParams{YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs, TradeMethodNames: f.TradeMethods, TruCode: f.TruCode, CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch), SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearchID: f.IDSearchID, IDSearchText: f.IDSearch, ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID})
	if err != nil {
		return nil, 0, fmt.Errorf("count unit quantity anomalies: %w", err)
	}
	items := make([]indicatormodel.UnitQuantityAnomaly, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapUnit(row.ID, row.Evidence, row.ContractID, row.ContractPlanID, row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk, row.CustomerFullNameKk, row.SupplierBin, row.SupplierName, row.SupplierFullName, row.SupplierNameKk, row.SupplierFullNameKk, row.Year, row.RegionID, row.RefEnstruCode, row.RefEnstruName, row.RefUnitsCode, row.Quantity, row.Amount, row.UnitPrice, row.GroupAvgUnitPrice, row.GroupStddevUnitPrice, row.Zscore, row.GroupSize))
	}
	return items, count, nil
}

func (r *Repository) ListRoadmapExport(ctx context.Context, indicator string, f indicatormodel.RiskListFilter) ([]indicatormodel.RoadmapExportRow, error) {
	rows, _, err := r.ListRoadmapSignals(ctx, indicator, f)
	if err != nil {
		return nil, fmt.Errorf("list roadmap indicator export: %w", err)
	}
	items := make([]indicatormodel.RoadmapExportRow, 0, len(rows))
	for _, row := range rows {
		evidence, marshalErr := json.Marshal(row)
		if marshalErr != nil {
			return nil, fmt.Errorf("encode roadmap export row: %w", marshalErr)
		}
		customerBIN := ""
		if row.Customer != nil {
			customerBIN = row.Customer.BIN
		}
		supplierBINs := make([]string, 0, len(row.Suppliers))
		for _, supplier := range row.Suppliers {
			supplierBINs = append(supplierBINs, supplier.BIN)
		}
		items = append(items, indicatormodel.RoadmapExportRow{
			ID: row.ID, EvidenceKey: fmt.Sprintf("%s:%d", indicator, row.ID),
			Evidence: string(evidence), CustomerBIN: customerBIN,
			SupplierBIN: strings.Join(supplierBINs, ", "), Year: row.Year, RegionID: row.RegionID,
		})
	}
	return items, nil
}

func (r *Repository) GetUnitQuantityComparison(ctx context.Context, anomalyID int64, page, limit int32, regionIDs []int32) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int64, error) {
	row, err := r.queries.GetUnitQuantityAnomalyForComparison(ctx, db.GetUnitQuantityAnomalyForComparisonParams{AnomalyID: anomalyID, RegionIds: regionIDs})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return indicatormodel.UnitQuantityAnomaly{}, nil, 0, fmt.Errorf("%w: %v", indicatormodel.ErrRiskIndicatorNotFound, err)
		}
		return indicatormodel.UnitQuantityAnomaly{}, nil, 0, fmt.Errorf("get unit quantity anomaly: %w", err)
	}
	anomaly := mapUnit(row.ID, row.Evidence, row.ContractID, row.ContractPlanID, row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk, row.CustomerFullNameKk, row.SupplierBin, row.SupplierName, row.SupplierFullName, row.SupplierNameKk, row.SupplierFullNameKk, row.Year, row.RegionID, row.RefEnstruCode, row.RefEnstruName, row.RefUnitsCode, row.Quantity, row.Amount, row.UnitPrice, row.GroupAvgUnitPrice, row.GroupStddevUnitPrice, row.Zscore, row.GroupSize)
	total := int64(row.GroupSize)
	if regionIDs != nil {
		total, err = r.queries.CountUnitQuantityAnomalyComparison(ctx, db.CountUnitQuantityAnomalyComparisonParams{RefEnstruCode: row.RefEnstruCode, RefUnitsCode: row.RefUnitsCode, Year: row.Year, RegionIds: regionIDs})
		if err != nil {
			return indicatormodel.UnitQuantityAnomaly{}, nil, 0, fmt.Errorf("count comparison positions: %w", err)
		}
	}
	rows, err := r.queries.ListUnitQuantityAnomalyComparison(ctx, db.ListUnitQuantityAnomalyComparisonParams{TargetContractPlanID: row.ContractPlanID, TargetContractID: row.ContractID, RefEnstruCode: row.RefEnstruCode, RefUnitsCode: row.RefUnitsCode, Year: row.Year, RegionIds: regionIDs, OffsetCount: (int64(page) - 1) * int64(limit), LimitCount: int64(limit)})
	if err != nil {
		return indicatormodel.UnitQuantityAnomaly{}, nil, 0, fmt.Errorf("list comparison positions: %w", err)
	}
	positions := make([]indicatormodel.UnitQuantityComparisonPosition, 0, len(rows))
	for _, item := range rows {
		positions = append(positions, indicatormodel.UnitQuantityComparisonPosition{ContractID: item.ContractID, ContractPlanID: item.ContractPlanID, Customer: company(item.CustomerBin, item.CustomerName, item.CustomerFullName, item.CustomerNameKk, item.CustomerFullNameKk), Supplier: company(item.SupplierBin, item.SupplierName, item.SupplierFullName, item.SupplierNameKk, item.SupplierFullNameKk), RegionID: item.RegionID, Year: item.Year, RefEnstruCode: item.RefEnstruCode, RefEnstruName: item.RefEnstruName, RefUnitsCode: item.RefUnitsCode, Quantity: item.Quantity, Amount: item.Amount, UnitPrice: item.UnitPrice, Suspicious: item.Suspicious})
	}
	return anomaly, positions, total, nil
}

func (r *Repository) ProcessSeasonal(ctx context.Context, input indicatormodel.SeasonalProcessInput) (int32, error) {
	row, err := r.queries.ProcessSeasonalYearEndSpike(ctx, db.ProcessSeasonalYearEndSpikeParams{BusinessTimezone: input.BusinessTimezone, MinPaymentDate: pgtype.Date{Time: input.MinPaymentDate, Valid: true}, AsOfExclusive: pgtype.Timestamptz{Time: input.AsOfExclusive, Valid: true}, MinTotalSum: input.MinTotalSum, MinPaymentCount: input.MinPaymentCount, DecemberShareThreshold: input.DecemberShareThreshold})
	if err != nil {
		return 0, fmt.Errorf("process seasonal year-end spikes: %w", err)
	}
	return int32(row.ProcessedCount), nil
}
func (r *Repository) ProcessDuplicate(ctx context.Context, minDuplicateCount int32) (int32, error) {
	row, err := r.queries.ProcessDuplicatePlanCosts(ctx, minDuplicateCount)
	if err != nil {
		return 0, fmt.Errorf("process duplicate plan costs: %w", err)
	}
	return int32(row.ProcessedCount), nil
}
func (r *Repository) ProcessUnitQuantity(ctx context.Context, input indicatormodel.UnitQuantityProcessInput) (int32, error) {
	row, err := r.queries.ProcessUnitQuantityAnomalies(ctx, db.ProcessUnitQuantityAnomaliesParams{MinGroupSize: input.MinGroupSize, ZscoreThreshold: input.ZscoreThreshold})
	if err != nil {
		return 0, fmt.Errorf("process unit quantity anomalies: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) ProcessDirectAwardConcentration(ctx context.Context) (int32, error) {
	row, err := r.queries.ProcessDirectAwardConcentration(ctx, indicatormodel.DirectAwardTradeMethods())
	if err != nil {
		return 0, fmt.Errorf("process direct-award concentration: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) ProcessRepeatedNeeds(ctx context.Context) (int32, error) {
	row, err := r.queries.ProcessRepeatedNeeds(ctx)
	if err != nil {
		return 0, fmt.Errorf("process repeated needs: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) ProcessMultiSupplierFragmentation(ctx context.Context, input indicatormodel.MultiSupplierFragmentationProcessInput) (int32, error) {
	row, err := r.queries.ProcessMultiSupplierFragmentation(ctx, db.ProcessMultiSupplierFragmentationParams{
		TradeNames: indicatormodel.DirectAwardTradeMethods(),
		MinSum:     input.MinSum,
		MaxSum:     input.MaxSum,
	})
	if err != nil {
		return 0, fmt.Errorf("process multi-supplier fragmentation: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) ProcessPaymentWithoutAct(ctx context.Context, input indicatormodel.PaymentWithoutActProcessInput) (int32, error) {
	row, err := r.queries.ProcessPaymentWithoutAct(ctx, db.ProcessPaymentWithoutActParams{
		MinCellContracts:     input.MinCellContracts,
		ActCoverageThreshold: input.ActCoverageThreshold,
		MinimumContractSum:   input.MinimumContractSum,
		EarlyPaymentDays:     input.EarlyPaymentDays,
		PaidShareThreshold:   input.PaidShareThreshold,
	})
	if err != nil {
		return 0, fmt.Errorf("process payments without acts: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) ProcessSharedSupplierContacts(ctx context.Context) (int32, error) {
	row, err := r.queries.ProcessSharedSupplierContacts(ctx)
	if err != nil {
		return 0, fmt.Errorf("process shared supplier contacts: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) ProcessAnomalousPrepayments(ctx context.Context, input indicatormodel.AnomalousPrepaymentProcessInput) (int32, error) {
	row, err := r.queries.ProcessAnomalousPrepayments(ctx, db.ProcessAnomalousPrepaymentsParams{
		MinGroupSize:           input.MinGroupSize,
		MinimumPrepayment:      input.MinimumPrepayment,
		EarlyPaymentDays:       input.EarlyPaymentDays,
		MinimumRobustDeviation: input.MinimumRobustDeviation,
	})
	if err != nil {
		return 0, fmt.Errorf("process anomalous prepayments: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) LastUpdated(ctx context.Context, indicator string) (*time.Time, error) {
	var value pgtype.Timestamptz
	var err error
	switch indicator {
	case indicatormodel.KeySeasonalYearEndSpike:
		value, err = r.queries.GetSeasonalYearEndSpikeLastUpdated(ctx)
	case indicatormodel.KeyDuplicatePlanCosts:
		value, err = r.queries.GetDuplicatePlanCostsLastUpdated(ctx)
	case indicatormodel.KeyUnitQuantityAnomalies:
		value, err = r.queries.GetUnitQuantityAnomaliesLastUpdated(ctx)
	case indicatormodel.KeyDirectAwardConcentration:
		value, err = r.queries.GetDirectAwardConcentrationLastUpdated(ctx)
	case indicatormodel.KeyRepeatedNeed:
		value, err = r.queries.GetRepeatedNeedLastUpdated(ctx)
	case indicatormodel.KeyMultiSupplierFragmentation:
		value, err = r.queries.GetMultiSupplierFragmentationLastUpdated(ctx)
	case indicatormodel.KeyPaymentWithoutAct:
		value, err = r.queries.GetPaymentWithoutActLastUpdated(ctx)
	case indicatormodel.KeySharedSupplierContacts:
		value, err = r.queries.GetSharedSupplierContactsLastUpdated(ctx)
	case indicatormodel.KeyAnomalousPrepayment:
		value, err = r.queries.GetAnomalousPrepaymentLastUpdated(ctx)
	default:
		return nil, fmt.Errorf("unsupported risk indicator %q", indicator)
	}
	if err != nil {
		return nil, fmt.Errorf("get %s last updated: %w", indicator, err)
	}
	return sqlcutil.TimestamptzPtr(value), nil
}

func company(bin, name, fullName, nameKK, fullNameKK string) indicatormodel.CompanyIdentity {
	return indicatormodel.CompanyIdentity{BIN: bin, Name: name, FullName: fullName, NameKK: nameKK, FullNameKK: fullNameKK}
}
func mapUnit(id int64, evidence []byte, contractID, contractPlanID int64, customerBIN, customerName, customerFullName, customerNameKK, customerFullNameKK, supplierBIN, supplierName, supplierFullName, supplierNameKK, supplierFullNameKK string, year, regionID int32, code string, name *string, unit string, quantity, amount, unitPrice, avg, stddev, zscore float64, groupSize int32) indicatormodel.UnitQuantityAnomaly {
	return indicatormodel.UnitQuantityAnomaly{ID: id, Evidence: evidence, ContractID: contractID, ContractPlanID: contractPlanID, Customer: company(customerBIN, customerName, customerFullName, customerNameKK, customerFullNameKK), Supplier: company(supplierBIN, supplierName, supplierFullName, supplierNameKK, supplierFullNameKK), Year: year, RegionID: regionID, RefEnstruCode: code, RefEnstruName: name, RefUnitsCode: unit, Quantity: quantity, Amount: amount, UnitPrice: unitPrice, GroupAvgUnitPrice: avg, GroupStddevUnitPrice: stddev, Zscore: zscore, GroupSize: groupSize}
}

func riskSearch(bin, name *string) *string {
	if bin != nil && *bin != "" {
		return bin
	}
	return name
}
