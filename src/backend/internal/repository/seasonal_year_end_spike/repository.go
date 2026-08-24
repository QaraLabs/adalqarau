package seasonalyearendspike

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

type Repository struct{ queries Queries }

func NewRepository(queries Queries) *Repository { return &Repository{queries: queries} }

func (r *Repository) ListYears(ctx context.Context) ([]int32, error) {
	years, err := r.queries.ListSeasonalYearEndSpikeYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("list seasonal year-end spike years: %w", err)
	}
	return years, nil
}

func (r *Repository) List(
	ctx context.Context,
	f indicatormodel.RiskListFilter,
) ([]indicatormodel.SeasonalYearEndSpikeRecord, int64, error) {
	params := db.ListSeasonalYearEndSpikesParams{
		YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs,
		TradeMethodNames: f.TradeMethods, CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch),
		SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearch: f.IDSearch,
		ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID, SortField: f.SortField,
		SortAsc: f.SortAsc, OffsetCount: f.Offset, LimitCount: f.Limit,
	}
	rows, err := r.queries.ListSeasonalYearEndSpikes(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list seasonal year-end spikes: %w", err)
	}
	count, err := r.queries.CountSeasonalYearEndSpikes(ctx, db.CountSeasonalYearEndSpikesParams{
		YearIds: f.Years, MonthIds: f.Months, RegionIds: f.RegionIDs,
		TradeMethodNames: f.TradeMethods, CustomerSearch: riskSearch(f.CustomerBIN, f.CustomerSearch),
		SupplierSearch: riskSearch(f.SupplierBIN, f.SupplierSearch), IDSearch: f.IDSearch,
		ContractIDSearch: f.ContractID, TenderIDSearch: f.TenderID,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count seasonal year-end spikes: %w", err)
	}
	items := make([]indicatormodel.SeasonalYearEndSpikeRecord, 0, len(rows))
	for _, row := range rows {
		items = append(items, indicatormodel.SeasonalYearEndSpikeRecord{
			ID: row.ID, Evidence: row.Evidence,
			Customer: company(row.CustomerBin, row.CustomerName, row.CustomerFullName, row.CustomerNameKk, row.CustomerFullNameKk),
			Supplier: company(row.SupplierBin, row.SupplierName, row.SupplierFullName, row.SupplierNameKk, row.SupplierFullNameKk),
			Year:     row.Year, RegionID: row.RegionID, TotalSum: row.TotalSum,
			DecemberSum: row.DecemberSum, DecemberShare: row.DecemberShare,
			ContractCount: row.ContractCount,
		})
	}
	return items, count, nil
}

func (r *Repository) Process(
	ctx context.Context,
	input indicatormodel.SeasonalProcessInput,
) (int32, error) {
	row, err := r.queries.ProcessSeasonalYearEndSpike(ctx, db.ProcessSeasonalYearEndSpikeParams{
		BusinessTimezone: input.BusinessTimezone,
		MinPaymentDate:   pgtype.Date{Time: input.MinPaymentDate, Valid: true},
		AsOfExclusive:    pgtype.Timestamptz{Time: input.AsOfExclusive, Valid: true},
		MinTotalSum:      input.MinTotalSum, MinPaymentCount: input.MinPaymentCount,
		DecemberShareThreshold: input.DecemberShareThreshold,
	})
	if err != nil {
		return 0, fmt.Errorf("process seasonal year-end spikes: %w", err)
	}
	return int32(row.ProcessedCount), nil
}

func (r *Repository) LastUpdated(ctx context.Context) (*time.Time, error) {
	value, err := r.queries.GetSeasonalYearEndSpikeLastUpdated(ctx)
	if err != nil {
		return nil, fmt.Errorf("get seasonal year-end spike last updated: %w", err)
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
