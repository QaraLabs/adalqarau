package riskindicators

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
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
	case indicatormodel.FeatureSeasonalYearEndSpike:
		years, err = r.queries.ListSeasonalYearEndSpikeYears(ctx)
	case indicatormodel.FeatureDuplicatePlanCosts:
		years, err = r.queries.ListDuplicatePlanCostYears(ctx)
	case indicatormodel.FeatureUnitQuantityAnomalies:
		years, err = r.queries.ListUnitQuantityAnomalyYears(ctx)
	default:
		return nil, fmt.Errorf("unsupported risk indicator %q", indicator)
	}
	if err != nil {
		return nil, fmt.Errorf("list %s years: %w", indicator, err)
	}
	return years, nil
}

func (r *Repository) ListSeasonal(ctx context.Context, f indicatormodel.RiskListFilter) ([]indicatormodel.SeasonalYearEndSpikeRecord, int64, error) {
	params := db.ListSeasonalYearEndSpikesParams{Status: f.Status, Year: f.Year, RegionIds: f.RegionIDs, TradeMethodName: nil, CustomerSearch: f.CustomerSearch, SupplierSearch: f.SupplierSearch, IDSearch: f.IDSearch, SortField: f.SortField, SortAsc: f.SortAsc, OffsetCount: f.Offset, LimitCount: f.Limit}
	rows, err := r.queries.ListSeasonalYearEndSpikes(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list seasonal year-end spikes: %w", err)
	}
	count, err := r.queries.CountSeasonalYearEndSpikes(ctx, db.CountSeasonalYearEndSpikesParams{Status: f.Status, Year: f.Year, RegionIds: f.RegionIDs, TradeMethodName: nil, CustomerSearch: f.CustomerSearch, SupplierSearch: f.SupplierSearch, IDSearch: f.IDSearch})
	if err != nil {
		return nil, 0, fmt.Errorf("count seasonal year-end spikes: %w", err)
	}
	items := make([]indicatormodel.SeasonalYearEndSpikeRecord, 0, len(rows))
	for _, row := range rows {
		items = append(items, indicatormodel.SeasonalYearEndSpikeRecord{ID: row.ID, Evidence: row.Evidence, Customer: company(row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk, row.CustomerFullNameKk), Supplier: company(row.SupplierBin, row.SupplierName, row.SupplierFullName, row.SupplierNameKk, row.SupplierFullNameKk), Year: row.Year, RegionID: row.RegionID, TotalSum: row.TotalSum, DecemberSum: row.DecemberSum, DecemberShare: row.DecemberShare, ContractCount: row.ContractCount, Status: row.Status, Reason: row.Reason, AssignedTo: row.AssignedTo, AssignedToName: row.AssignedToName})
	}
	return items, count, nil
}

func (r *Repository) ListDuplicate(ctx context.Context, f indicatormodel.RiskListFilter) ([]indicatormodel.DuplicatePlanCost, int64, error) {
	params := db.ListDuplicatePlanCostsParams{Status: f.Status, Year: f.Year, RegionIds: f.RegionIDs, TradeMethodName: nil, TruCode: f.TruCode, CustomerSearch: f.CustomerSearch, SupplierSearch: f.SupplierSearch, IDSearch: f.IDSearch, SortField: f.SortField, SortAsc: f.SortAsc, OffsetCount: f.Offset, LimitCount: f.Limit}
	rows, err := r.queries.ListDuplicatePlanCosts(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list duplicate plan costs: %w", err)
	}
	count, err := r.queries.CountDuplicatePlanCosts(ctx, db.CountDuplicatePlanCostsParams{Status: f.Status, Year: f.Year, RegionIds: f.RegionIDs, TradeMethodName: nil, TruCode: f.TruCode, CustomerSearch: f.CustomerSearch, SupplierSearch: f.SupplierSearch, IDSearch: f.IDSearch})
	if err != nil {
		return nil, 0, fmt.Errorf("count duplicate plan costs: %w", err)
	}
	items := make([]indicatormodel.DuplicatePlanCost, 0, len(rows))
	for _, row := range rows {
		items = append(items, indicatormodel.DuplicatePlanCost{ID: row.ID, Evidence: row.Evidence, Customer: company(row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk, row.CustomerFullNameKk), Supplier: company(row.SupplierBin, row.SupplierName, row.SupplierFullName, row.SupplierNameKk, row.SupplierFullNameKk), Year: row.Year, RegionID: row.RegionID, RefEnstruCode: row.RefEnstruCode, RefEnstruName: row.RefEnstruName, RefUnitsCode: row.RefUnitsCode, DuplicateSum: row.DuplicateSum, DuplicateCount: row.DuplicateCount, Status: row.Status, Reason: row.Reason, AssignedTo: row.AssignedTo, AssignedToName: row.AssignedToName})
	}
	return items, count, nil
}

