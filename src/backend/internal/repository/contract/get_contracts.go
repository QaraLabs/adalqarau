package contract

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
	"github.com/samber/lo"
)

func (r *Repository) GetContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]contract.Contract, int, error) {
	const op = "contract.Service.GetContracts"

	total, err := r.queries.CountContracts(ctx, db.CountContractsParams{
		RegionIds:       filter.Regions.ToInt32s(),
		Year:            lo.EmptyableToPtr(filter.Year),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	params := buildGetContractsParams(filter)
	if filter.IsFetchAll {
		rows, queryErr := r.queries.GetContractsAll(ctx, db.GetContractsAllParams{
			RegionIds:       params.RegionIds,
			Year:            params.Year,
			TradeMethodName: params.TradeMethodName,
		})
		if queryErr != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, queryErr)
		}
		return mapContractsAll(rows), int(total), nil
	}

	rows, queryErr := r.queries.GetContracts(ctx, params)
	if queryErr != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, queryErr)
	}

	return mapContracts(rows), int(total), nil
}

func (r *Repository) ListContractsExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]contract.Contract, error) {
	rows, err := r.queries.ListContractsExportBatch(ctx, db.ListContractsExportBatchParams{
		AfterID:         afterID,
		RegionIds:       filter.Regions.ToInt32s(),
		Year:            lo.EmptyableToPtr(filter.Year),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
		LimitCount:      limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list contracts export batch: %w", err)
	}
	contracts := make([]contract.Contract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, mapContract(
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
		))
	}
	return contracts, nil
}

func (r *Repository) ListContractPaymentsExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterContractID int64,
	afterPayDate string,
	limit int32,
) ([]contract.Payment, error) {
	rows, err := r.queries.ListContractPaymentsExportBatch(
		ctx,
		db.ListContractPaymentsExportBatchParams{
			AfterContractID: afterContractID,
			AfterPayDate:    afterPayDate,
			RegionIds:       filter.Regions.ToInt32s(),
			Year:            lo.EmptyableToPtr(filter.Year),
			TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
			LimitCount:      limit,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("list contract payments export batch: %w", err)
	}
	payments := make([]contract.Payment, 0, len(rows))
	for _, row := range rows {
		payments = append(payments, contract.Payment{
			ContractID: row.ContractID,
			PayDate:    row.PayDate,
			PaySum:     row.PaySum,
		})
	}
	return payments, nil
}

func (r *Repository) GetContractPayments(
	ctx context.Context,
) ([]contract.Payment, int, error) {
	const op = "contract.Service.GetContractPayments"

	rows, err := r.queries.ListContractPayments(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	payments := make([]contract.Payment, 0, len(rows))
	for _, row := range rows {
		payments = append(payments, contract.Payment{
			ContractID: row.ContractID,
			PayDate:    row.PayDate,
			PaySum:     row.PaySum,
		})
	}

	return payments, len(payments), nil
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

func mapContracts(rows []db.GetContractsRow) []contract.Contract {
	contracts := make([]contract.Contract, 0, len(rows))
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

func mapContractsAll(rows []db.GetContractsAllRow) []contract.Contract {
	contracts := make([]contract.Contract, 0, len(rows))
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
) contract.Contract {
	return contract.Contract{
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
