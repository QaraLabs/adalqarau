package partnershipintensity

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (r *Repository) GetPartnershipContracts(
	ctx context.Context,
	customerBIN string,
	supplierBIN string,
	year int32,
	regions []int32,
	limit int32,
	offset int32,
) ([]contract.Contract, int64, error) {
	const op = "service.Service.GetPartnershipContracts"

	params := db.ListPartnershipContractsParams{
		CustomerBin: customerBIN,
		SupplierBin: supplierBIN,
		Year:        year,
		RegionIds:   regions,
		LimitCount:  limit,
		OffsetCount: offset,
	}

	rows, err := r.queries.ListPartnershipContracts(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: list partnership contracts: %w", op, err)
	}

	total, err := r.queries.CountPartnershipContracts(
		ctx,
		db.CountPartnershipContractsParams{
			CustomerBin: customerBIN,
			SupplierBin: supplierBIN,
			Year:        year,
			RegionIds:   regions,
		},
	)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: count partnership contracts: %w", op, err)
	}

	return mapPartnershipContracts(rows), total, nil
}

func mapPartnershipContracts(rows []db.ListPartnershipContractsRow) []contract.Contract {
	contracts := make([]contract.Contract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, contract.Contract{
			ID:             row.ID,
			ContractSum:    row.ContractSum,
			FaktSum:        row.FaktSum,
			RootID:         row.RootID,
			ParentID:       row.ParentID,
			CustomerBIN:    row.CustomerBin,
			SupplierBIN:    row.SupplierBin,
			CrDate:         stringFromAny(row.Crdate),
			LastUpdateDate: stringFromAny(row.LastUpdateDate),
			FinYear:        int(row.FinYear),
			FaktTradeName:  row.FaktTradeName,
		})
	}
	return contracts
}
