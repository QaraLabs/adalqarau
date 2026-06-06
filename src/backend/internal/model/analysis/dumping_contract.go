package analysis

import (
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/super_dumping/v1"
)

type DumpingContract struct {
	DumpingContractBase
}

func (d *DumpingContract) ToProto() *pb.SuperDumpingContract {
	var reason *string
	if d.Reason != "" {
		reason = &d.Reason
	}
	return &pb.SuperDumpingContract{
		Id:                d.ID,
		DumpingPercentage: d.DumpingPercentage,
		TotalPlannedSum:   d.TotalPlannedSum,
		TotalContractSum:  d.TotalContractSum,
		FaktTradeMethod:   d.FaktTradeName,
		Customer:          d.Customer.ToProtoCustomer(),
		Supplier:          d.Supplier.ToProtoSupplier(),
		Status:            pbshared.IndicatorStatus(d.Status),
		Reason:            reason,
		AssignedTo:        d.AssignedTo,
		AssignedToName:    d.AssignedToName,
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
