package analysis

import (
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/super_dumping/v1"
)

type DumpingContract struct {
	DumpingContractBase
}

func (d *DumpingContract) ToProto() *pb.SuperDumpingContract {
	return &pb.SuperDumpingContract{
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

func (d *DumpingContract) ToProtoSlice(contracts []DumpingContract) []*pb.SuperDumpingContract {
	if len(contracts) == 0 {
		return nil
	}

	pbContracts := make([]*pb.SuperDumpingContract, 0, len(contracts))
	for _, contract := range contracts {
		pbContracts = append(pbContracts, contract.ToProto())
	}
	return pbContracts
}
