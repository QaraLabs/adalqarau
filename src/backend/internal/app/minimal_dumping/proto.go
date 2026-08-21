package minimaldumping

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/minimal_dumping/v1"
)

func toProtoMinimalDumpingContract(contract analysis.MinimalDumpingContract) *pb.MinimalDumpingContract {
	return &pb.MinimalDumpingContract{
		Id:                contract.ID,
		DumpingPercentage: contract.DumpingPercentage,
		TotalPlannedSum:   contract.TotalPlannedSum,
		TotalContractSum:  contract.TotalContractSum,
		FaktTradeMethod:   contract.FaktTradeName,
		Customer:          protomapping.ToProtoCustomer(contract.Customer),
		Supplier:          protomapping.ToProtoSupplier(contract.Supplier),
		RegionId:          int32(contract.RegionID),
		Year:              int32(contract.Year),
	}
}

func toProtoMinimalDumpingContracts(
	contracts []analysis.MinimalDumpingContract,
) []*pb.MinimalDumpingContract {
	if len(contracts) == 0 {
		return nil
	}

	result := make([]*pb.MinimalDumpingContract, 0, len(contracts))
	for _, contract := range contracts {
		result = append(result, toProtoMinimalDumpingContract(contract))
	}
	return result
}
