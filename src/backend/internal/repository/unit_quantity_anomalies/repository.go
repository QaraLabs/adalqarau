package unitquantityanomalies

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

type Repository struct{ queries Queries }

func NewRepository(queries Queries) *Repository { return &Repository{queries: queries} }

func (r *Repository) ListYears(ctx context.Context) ([]int32, error) {
	years, err := r.queries.ListUnitQuantityAnomalyYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("list unit quantity anomaly years: %w", err)
	}
	return years, nil
}

func (r *Repository) List(
	ctx context.Context,
	f indicatormodel.RiskListFilter,
) ([]indicatormodel.UnitQuantityAnomaly, int64, error) {
	params := db.ListUnitQuantityAnomaliesParams{
		YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs,
		TradeMethodNames: f.TradeMethods, TruCode: f.TruCode,
		CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch),
		SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearchID: f.IDSearchID,
		IDSearchText: f.IDSearch, ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID,
		SortField: f.SortField, SortAsc: f.SortAsc, OffsetCount: f.Offset, LimitCount: f.Limit,
	}
	rows, err := r.queries.ListUnitQuantityAnomalies(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list unit quantity anomalies: %w", err)
	}
	count, err := r.queries.CountUnitQuantityAnomalies(ctx, db.CountUnitQuantityAnomaliesParams{
		YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs,
		TradeMethodNames: f.TradeMethods, TruCode: f.TruCode,
		CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch),
		SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearchID: f.IDSearchID,
		IDSearchText: f.IDSearch, ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count unit quantity anomalies: %w", err)
	}
	items := make([]indicatormodel.UnitQuantityAnomaly, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapUnit(
			row.ID, row.Evidence, row.ContractID, row.ContractPlanID,
			row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk,
			row.CustomerFullNameKk, row.SupplierBin, row.SupplierName, row.SupplierFullName,
			row.SupplierNameKk, row.SupplierFullNameKk, row.Year, row.RegionID,
			row.RefEnstruCode, row.RefEnstruName, row.RefUnitsCode, row.Quantity, row.Amount,
			row.UnitPrice, row.GroupAvgUnitPrice, row.GroupStddevUnitPrice, row.Zscore, row.GroupSize,
		))
	}
	return items, count, nil
}

func (r *Repository) GetComparison(
	ctx context.Context,
	anomalyID int64,
	page, limit int32,
	regionIDs []int32,
) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int64, error) {
	row, err := r.queries.GetUnitQuantityAnomalyForComparison(
		ctx,
		db.GetUnitQuantityAnomalyForComparisonParams{AnomalyID: anomalyID, RegionIds: regionIDs},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return indicatormodel.UnitQuantityAnomaly{}, nil, 0,
				fmt.Errorf("%w: %v", indicatormodel.ErrRiskIndicatorNotFound, err)
		}
		return indicatormodel.UnitQuantityAnomaly{}, nil, 0,
			fmt.Errorf("get unit quantity anomaly: %w", err)
	}
	anomaly := mapUnit(
		row.ID, row.Evidence, row.ContractID, row.ContractPlanID,
		row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk,
		row.CustomerFullNameKk, row.SupplierBin, row.SupplierName, row.SupplierFullName,
		row.SupplierNameKk, row.SupplierFullNameKk, row.Year, row.RegionID,
		row.RefEnstruCode, row.RefEnstruName, row.RefUnitsCode, row.Quantity, row.Amount,
		row.UnitPrice, row.GroupAvgUnitPrice, row.GroupStddevUnitPrice, row.Zscore, row.GroupSize,
	)
	total := int64(row.GroupSize)
	if regionIDs != nil {
		total, err = r.queries.CountUnitQuantityAnomalyComparison(
			ctx,
			db.CountUnitQuantityAnomalyComparisonParams{
				RefEnstruCode: row.RefEnstruCode, RefUnitsCode: row.RefUnitsCode,
				Year: row.Year, RegionIds: regionIDs,
			},
		)
		if err != nil {
			return indicatormodel.UnitQuantityAnomaly{}, nil, 0,
				fmt.Errorf("count comparison positions: %w", err)
		}
	}
	rows, err := r.queries.ListUnitQuantityAnomalyComparison(
		ctx,
		db.ListUnitQuantityAnomalyComparisonParams{
			TargetContractPlanID: row.ContractPlanID, TargetContractID: row.ContractID,
			RefEnstruCode: row.RefEnstruCode, RefUnitsCode: row.RefUnitsCode, Year: row.Year,
			RegionIds: regionIDs, OffsetCount: (int64(page) - 1) * int64(limit),
			LimitCount: int64(limit),
		},
	)
	if err != nil {
		return indicatormodel.UnitQuantityAnomaly{}, nil, 0,
			fmt.Errorf("list comparison positions: %w", err)
	}
	positions := make([]indicatormodel.UnitQuantityComparisonPosition, 0, len(rows))
	for _, item := range rows {
		positions = append(positions, indicatormodel.UnitQuantityComparisonPosition{
			ContractID: item.ContractID, ContractPlanID: item.ContractPlanID,
			Customer: company(item.CustomerBin, item.CustomerName, item.CustomerFullName, item.CustomerNameKk, item.CustomerFullNameKk),
			Supplier: company(item.SupplierBin, item.SupplierName, item.SupplierFullName, item.SupplierNameKk, item.SupplierFullNameKk),
			RegionID: item.RegionID, Year: item.Year, RefEnstruCode: item.RefEnstruCode,
			RefEnstruName: item.RefEnstruName, RefUnitsCode: item.RefUnitsCode,
			Quantity: item.Quantity, Amount: item.Amount, UnitPrice: item.UnitPrice,
			Suspicious: item.Suspicious,
		})
	}
	return anomaly, positions, total, nil
}

