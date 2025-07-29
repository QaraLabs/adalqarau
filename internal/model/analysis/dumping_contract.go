package analysis

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
)

type DumpingContract struct {
	DumpingContractBase
}

func (d *DumpingContract) ToProto() *pb.DumpingContract {
	return &pb.DumpingContract{
		Id:                d.ID,
		DumpingPercentage: d.DumpingPercentage,
		TotalPlannedSum:   d.TotalPlannedSum,
		TotalContractSum:  d.TotalContractSum,
		FaktTradeMethod:   d.FaktTradeName,
		Customer:          d.Customer.ToProtoCustomer(),
		Supplier:          d.Supplier.ToProtoSupplier(),
	}
}

func (d *DumpingContract) ToProtoSlice(contracts []DumpingContract) []*pb.DumpingContract {
	var pbContracts []*pb.DumpingContract
	for _, contract := range contracts {
		pbContracts = append(pbContracts, contract.ToProto())
	}
	return pbContracts
}
