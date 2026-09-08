package jointbidders

import (
	"context"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (r *Repository) GetJointBidderContracts(
	ctx context.Context,
	bins []string,
	year int32,
	month *int32,
	regions []int32,
	limit int32,
	offset int32,
) ([]contract.Contract, int64, error) {
	const op = "joint_bidders.Service.GetJointBidderContracts"

	normalizedBins := normalizeJointBidderBins(bins)

	params := db.ListJointBidderContractsParams{
		Bins:        normalizedBins,
		Year:        year,
		Month:       month,
		RegionIds:   regions,
		LimitCount:  limit,
		OffsetCount: offset,
	}
	rows, err := r.queries.ListJointBidderContracts(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: list contracts: %w", op, err)
	}

	total, err := r.queries.CountJointBidderContracts(ctx, db.CountJointBidderContractsParams{
		Bins:      normalizedBins,
		Year:      year,
		Month:     month,
		RegionIds: regions,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("%s: count contracts: %w", op, err)
	}

	return mapJointBidderContracts(rows), total, nil
}

func normalizeJointBidderBins(bins []string) []string {
	normalized := make([]string, 0, len(bins))
	seen := make(map[string]struct{}, len(bins))

	for _, bin := range bins {
		bin = strings.TrimSpace(bin)
		if bin == "" {
			continue
		}
		if _, exists := seen[bin]; exists {
			continue
		}
		seen[bin] = struct{}{}
		normalized = append(normalized, bin)
	}

	return normalized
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
