package contractsumincrease

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_sum_increase/v1"
	"github.com/samber/lo"
)

func toProtoContractDiff(diff analysis.ContractDiff) *pb.ContractSumIncrease {
	return &pb.ContractSumIncrease{
		Id:                     diff.ID,
		LastId:                 diff.LastID,
		FirstId:                diff.FirstID,
		ContractSumDiffPercent: lo.FromPtr(diff.ContractSumDiffPercent),
		Customer:               protomapping.ToProtoCustomer(diff.Customer),
		Supplier:               protomapping.ToProtoSupplier(diff.Supplier),
		ContractCount:          int32(diff.ContractCount),
		RegionId:               diff.RegionID,
		FaktTradeMethod:        diff.FaktTradeName,
		Year:                   diff.Year,
	}
}

func toProtoContractDiffs(diffs []analysis.ContractDiff) []*pb.ContractSumIncrease {
	if len(diffs) == 0 {
		return nil
	}

	result := make([]*pb.ContractSumIncrease, 0, len(diffs))
	for _, diff := range diffs {
		result = append(result, toProtoContractDiff(diff))
	}
	return result
}
