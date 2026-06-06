package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/sqlcutil"
	"github.com/samber/lo"
)

func (r *Repository) GetProblematicContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ProblematicContract, error) {
	const op = "repository.Repository.GetProblematicContracts"

	params := buildProblematicContractsParams(filter)

	var contracts []analysis.ProblematicContract
	if filter.IsFetchAll {
		rows, err := r.queries.GetProblematicContractsAll(ctx, db.GetProblematicContractsAllParams{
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
		contracts = mapProblematicContractsAll(rows)
	} else {
		rows, err := r.queries.GetProblematicContracts(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapProblematicContracts(rows)
	}

	return contracts, nil
}

func buildProblematicContractsParams(
	filter export.GetIndicatorFilter,
) db.GetProblematicContractsParams {
	sortField, sortAsc := sqlcutil.SelectSort(filter.SortCriteria, map[string]string{
		"id":           "id",
		"pay_sum":      "pay_sum",
		"customer_bin": "customer_bin",
		"supplier_bin": "supplier_bin",
		"status":       "status",
	})

	return db.GetProblematicContractsParams{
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

func mapProblematicContracts(rows []db.GetProblematicContractsRow) []analysis.ProblematicContract {
	contracts := make([]analysis.ProblematicContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, analysis.ProblematicContract{
			ID:                row.ID,
			ContractNumberSys: row.ContractNumberSys,
			CrDate:            row.PcCrdate,
			PayDate:           row.PcPayDate,
			PaySum:            row.PaySum,
			ActTypes:          row.ActTypes,
			CustomerBIN:       row.CustomerBin,
			SupplierBIN:       row.SupplierBin,
			FaktTradeName:     row.FaktTradeName,
			Status:            common.IndicatorStatus(row.Status),
			Reason:            row.Reason,
			AssignedTo:        row.AssignedTo,
			AssignedToName:    row.AssignedToName,
			LastContractDate:  sqlcutil.AnyStringOrNil(row.LastContractDate),
		})
	}

	return contracts
}

func mapProblematicContractsAll(
	rows []db.GetProblematicContractsAllRow,
) []analysis.ProblematicContract {
	contracts := make([]analysis.ProblematicContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, analysis.ProblematicContract{
			ID:                row.ID,
			ContractNumberSys: row.ContractNumberSys,
			CrDate:            row.PcCrdate,
			PayDate:           row.PcPayDate,
			PaySum:            row.PaySum,
			ActTypes:          row.ActTypes,
			CustomerBIN:       row.CustomerBin,
			SupplierBIN:       row.SupplierBin,
			FaktTradeName:     row.FaktTradeName,
			Status:            common.IndicatorStatus(row.Status),
			Reason:            row.Reason,
			AssignedTo:        row.AssignedTo,
			AssignedToName:    row.AssignedToName,
			LastContractDate:  sqlcutil.AnyStringOrNil(row.LastContractDate),
		})
	}

	return contracts
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "repository.Repository.GetAvailableYears"

	years, err := r.queries.GetAvailableYearsAcceleratedPayments(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return years, nil
}

func (r *Repository) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "repository.Repository.GetAvailableFaktTradeMethods"

	methods, err := r.queries.GetAvailableTradeMethodsAcceleratedPayments(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return methods, nil
}

func (r *Repository) GetTotalProblematicContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "repository.Repository.GetTotalProblematicContractsCount"

	count, err := r.queries.CountProblematicContracts(ctx, db.CountProblematicContractsParams{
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