func (r *Repository) ListUnitQuantity(ctx context.Context, f indicatormodel.RiskListFilter) ([]indicatormodel.UnitQuantityAnomaly, int64, error) {
	params := db.ListUnitQuantityAnomaliesParams{Status: f.Status, Year: f.Year, RegionIds: f.RegionIDs, TradeMethodName: nil, TruCode: f.TruCode, CustomerSearch: f.CustomerSearch, SupplierSearch: f.SupplierSearch, IDSearchID: f.IDSearchID, IDSearchText: f.IDSearch, SortField: f.SortField, SortAsc: f.SortAsc, OffsetCount: f.Offset, LimitCount: f.Limit}
	rows, err := r.queries.ListUnitQuantityAnomalies(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list unit quantity anomalies: %w", err)
	}
	count, err := r.queries.CountUnitQuantityAnomalies(ctx, db.CountUnitQuantityAnomaliesParams{Status: f.Status, Year: f.Year, RegionIds: f.RegionIDs, TradeMethodName: nil, TruCode: f.TruCode, CustomerSearch: f.CustomerSearch, SupplierSearch: f.SupplierSearch, IDSearchID: f.IDSearchID, IDSearchText: f.IDSearch})
	if err != nil {
		return nil, 0, fmt.Errorf("count unit quantity anomalies: %w", err)
	}
	items := make([]indicatormodel.UnitQuantityAnomaly, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapUnit(row.ID, row.Evidence, row.ContractID, row.ContractPlanID, row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk, row.CustomerFullNameKk, row.SupplierBin, row.SupplierName, row.SupplierFullName, row.SupplierNameKk, row.SupplierFullNameKk, row.Year, row.RegionID, row.RefEnstruCode, row.RefEnstruName, row.RefUnitsCode, row.Quantity, row.Amount, row.UnitPrice, row.GroupAvgUnitPrice, row.GroupStddevUnitPrice, row.Zscore, row.GroupSize, row.Status, row.Reason, row.AssignedTo, row.AssignedToName))
	}
	return items, count, nil
}

func (r *Repository) GetUnitQuantityComparison(ctx context.Context, anomalyID int64, page, limit int32, regionIDs []int32) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int64, error) {
	row, err := r.queries.GetUnitQuantityAnomalyForComparison(ctx, db.GetUnitQuantityAnomalyForComparisonParams{AnomalyID: anomalyID, RegionIds: regionIDs})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return indicatormodel.UnitQuantityAnomaly{}, nil, 0, fmt.Errorf("%w: %v", indicatormodel.ErrRiskIndicatorNotFound, err)
		}
		return indicatormodel.UnitQuantityAnomaly{}, nil, 0, fmt.Errorf("get unit quantity anomaly: %w", err)
	}
	anomaly := mapUnit(row.ID, row.Evidence, row.ContractID, row.ContractPlanID, row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk, row.CustomerFullNameKk, row.SupplierBin, row.SupplierName, row.SupplierFullName, row.SupplierNameKk, row.SupplierFullNameKk, row.Year, row.RegionID, row.RefEnstruCode, row.RefEnstruName, row.RefUnitsCode, row.Quantity, row.Amount, row.UnitPrice, row.GroupAvgUnitPrice, row.GroupStddevUnitPrice, row.Zscore, row.GroupSize, row.Status, row.Reason, row.AssignedTo, row.AssignedToName)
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

