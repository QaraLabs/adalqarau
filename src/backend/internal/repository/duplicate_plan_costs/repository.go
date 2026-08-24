package duplicateplancosts

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

type Repository struct{ queries Queries }

func NewRepository(queries Queries) *Repository { return &Repository{queries: queries} }

func (r *Repository) ListYears(ctx context.Context) ([]int32, error) {
	years, err := r.queries.ListDuplicatePlanCostYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("list duplicate plan cost years: %w", err)
	}
	return years, nil
}

func (r *Repository) List(
	ctx context.Context,
	f indicatormodel.RiskListFilter,
) ([]indicatormodel.DuplicatePlanCost, int64, error) {
	params := db.ListDuplicatePlanCostsParams{
		YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs,
		TradeMethodNames: f.TradeMethods, TruCode: f.TruCode,
		CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch),
		SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearch: f.IDSearch,
		ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID, SortField: f.SortField,
		SortAsc: f.SortAsc, OffsetCount: f.Offset, LimitCount: f.Limit,
	}
	rows, err := r.queries.ListDuplicatePlanCosts(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list duplicate plan costs: %w", err)
	}
	count, err := r.queries.CountDuplicatePlanCosts(ctx, db.CountDuplicatePlanCostsParams{
		YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs,
		TradeMethodNames: f.TradeMethods, TruCode: f.TruCode,
		CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch),
		SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearch: f.IDSearch,
		ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count duplicate plan costs: %w", err)
	}
	items := make([]indicatormodel.DuplicatePlanCost, 0, len(rows))
	for _, row := range rows {
		items = append(items, indicatormodel.DuplicatePlanCost{
			ID: row.ID, Evidence: row.Evidence,
			Customer: company(row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk, row.CustomerFullNameKk),
			Supplier: company(row.SupplierBin, row.SupplierName, row.SupplierFullName, row.SupplierNameKk, row.SupplierFullNameKk),
			Year:     row.Year, RegionID: row.RegionID, RefEnstruCode: row.RefEnstruCode,
			RefEnstruName: row.RefEnstruName, RefUnitsCode: row.RefUnitsCode,
			DuplicateSum: row.DuplicateSum, DuplicateCount: row.DuplicateCount,
		})
	}
	return items, count, nil
}

func (r *Repository) Process(ctx context.Context, minDuplicateCount int32) (int32, error) {
	row, err := r.queries.ProcessDuplicatePlanCosts(ctx, minDuplicateCount)
	if err != nil {
		return 0, fmt.Errorf("process duplicate plan costs: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) LastUpdated(ctx context.Context) (*time.Time, error) {
	value, err := r.queries.GetDuplicatePlanCostsLastUpdated(ctx)
	if err != nil {
		return nil, fmt.Errorf("get duplicate plan costs last updated: %w", err)
	}
	return sqlcutil.TimestamptzPtr(value), nil
}

func company(bin, name, fullName, nameKK, fullNameKK string) indicatormodel.CompanyIdentity {
	return indicatormodel.CompanyIdentity{
		BIN: bin, Name: name, FullName: fullName, NameKK: nameKK, FullNameKK: fullNameKK,
	}
}

func riskSearch(bin, name *string) *string {
	if bin != nil && *bin != "" {
		return bin
	}
	return name
}