func (r *Repository) Process(
	ctx context.Context,
	input indicatormodel.UnitQuantityProcessInput,
) (int32, error) {
	row, err := r.queries.ProcessUnitQuantityAnomalies(ctx, db.ProcessUnitQuantityAnomaliesParams{
		MinGroupSize: input.MinGroupSize, ZscoreThreshold: input.ZscoreThreshold,
	})
	if err != nil {
		return 0, fmt.Errorf("process unit quantity anomalies: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) LastUpdated(ctx context.Context) (*time.Time, error) {
	value, err := r.queries.GetUnitQuantityAnomaliesLastUpdated(ctx)
	if err != nil {
		return nil, fmt.Errorf("get unit quantity anomalies last updated: %w", err)
	}
	return sqlcutil.TimestamptzPtr(value), nil
}

func company(bin, name, fullName, nameKK, fullNameKK string) indicatormodel.CompanyIdentity {
	return indicatormodel.CompanyIdentity{
		BIN: bin, Name: name, FullName: fullName, NameKK: nameKK, FullNameKK: fullNameKK,
	}
}

func mapUnit(
	id int64,
	evidence []byte,
	contractID, contractPlanID int64,
	customerBIN, customerName, customerFullName, customerNameKK, customerFullNameKK string,
	supplierBIN, supplierName, supplierFullName, supplierNameKK, supplierFullNameKK string,
	year, regionID int32,
	code string,
	name *string,
	unit string,
	quantity, amount, unitPrice, avg, stddev, zscore float64,
	groupSize int32,
) indicatormodel.UnitQuantityAnomaly {
	return indicatormodel.UnitQuantityAnomaly{
		ID: id, Evidence: evidence, ContractID: contractID, ContractPlanID: contractPlanID,
		Customer: company(customerBIN, customerName, customerFullName, customerNameKK, customerFullNameKK),
		Supplier: company(supplierBIN, supplierName, supplierFullName, supplierNameKK, supplierFullNameKK),
		Year:     year, RegionID: regionID, RefEnstruCode: code, RefEnstruName: name,
		RefUnitsCode: unit, Quantity: quantity, Amount: amount, UnitPrice: unitPrice,
		GroupAvgUnitPrice: avg, GroupStddevUnitPrice: stddev, Zscore: zscore,
		GroupSize: groupSize,
	}
}

func riskSearch(bin, name *string) *string {
	if bin != nil && *bin != "" {
		return bin
	}
	return name
}