func (r *Repository) Update(ctx context.Context, indicator string, u indicatormodel.RiskUpdate) error {
	inProgress, inReview := int32(common.InProgress), int32(common.InReview)
	created := pgtype.Timestamptz{Time: u.CreatedAt, Valid: true}
	var err error
	switch indicator {
	case indicatormodel.FeatureSeasonalYearEndSpike:
		err = r.queries.UpdateSeasonalYearEndSpikeStatus(ctx, db.UpdateSeasonalYearEndSpikeStatusParams{Indicator: indicatormodel.LegacyEventSeasonalYearEndSpike, EventStatus: u.Status, Login: u.Login, CreatedAt: created, Reason: u.Reason, Status: u.Status, InProgress: inProgress, AssignedTo: u.AssignedTo, InReview: inReview, ID: u.ID, E2eRunID: u.E2ERunID})
	case indicatormodel.FeatureDuplicatePlanCosts:
		err = r.queries.UpdateDuplicatePlanCostStatus(ctx, db.UpdateDuplicatePlanCostStatusParams{Indicator: indicatormodel.LegacyEventDuplicatePlanCosts, EventStatus: u.Status, Login: u.Login, CreatedAt: created, Reason: u.Reason, Status: u.Status, InProgress: inProgress, AssignedTo: u.AssignedTo, InReview: inReview, ID: u.ID, E2eRunID: u.E2ERunID})
	case indicatormodel.FeatureUnitQuantityAnomalies:
		err = r.queries.UpdateUnitQuantityAnomalyStatus(ctx, db.UpdateUnitQuantityAnomalyStatusParams{Indicator: indicatormodel.LegacyEventUnitQuantityAnomalies, EventStatus: u.Status, Login: u.Login, CreatedAt: created, Reason: u.Reason, Status: u.Status, InProgress: inProgress, AssignedTo: u.AssignedTo, InReview: inReview, ID: u.ID, E2eRunID: u.E2ERunID})
	default:
		return fmt.Errorf("unsupported risk indicator %q", indicator)
	}
	if err != nil {
		return fmt.Errorf("update %s: %w", indicator, err)
	}
	return nil
}

func (r *Repository) LastUpdated(ctx context.Context, indicator string) (*time.Time, error) {
	var value pgtype.Timestamptz
	var err error
	switch indicator {
	case indicatormodel.FeatureSeasonalYearEndSpike:
		value, err = r.queries.GetSeasonalYearEndSpikeLastUpdated(ctx)
	case indicatormodel.FeatureDuplicatePlanCosts:
		value, err = r.queries.GetDuplicatePlanCostsLastUpdated(ctx)
	case indicatormodel.FeatureUnitQuantityAnomalies:
		value, err = r.queries.GetUnitQuantityAnomaliesLastUpdated(ctx)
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
func mapUnit(id int64, evidence []byte, contractID, contractPlanID int64, customerBIN, customerName, customerFullName, customerNameKK, customerFullNameKK, supplierBIN, supplierName, supplierFullName, supplierNameKK, supplierFullNameKK string, year, regionID int32, code string, name *string, unit string, quantity, amount, unitPrice, avg, stddev, zscore float64, groupSize, status int32, reason, assignedTo, assignedToName *string) indicatormodel.UnitQuantityAnomaly {
	return indicatormodel.UnitQuantityAnomaly{ID: id, Evidence: evidence, ContractID: contractID, ContractPlanID: contractPlanID, Customer: company(customerBIN, customerName, customerFullName, customerNameKK, customerFullNameKK), Supplier: company(supplierBIN, supplierName, supplierFullName, supplierNameKK, supplierFullNameKK), Year: year, RegionID: regionID, RefEnstruCode: code, RefEnstruName: name, RefUnitsCode: unit, Quantity: quantity, Amount: amount, UnitPrice: unitPrice, GroupAvgUnitPrice: avg, GroupStddevUnitPrice: stddev, Zscore: zscore, GroupSize: groupSize, Status: status, Reason: reason, AssignedTo: assignedTo, AssignedToName: assignedToName}
}
