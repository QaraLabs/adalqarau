package minimal_dumping

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/sqlcutil"
	"github.com/samber/lo"
)

func (r *Repository) GetMinimalDumpingContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.MinimalDumpingContract, error) {
	const op = "minimal_dumping.Repository.GetMinimalDumpingContracts"

	params := buildMinimalDumpingContractsParams(filter)

	var contracts []analysis.MinimalDumpingContract
	if filter.IsFetchAll {
		rows, err := r.queries.GetMinimalDumpingContractsAll(
			ctx,
			db.GetMinimalDumpingContractsAllParams{
				Status:          params.Status,
				Year:            params.Year,
				RegionIds:       params.RegionIds,
				TradeMethodName: params.TradeMethodName,
				CustomerSearch:  params.CustomerSearch,
				SupplierSearch:  params.SupplierSearch,
				IDSearch:        params.IDSearch,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapMinimalDumpingContractsAll(rows)
	} else {
		rows, err := r.queries.GetMinimalDumpingContracts(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapMinimalDumpingContracts(rows)
	}

	return contracts, nil
}

func buildMinimalDumpingContractsParams(
	filter export.GetIndicatorFilter,
) db.GetMinimalDumpingContractsParams {
	sortField, sortAsc := sqlcutil.SelectSort(filter.SortCriteria, map[string]string{
		"id":                 "id",
		"customer_bin":       "customer_bin",
		"supplier_bin":       "supplier_bin",
		"status":             "status",
		"dumping_percentage": "dumping_percentage",
		"total_planned_sum":  "total_planned_sum",
	})

	return db.GetMinimalDumpingContractsParams{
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

func mapMinimalDumpingContracts(
	rows []db.GetMinimalDumpingContractsRow,
) []analysis.MinimalDumpingContract {
	contracts := make([]analysis.MinimalDumpingContract, 0, len(rows))
	for _, row := range rows {
		contract := analysis.MinimalDumpingContract{}
		contract.DumpingContractBase.ID = row.ID
		contract.DumpingContractBase.DumpingPercentage = row.DumpingPercentage
		contract.DumpingContractBase.TotalPlannedSum = row.TotalPlannedSum
		contract.DumpingContractBase.TotalContractSum = row.TotalContractSum
		contract.DumpingContractBase.FaktTradeName = row.FaktTradeName
		contract.DumpingContractBase.CustomerBIN = row.CustomerBin
		contract.DumpingContractBase.SupplierBIN = row.SupplierBin
		contract.DumpingContractBase.RegionID = int(row.RegionID)
		contract.DumpingContractBase.Year = int(row.Year)
		contract.DumpingContractBase.Status = int(row.Status)
		if row.Reason != nil {
			contract.DumpingContractBase.Reason = *row.Reason
		}
		contract.DumpingContractBase.AssignedTo = row.AssignedTo
		contract.DumpingContractBase.AssignedToName = row.AssignedToName
		contract.DumpingContractBase.CreatedAt = row.CreatedAt.Time
		contract.DumpingContractBase.LastContractDate = sqlcutil.AnyStringOrNil(
			row.LastContractDate,
		)
		contract.DumpingContractBase.Customer = company.Company{
			BIN:    row.CustomerBin,
			NameRu: row.CustomerName,
		}
		contract.DumpingContractBase.Supplier = company.Company{
			BIN:    row.SupplierBin,
			NameRu: row.SupplierName,
		}
		contracts = append(contracts, contract)
	}

	return contracts
}

func mapMinimalDumpingContractsAll(
	rows []db.GetMinimalDumpingContractsAllRow,
) []analysis.MinimalDumpingContract {
	contracts := make([]analysis.MinimalDumpingContract, 0, len(rows))
	for _, row := range rows {
		contract := analysis.MinimalDumpingContract{}
		contract.DumpingContractBase.ID = row.ID
		contract.DumpingContractBase.DumpingPercentage = row.DumpingPercentage
		contract.DumpingContractBase.TotalPlannedSum = row.TotalPlannedSum
		contract.DumpingContractBase.TotalContractSum = row.TotalContractSum
		contract.DumpingContractBase.FaktTradeName = row.FaktTradeName
		contract.DumpingContractBase.CustomerBIN = row.CustomerBin
		contract.DumpingContractBase.SupplierBIN = row.SupplierBin
		contract.DumpingContractBase.RegionID = int(row.RegionID)
		contract.DumpingContractBase.Year = int(row.Year)
		contract.DumpingContractBase.Status = int(row.Status)
		if row.Reason != nil {
			contract.DumpingContractBase.Reason = *row.Reason
		}
		contract.DumpingContractBase.AssignedTo = row.AssignedTo
		contract.DumpingContractBase.AssignedToName = row.AssignedToName
		contract.DumpingContractBase.CreatedAt = row.CreatedAt.Time
		contract.DumpingContractBase.LastContractDate = sqlcutil.AnyStringOrNil(
			row.LastContractDate,
		)
		contract.DumpingContractBase.Customer = company.Company{
			BIN:    row.CustomerBin,
			NameRu: row.CustomerName,
		}
		contract.DumpingContractBase.Supplier = company.Company{
			BIN:    row.SupplierBin,
			NameRu: row.SupplierName,
		}
		contracts = append(contracts, contract)
	}

	return contracts
}

func (r *Repository) GetTotalMinimalDumpingContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "minimal_dumping.Repository.GetTotalMinimalDumpingContractsCount"

	count, err := r.queries.CountMinimalDumpingContracts(ctx, db.CountMinimalDumpingContractsParams{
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

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "minimal_dumping.Repository.GetAvailableYears"

	years, err := r.queries.GetAvailableYearsMinimalDumping(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return years, nil
}

func (r *Repository) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "minimal_dumping.Repository.GetAvailableFaktTradeMethods"

	methods, err := r.queries.GetAvailableTradeMethodsMinimalDumping(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return methods, nil
}
