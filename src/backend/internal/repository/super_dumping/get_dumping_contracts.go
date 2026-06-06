package super_dumping

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/sqlcutil"
	"github.com/samber/lo"
)

func (r *Repository) GetDumpingContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.DumpingContract, error) {
	const op = "super_dumping.Repository.GetDumpingContracts"

	params := buildDumpingContractsParams(filter)

	var contracts []analysis.DumpingContract
	if filter.IsFetchAll {
		rows, err := r.queries.GetDumpingContractsAll(ctx, db.GetDumpingContractsAllParams{
			Status:          params.Status,
			Year:            params.Year,
			RegionIds:       params.RegionIds,
			TradeMethodName: params.TradeMethodName,
			CustomerSearch:  params.CustomerSearch,
			SupplierSearch:  params.SupplierSearch,
			IDSearch:        params.IDSearch,
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapDumpingContractsAll(rows)
	} else {
		rows, err := r.queries.GetDumpingContracts(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapDumpingContracts(rows)
	}

	return contracts, nil
}

func buildDumpingContractsParams(filter export.GetIndicatorFilter) db.GetDumpingContractsParams {
	sortField, sortAsc := sqlcutil.SelectSort(filter.SortCriteria, map[string]string{
		"id":                 "id",
		"customer_bin":       "customer_bin",
		"supplier_bin":       "supplier_bin",
		"status":             "status",
		"dumping_percentage": "dumping_percentage",
		"total_planned_sum":  "total_planned_sum",
	})

	return db.GetDumpingContractsParams{
		Status:          lo.EmptyableToPtr(filter.Status),
		Year:            lo.EmptyableToPtr(filter.Year),
		RegionIds:       filter.Regions.ToInt32s(),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
		CustomerSearch:  lo.EmptyableToPtr(filter.SearchText.Customer),
		SupplierSearch:  lo.EmptyableToPtr(filter.SearchText.Supplier),
		IDSearch:        lo.EmptyableToPtr(filter.SearchText.ID),
		SortField:       sortField,
		SortAsc:         sortAsc,
		OffsetCount:     filter.Offset,
		LimitCount:      filter.Limit,
	}
}

func mapDumpingContracts(rows []db.GetDumpingContractsRow) []analysis.DumpingContract {
	contracts := make([]analysis.DumpingContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, analysis.DumpingContract{
			DumpingContractBase: analysis.DumpingContractBase{
				ID:                row.ID,
				DumpingPercentage: row.DumpingPercentage,
				TotalPlannedSum:   row.TotalPlannedSum,
				TotalContractSum:  row.TotalContractSum,
				FaktTradeName:     row.FaktTradeName,
				CustomerBIN:       row.CustomerBin,
				SupplierBIN:       row.SupplierBin,
				RegionID:          int(row.RegionID),
				Year:              int(row.Year),
				Status:            int(row.Status),
				Reason:            row.Reason,
				AssignedTo:        row.AssignedTo,
				AssignedToName:    row.AssignedToName,
				LastContractDate:  sqlcutil.AnyStringOrNil(row.LastContractDate),
			},
		})
	}

	return contracts
}

func mapDumpingContractsAll(rows []db.GetDumpingContractsAllRow) []analysis.DumpingContract {
	contracts := make([]analysis.DumpingContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, analysis.DumpingContract{
			DumpingContractBase: analysis.DumpingContractBase{
				ID:                row.ID,
				DumpingPercentage: row.DumpingPercentage,
				TotalPlannedSum:   row.TotalPlannedSum,
				TotalContractSum:  row.TotalContractSum,
				FaktTradeName:     row.FaktTradeName,
				CustomerBIN:       row.CustomerBin,
				SupplierBIN:       row.SupplierBin,
				RegionID:          int(row.RegionID),
				Year:              int(row.Year),
				Status:            int(row.Status),
				Reason:            row.Reason,
				AssignedTo:        row.AssignedTo,
				AssignedToName:    row.AssignedToName,
				LastContractDate:  sqlcutil.AnyStringOrNil(row.LastContractDate),
			},
		})
	}

	return contracts
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "super_dumping.Repository.GetAvailableYears"

	years, err := r.queries.GetAvailableYearsSuperDumping(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return years, nil
}

func (r *Repository) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "super_dumping.Repository.GetAvailableFaktTradeMethods"

	methods, err := r.queries.GetAvailableTradeMethodsSuperDumping(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return methods, nil
}

func (r *Repository) GetTotalDumpingContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "super_dumping.Repository.GetTotalDumpingContractsCount"

	count, err := r.queries.CountDumpingContracts(ctx, db.CountDumpingContractsParams{
		Status:          lo.EmptyableToPtr(filter.Status),
		Year:            lo.EmptyableToPtr(filter.Year),
		RegionIds:       filter.Regions.ToInt32s(),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
		CustomerSearch:  lo.EmptyableToPtr(filter.SearchText.Customer),
		SupplierSearch:  lo.EmptyableToPtr(filter.SearchText.Supplier),
		IDSearch:        lo.EmptyableToPtr(filter.SearchText.ID),
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}
