package contract

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/sqlcutil"
	"github.com/samber/lo"
)

func (r *Repository) GetContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]contractmodel.Contract, int, error) {
	const op = "contract.Repository.GetContracts"

	total, err := r.getContractsCount(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	params := buildGetContractsParams(filter)

	var contracts []contractmodel.Contract
	if filter.IsFetchAll {
		rows, queryErr := r.queries.GetContractsAll(ctx, db.GetContractsAllParams{
			RegionIds:       params.RegionIds,
			Year:            params.Year,
			TradeMethodName: params.TradeMethodName,
		})
		if queryErr != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, queryErr)
		}
		contracts = mapContractsAll(rows)
	} else {
		rows, queryErr := r.queries.GetContracts(ctx, params)
		if queryErr != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, queryErr)
		}
		contracts = mapContracts(rows)
	}

	return contracts, total, nil
}

func buildGetContractsParams(filter export.GetIndicatorFilter) db.GetContractsParams {
	sortField, sortAsc := sqlcutil.SelectSort(filter.SortCriteria, map[string]string{
		"id":           "id",
		"customer_bin": "customer_bin",
		"supplier_bin": "supplier_bin",
		"fin_year":     "fin_year",
	})

	return db.GetContractsParams{
		RegionIds:       filter.Regions.ToInt32s(),
		Year:            lo.EmptyableToPtr(filter.Year),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
		SortField:       sortField,
		SortAsc:         sortAsc,
		OffsetCount:     filter.Offset,
		LimitCount:      filter.Limit,
	}
}

func (r *Repository) getContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int, error) {
	const op = "contract.Repository.getContractsCount"

	total, err := r.queries.CountContracts(ctx, db.CountContractsParams{
		RegionIds:       filter.Regions.ToInt32s(),
		Year:            lo.EmptyableToPtr(filter.Year),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return int(total), nil
}

func mapContracts(rows []db.GetContractsRow) []contractmodel.Contract {
	contracts := make([]contractmodel.Contract, 0, len(rows))
	for _, row := range rows {
		contracts = append(
			contracts,
			mapContract(
				row.ID,
				row.ContractNumberSys,
				row.Crdate,
				row.LastUpdateDate,
				row.ContractSum,
				row.FaktSum,
				row.RootID,
				row.ParentID,
				row.FinYear,
				row.CustomerBin,
				row.SupplierBin,
				row.CustomerLegalAddress,
				row.SupplierLegalAddress,
				row.RegionID,
				row.FaktTradeName,
				row.FaktTradeNameKk,
			),
		)
	}

	return contracts
}

func mapContractsAll(rows []db.GetContractsAllRow) []contractmodel.Contract {
	contracts := make([]contractmodel.Contract, 0, len(rows))
	for _, row := range rows {
		contracts = append(
			contracts,
			mapContract(
				row.ID,
				row.ContractNumberSys,
				row.Crdate,
				row.LastUpdateDate,
				row.ContractSum,
				row.FaktSum,
				row.RootID,
				row.ParentID,
				row.FinYear,
				row.CustomerBin,
				row.SupplierBin,
				row.CustomerLegalAddress,
				row.SupplierLegalAddress,
				row.RegionID,
				row.FaktTradeName,
				row.FaktTradeNameKk,
			),
		)
	}

	return contracts
}

func mapContract(
	id int64,
	contractNumberSys string,
	crdate string,
	lastUpdateDate string,
	contractSum float64,
	faktSum float64,
	rootID int64,
	parentID int64,
	finYear int32,
	customerBin string,
	supplierBin string,
	customerLegalAddress string,
	supplierLegalAddress string,
	regionID int32,
	faktTradeName string,
	faktTradeNameKk string,
) contractmodel.Contract {
	return contractmodel.Contract{
		ID:                   id,
		ContractNumberSys:    contractNumberSys,
		CrDate:               crdate,
		LastUpdateDate:       lastUpdateDate,
		ContractSum:          contractSum,
		FaktSum:              faktSum,
		RootID:               rootID,
		ParentID:             parentID,
		FinYear:              int(finYear),
		CustomerBIN:          customerBin,
		SupplierBIN:          supplierBin,
		CustomerLegalAddress: customerLegalAddress,
		SupplierLegalAddress: supplierLegalAddress,
		RegionID:             regionID,
		FaktTradeName:        faktTradeName,
		FaktTradeNameKk:      faktTradeNameKk,
	}
}
