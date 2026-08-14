package analysis

import (
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/minimal_dumping/v1"
)

type MinimalDumpingContract struct {
	DumpingContractBase
}

func (d *MinimalDumpingContract) ToProto() *pb.MinimalDumpingContract {
	return &pb.MinimalDumpingContract{
		Id:                d.ID,
		DumpingPercentage: d.DumpingPercentage,
		TotalPlannedSum:   d.TotalPlannedSum,
		TotalContractSum:  d.TotalContractSum,
		FaktTradeMethod:   d.FaktTradeName,
		Customer:          d.Customer.ToProtoCustomer(),
		Supplier:          d.Supplier.ToProtoSupplier(),
		RegionId:          int32(d.RegionID),
		Year:              int32(d.Year),
	}
}

func (d *MinimalDumpingContract) ToProtoSlice(
	contracts []MinimalDumpingContract,
) []*pb.MinimalDumpingContract {
	if len(contracts) == 0 {
		return nil
	}

	pbContracts := make([]*pb.MinimalDumpingContract, 0, len(contracts))
	for _, contract := range contracts {
		pbContracts = append(pbContracts, contract.ToProto())
	}
	return pbContracts
}
