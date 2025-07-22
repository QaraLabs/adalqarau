package models

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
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
	}
}
