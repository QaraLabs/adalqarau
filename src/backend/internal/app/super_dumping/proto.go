package superdumping

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/super_dumping/v1"
)

func toProtoDumpingContract(contract analysis.DumpingContract) *pb.SuperDumpingContract {
	return &pb.SuperDumpingContract{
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

func toProtoDumpingContracts(contracts []analysis.DumpingContract) []*pb.SuperDumpingContract {
	if len(contracts) == 0 {
		return nil
	}

	result := make([]*pb.SuperDumpingContract, 0, len(contracts))
	for _, contract := range contracts {
		result = append(result, toProtoDumpingContract(contract))
	}
	return result
}
