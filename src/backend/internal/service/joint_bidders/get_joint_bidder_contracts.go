package jointbidders

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (s *Service) GetJointBidderContracts(
	ctx context.Context,
	bins []string,
	year int32,
	regions []int32,
	limit int32,
	offset int32,
) ([]contract.Contract, int64, error) {
	const op = "joint_bidders.Service.GetJointBidderContracts"

	params := db.ListJointBidderContractsParams{
		Bins:        bins,
		Year:        year,
		RegionIds:   regions,
		LimitCount:  limit,
		OffsetCount: offset,
	}
	rows, err := s.queries.ListJointBidderContracts(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: list contracts: %w", op, err)
	}

	total, err := s.queries.CountJointBidderContracts(ctx, db.CountJointBidderContractsParams{
		Bins:      bins,
		Year:      year,
		RegionIds: regions,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("%s: count contracts: %w", op, err)
	}

	return mapJointBidderContracts(rows), total, nil
}

func mapJointBidderContracts(rows []db.ListJointBidderContractsRow) []contract.Contract {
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
